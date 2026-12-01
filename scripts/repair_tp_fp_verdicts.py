#!/usr/bin/env python3
"""One-off, idempotent repair script for Scenario & Snapshot TP/FP verdicts (Issue #100).

Usage:
    python scripts/repair_tp_fp_verdicts.py           # dry-run (default, no DB writes)
    python scripts/repair_tp_fp_verdicts.py --apply   # apply updates in a single transaction
"""

from __future__ import annotations

import argparse
import datetime as dt
import json
import os
import sys
from pathlib import Path
from typing import Any


def _extract_findings(outcomes: Any) -> list[dict[str, Any]]:
    if isinstance(outcomes, str):
        try:
            outcomes = json.loads(outcomes)
        except json.JSONDecodeError:
            return []
    if not isinstance(outcomes, dict):
        return []
    raw = outcomes.get("key_findings")
    if not isinstance(raw, list):
        raw = outcomes.get("findings")
    if not isinstance(raw, list):
        return []
    return [item for item in raw if isinstance(item, dict)]


def infer_verdict(outcomes: Any) -> tuple[bool | None, dict[str, int]]:
    """Infer TP (True), FP (False), or ambiguous (None) from findings[].verdict_support."""
    counts = {"malicious": 0, "benign": 0, "supporting": 0, "missing": 0}
    for finding in _extract_findings(outcomes):
        support = str(finding.get("verdict_support") or "").strip().lower()
        if support in ("malicious", "benign", "supporting"):
            counts[support] += 1
        else:
            counts["missing"] += 1

    has_benign = counts["benign"] > 0
    has_malicious = counts["malicious"] > 0
    if has_benign and not has_malicious:
        return False, counts
    if has_malicious and not has_benign:
        return True, counts
    return None, counts


def _snippet(text: Any, limit: int = 80) -> str:
    cleaned = " ".join(str(text or "").split())
    return cleaned[:limit]


def _classify_rows(rows: list[dict[str, Any]]) -> tuple[list[dict[str, Any]], list[dict[str, Any]], int]:
    to_fix: list[dict[str, Any]] = []
    ambiguous: list[dict[str, Any]] = []
    unchanged = 0

    for row in rows:
        inferred, breakdown = infer_verdict(row["outcomes"])
        stored = row["stored"]
        base_entry = {
            **row["meta"],
            "stored": stored,
            "explanation_snippet": _snippet(row["explanation"]),
        }
        if inferred is None:
            ambiguous.append({**base_entry, "finding_breakdown": breakdown})
        elif stored is None or bool(stored) != inferred:
            to_fix.append({**base_entry, "inferred": inferred})
        else:
            unchanged += 1

    return to_fix, ambiguous, unchanged


def _fetch_scenarios(cur: Any) -> list[dict[str, Any]]:
    cur.execute(
        """
        SELECT scenario_id, title, is_true_positive, tp_fp_explanation, expected_outcomes
        FROM scenarios
        ORDER BY scenario_id
        """
    )
    items: list[dict[str, Any]] = []
    for scenario_id, title, is_tp, explanation, outcomes in cur.fetchall():
        items.append(
            {
                "meta": {"scenario_id": str(scenario_id), "title": title or ""},
                "stored": is_tp,
                "explanation": explanation,
                "outcomes": outcomes,
            }
        )
    return items


def _fetch_snapshots(cur: Any) -> list[dict[str, Any]]:
    cur.execute(
        """
        SELECT snapshot_id, session_id, scenario_id, scenario_data
        FROM scenario_snapshots
        ORDER BY snapshot_id
        """
    )
    items: list[dict[str, Any]] = []
    for snapshot_id, session_id, scenario_id, data in cur.fetchall():
        if isinstance(data, str):
            try:
                data = json.loads(data)
            except json.JSONDecodeError:
                data = {}
        data = data if isinstance(data, dict) else {}
        items.append(
            {
                "meta": {
                    "snapshot_id": str(snapshot_id),
                    "session_id": str(session_id),
                    "scenario_id": str(scenario_id),
                    "title": data.get("title") or "",
                },
                "stored": data.get("is_true_positive"),
                "explanation": data.get("tp_fp_explanation"),
                "outcomes": data.get("expected_outcomes"),
            }
        )
    return items


def _fetch_affected_sessions(cur: Any, scenario_fixes: dict[str, bool]) -> list[dict[str, Any]]:
    if not scenario_fixes:
        return []
    placeholders = ", ".join(["%s"] * len(scenario_fixes))
    cur.execute(
        f"""
        SELECT ss.session_id,
               ss.scenario_id,
               ss.user_id,
               COALESCE(u.nickname, ''),
               ss.completed_at,
               ss.final_score,
               (sa.payload->>'user_choice')::boolean,
               sa.is_correct
        FROM simulation_sessions ss
        LEFT JOIN users u ON u.user_id = ss.user_id
        LEFT JOIN session_actions sa
          ON sa.session_id = ss.session_id AND sa.action_type = 'triage_alert'
        WHERE ss.status = 'completed'
          AND ss.scenario_id IN ({placeholders})
        ORDER BY ss.completed_at NULLS LAST, ss.session_id
        """,
        tuple(scenario_fixes.keys()),
    )
    affected: list[dict[str, Any]] = []
    for sess_id, scen_id, user_id, nickname, completed_at, final_score, user_choice, is_correct in cur.fetchall():
        inferred = scenario_fixes[str(scen_id)]
        would_flip = user_choice is not None and is_correct is not None and (bool(user_choice) == inferred) != bool(is_correct)
        affected.append(
            {
                "session_id": str(sess_id),
                "scenario_id": str(scen_id),
                "user_id": str(user_id),
                "nickname": nickname,
                "completed_at": completed_at.isoformat() if hasattr(completed_at, "isoformat") else str(completed_at or ""),
                "final_score": float(final_score) if final_score is not None else None,
                "user_choice": user_choice,
                "recorded_is_correct": is_correct,
                "corrected_verdict": inferred,
                "would_flip_triage": would_flip,
            }
        )
    return affected


def run_repair(conn: Any, apply: bool = False) -> dict[str, Any]:
    """Scan scenarios & snapshots, report mismatches, and optionally repair in one transaction."""
    cur = conn.cursor()
    try:
        scenarios = _fetch_scenarios(cur)
        snapshots = _fetch_snapshots(cur)

        scen_fix, scen_ambig, scen_unchanged = _classify_rows(scenarios)
        snap_fix, snap_ambig, snap_unchanged = _classify_rows(snapshots)

        scenario_fix_map = {item["scenario_id"]: item["inferred"] for item in scen_fix}
        affected_sessions = _fetch_affected_sessions(cur, scenario_fix_map)

        if apply and (scen_fix or snap_fix):
            for item in scen_fix:
                cur.execute(
                    "UPDATE scenarios SET is_true_positive = %s WHERE scenario_id = %s",
                    (item["inferred"], item["scenario_id"]),
                )
            for item in snap_fix:
                cur.execute(
                    "UPDATE scenario_snapshots SET scenario_data = jsonb_set(scenario_data, '{is_true_positive}', %s::jsonb) WHERE snapshot_id = %s",
                    ("true" if item["inferred"] else "false", item["snapshot_id"]),
                )
            conn.commit()
        elif apply:
            conn.commit()

        return {
            "mode": "apply" if apply else "dry-run",
            "generated_at": dt.datetime.now(dt.timezone.utc).isoformat(),
            "summary": {
                "scenarios": {
                    "scanned": len(scenarios),
                    "to_fix": len(scen_fix),
                    "fixed": len(scen_fix) if apply else 0,
                    "ambiguous": len(scen_ambig),
                    "unchanged": scen_unchanged,
                },
                "snapshots": {
                    "scanned": len(snapshots),
                    "to_fix": len(snap_fix),
                    "fixed": len(snap_fix) if apply else 0,
                    "ambiguous": len(snap_ambig),
                    "unchanged": snap_unchanged,
                },
                "affected_completed_sessions": len(affected_sessions),
            },
            "scenarios_to_fix": scen_fix,
            "scenarios_ambiguous": scen_ambig,
            "snapshots_to_fix": snap_fix,
            "snapshots_ambiguous": snap_ambig,
            "affected_completed_sessions": affected_sessions,
        }
    except Exception:
        if apply:
            conn.rollback()
        raise
    finally:
        cur.close()


def _print_report(report: dict[str, Any], report_path: Path) -> None:
    s_sum = report["summary"]["scenarios"]
    p_sum = report["summary"]["snapshots"]
    print(f"=== TP/FP Verdict Repair Report ({report['mode']}) ===")
    print(
        f"Scenarios : scanned={s_sum['scanned']} to_fix={s_sum['to_fix']} "
        f"fixed={s_sum['fixed']} ambiguous={s_sum['ambiguous']} unchanged={s_sum['unchanged']}"
    )
    print(
        f"Snapshots : scanned={p_sum['scanned']} to_fix={p_sum['to_fix']} "
        f"fixed={p_sum['fixed']} ambiguous={p_sum['ambiguous']} unchanged={p_sum['unchanged']}"
    )
    print(f"Affected completed sessions (reference only, no rescore): {report['summary']['affected_completed_sessions']}")

    if report["scenarios_to_fix"]:
        print("\n-- Scenarios to fix --")
        for item in report["scenarios_to_fix"]:
            print(
                f"  {item['scenario_id']} | {item['stored']} -> {item['inferred']} | "
                f"{item['title']} | exp: {item['explanation_snippet']}"
            )

    if report["scenarios_ambiguous"]:
        print("\n-- Ambiguous scenarios (skipped) --")
        for item in report["scenarios_ambiguous"]:
            print(
                f"  {item['scenario_id']} | stored={item['stored']} | "
                f"breakdown={item['finding_breakdown']} | exp: {item['explanation_snippet']}"
            )

    if report["affected_completed_sessions"]:
        print("\n-- Affected completed sessions (not rescored) --")
        for sess in report["affected_completed_sessions"]:
            print(
                f"  {sess['session_id']} | user={sess['nickname']} ({sess['user_id']}) | "
                f"score={sess['final_score']} | choice={sess['user_choice']} | "
                f"recorded_correct={sess['recorded_is_correct']} | flip={sess['would_flip_triage']}"
            )

    print(f"\nJSON report written to: {report_path}")


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Repair corrupted TP/FP verdicts in scenarios and snapshots.")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--dry-run", action="store_true", help="Inspect and report mismatches without writing (default).")
    mode.add_argument("--apply", action="store_true", help="Apply repairs inside a single transaction.")
    args = parser.parse_args(argv)

    db_url = os.environ.get("DATABASE_URL", "").strip()
    if not db_url:
        print("ERROR: DATABASE_URL environment variable is required.", file=sys.stderr)
        return 1

    import psycopg2  # imported here so unit tests run without psycopg2 installed

    conn = psycopg2.connect(db_url)
    try:
        report = run_repair(conn, apply=args.apply)
    finally:
        conn.close()

    ts = dt.datetime.now(dt.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    out_dir = Path(__file__).resolve().parent / "output"
    out_dir.mkdir(parents=True, exist_ok=True)
    report_path = out_dir / f"repair_tp_fp_report_{ts}.json"
    report_path.write_text(json.dumps(report, indent=2, ensure_ascii=False), encoding="utf-8")

    _print_report(report, report_path)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
