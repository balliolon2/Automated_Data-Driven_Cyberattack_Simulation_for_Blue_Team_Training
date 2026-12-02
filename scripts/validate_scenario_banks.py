import argparse
import json
import re
import sys
from pathlib import Path

SCRIPT_DIR = Path(__file__).resolve().parent
REPO_ROOT = SCRIPT_DIR.parent
DEFAULT_SEED_PATH = REPO_ROOT / "scenarios_seed.json"
REFERENCES_MD = REPO_ROOT / "docs" / "REFERENCES.md"
REFERENCE_SOURCES_JSON = SCRIPT_DIR / "reference_sources.json"

THAI_RE = re.compile(r"[\u0E00-\u0E7F]")
REG_ID_RE = re.compile(r"^\|\s*(R\d+)\s*\|", re.MULTILINE)
MITRE_RE = re.compile(r"^T\d{4}(?:\.\d{3})?$")

DOMAINS = ("domain1", "domain2", "domain3", "domain4", "domain5")
PHASES = ("containment", "eradication", "recovery")

LEVEL_LOG_BOUNDS = {
    "beginner": (5, 7),
    "intermediate": (8, 12),
    "advanced": (10, None),
}

LEVEL_ALLOWED_RIDS = {
    "beginner": {"R11", "R12", "R13"},
    "intermediate": {"R14", "R15", "R16"},
}


def has_thai(text) -> bool:
    if text is None:
        return False
    if isinstance(text, str):
        return bool(THAI_RE.search(text))
    if isinstance(text, list):
        return any(has_thai(item) for item in text)
    if isinstance(text, dict):
        return any(has_thai(v) for v in text.values())
    return False


def load_registered_rids(references_path: Path = REFERENCES_MD) -> set[str]:
    if not references_path.is_file():
        return set()
    return set(REG_ID_RE.findall(references_path.read_text(encoding="utf-8")))


def load_reference_urls(catalog_path: Path = REFERENCE_SOURCES_JSON) -> dict[str, set[str]]:
    if not catalog_path.is_file():
        return {}
    data = json.loads(catalog_path.read_text(encoding="utf-8"))
    out: dict[str, set[str]] = {}
    for rid, info in (data.get("sources") or {}).items():
        out[rid] = {u.get("url", "").strip() for u in (info.get("urls") or []) if u.get("url")}
    return out


def extract_rid(source_ref: str) -> str:
    m = re.search(r"\b(R\d+)\b", source_ref or "")
    return m.group(1) if m else ""


def scenario_level(scenario: dict) -> str:
    return (scenario.get("difficulty_level") or "advanced").strip().lower()


def validate_scenario(
    scenario: dict,
    registered_rids: set[str],
    catalog_urls: dict[str, set[str]],
) -> list[str]:
    errors: list[str] = []
    title = (scenario.get("title") or "").strip() or "<untitled>"
    level = scenario_level(scenario)
    prefix = f"[{level}] {title!r}"

    if level not in LEVEL_LOG_BOUNDS:
        errors.append(f"{prefix}: invalid difficulty_level {level!r}")
        return errors

    domain_id = (scenario.get("domain_id") or "").strip()
    if domain_id not in DOMAINS:
        errors.append(f"{prefix}: invalid domain_id {domain_id!r}")

    if not isinstance(scenario.get("is_true_positive"), bool):
        errors.append(f"{prefix}: is_true_positive must be boolean")

    logs = scenario.get("initial_logs")
    if not isinstance(logs, list):
        errors.append(f"{prefix}: initial_logs must be a list")
        return errors

    min_logs, max_logs = LEVEL_LOG_BOUNDS[level]
    if len(logs) < min_logs or (max_logs is not None and len(logs) > max_logs):
        errors.append(
            f"{prefix}: initial_logs count {len(logs)} outside [{min_logs}, {max_logs or 'inf'}]"
        )

    for idx, entry in enumerate(logs):
        if has_thai(entry):
            errors.append(f"{prefix}: initial_logs[{idx}] contains prohibited Thai characters")

    # Findings & evidence indices
    outcomes = scenario.get("expected_outcomes") or {}
    findings = outcomes.get("key_findings")
    if not isinstance(findings, list) or len(findings) == 0:
        errors.append(f"{prefix}: expected_outcomes.key_findings must be a non-empty list")
        findings = []

    evidence_union: set[int] = set()
    finding_ids: list[str] = []
    for f in findings:
        fid = (f.get("id") or "").strip()
        if not fid:
            errors.append(f"{prefix}: finding missing id")
        else:
            finding_ids.append(fid)
        indices = f.get("evidence_log_indices")
        if not isinstance(indices, list) or not indices:
            errors.append(f"{prefix}: finding {fid!r} missing evidence_log_indices")
            continue
        for idx in indices:
            if not isinstance(idx, int) or idx < 0 or idx >= len(logs):
                errors.append(f"{prefix}: finding {fid!r} has out-of-range index {idx}")
            else:
                evidence_union.add(idx)

    noise_indices = outcomes.get("noise_log_indices")
    if len(evidence_union) > len(logs) // 2:
        errors.append(
            f"{prefix}: evidence union {len(evidence_union)}/{len(logs)} exceeds 50% cap ({len(logs) // 2} logs)"
        )
    if level in ("beginner", "intermediate") and not isinstance(noise_indices, list):
        errors.append(f"{prefix}: expected_outcomes.noise_log_indices must be a list for {level}")
    if isinstance(noise_indices, list):
        for idx in noise_indices:
            if not isinstance(idx, int) or idx < 0 or idx >= len(logs):
                errors.append(f"{prefix}: noise_log_indices has out-of-range index {idx}")
            elif idx in evidence_union:
                errors.append(f"{prefix}: noise index {idx} overlaps with evidence_log_indices")

    # Playbook steps
    playbook = scenario.get("playbook_steps") or {}
    seen_labels: set[str] = set()
    action_ids: list[str] = []
    for phase in PHASES:
        steps = playbook.get(phase)
        if not isinstance(steps, list) or not (3 <= len(steps) <= 4):
            errors.append(f"{prefix}: phase {phase!r} must have 3-4 options")
            continue
        correct = 0
        distractors = 0
        for st in steps:
            aid = (st.get("id") or "").strip()
            lbl = (st.get("label") or "").strip()
            if not aid or not lbl:
                errors.append(f"{prefix}: option in {phase!r} missing id or label")
                continue
            action_ids.append(aid)
            norm = lbl.lower()
            if norm in seen_labels:
                errors.append(f"{prefix}: duplicate option label {lbl!r}")
            seen_labels.add(norm)
            if st.get("is_correct"):
                correct += 1
            else:
                distractors += 1
        if not (1 <= correct <= 2) or distractors < 2:
            errors.append(f"{prefix}: phase {phase!r} must have 1-2 correct and >=2 distractors")

    # Thai translations
    th = (scenario.get("translations") or {}).get("th")
    if not isinstance(th, dict):
        errors.append(f"{prefix}: missing translations.th")
    else:
        for field in ("title", "description", "tp_fp_explanation"):
            if not has_thai(th.get(field)):
                errors.append(f"{prefix}: translations.th.{field} missing Thai text")
        th_findings = th.get("findings") or {}
        for fid in finding_ids:
            entry = th_findings.get(fid) or {}
            if not has_thai(entry.get("description")) or not has_thai(entry.get("explanation")):
                errors.append(f"{prefix}: translations.th.findings[{fid!r}] incomplete")
        th_pb = th.get("playbook_steps") or {}
        for aid in action_ids:
            entry = th_pb.get(aid) or {}
            if not has_thai(entry.get("label")) or not has_thai(entry.get("explanation")):
                errors.append(f"{prefix}: translations.th.playbook_steps[{aid!r}] incomplete")

    # Level-specific MITRE & Provenance checks for beginner/intermediate
    if level == "beginner":
        if scenario.get("difficulty") != 1:
            errors.append(f"{prefix}: beginner scenario must have difficulty=1")
        if len(findings) != 2:
            errors.append(f"{prefix}: beginner scenario must have 2 key_findings, got {len(findings)}")
    elif level == "intermediate":
        if scenario.get("difficulty") != 2:
            errors.append(f"{prefix}: intermediate scenario must have difficulty=2")
        if not (2 <= len(findings) <= 3):
            errors.append(f"{prefix}: intermediate scenario must have 2-3 key_findings, got {len(findings)}")
        mitre = (scenario.get("mitre_technique") or "").strip()
        if not MITRE_RE.match(mitre):
            errors.append(f"{prefix}: intermediate scenario requires valid mitre_technique, got {mitre!r}")

    if level in LEVEL_ALLOWED_RIDS:
        source_ref = (scenario.get("source_ref") or "").strip()
        source_url = (scenario.get("source_url") or "").strip()
        rid = extract_rid(source_ref)
        if rid not in LEVEL_ALLOWED_RIDS[level]:
            errors.append(
                f"{prefix}: source_ref {source_ref!r} must cite one of {sorted(LEVEL_ALLOWED_RIDS[level])}"
            )
        if registered_rids and rid not in registered_rids:
            errors.append(f"{prefix}: {rid} is not registered in docs/REFERENCES.md")
        allowed_urls = catalog_urls.get(rid, set())
        if not source_url or (allowed_urls and source_url not in allowed_urls):
            errors.append(f"{prefix}: source_url {source_url!r} not in reference_sources.json for {rid}")

    return errors


def validate_seed(seed_path: Path, required_levels: set[str]) -> list[str]:
    if not seed_path.is_file():
        return [f"Seed file not found: {seed_path}"]
    scenarios = json.loads(seed_path.read_text(encoding="utf-8"))
    if not isinstance(scenarios, list) or not scenarios:
        return [f"Seed file {seed_path} is empty or not a list"]

    registered_rids = load_registered_rids()
    catalog_urls = load_reference_urls()

    errors: list[str] = []
    by_level: dict[str, list[dict]] = {"beginner": [], "intermediate": [], "advanced": []}
    for sc in scenarios:
        lvl = scenario_level(sc)
        by_level.setdefault(lvl, []).append(sc)
        errors.extend(validate_scenario(sc, registered_rids, catalog_urls))

    for lvl in sorted(required_levels):
        pool = by_level.get(lvl, [])
        if len(pool) < 10:
            errors.append(f"[{lvl}] pool has {len(pool)} scenarios, expected >= 10")
        if lvl in ("beginner", "intermediate"):
            for d in DOMAINS:
                cnt = sum(1 for s in pool if s.get("domain_id") == d)
                if cnt < 2:
                    errors.append(f"[{lvl}] domain {d} has {cnt} scenarios, expected >= 2")
            tp_cnt = sum(1 for s in pool if s.get("is_true_positive") is True)
            fp_cnt = sum(1 for s in pool if s.get("is_true_positive") is False)
            if tp_cnt == 0 or fp_cnt == 0:
                errors.append(f"[{lvl}] must include both TP and FP scenarios (got TP={tp_cnt}, FP={fp_cnt})")

    return errors


def main() -> int:
    parser = argparse.ArgumentParser(description="Validate multi-level static fallback scenario banks.")
    parser.add_argument("--seed", type=Path, default=DEFAULT_SEED_PATH, help="Path to scenarios_seed.json")
    parser.add_argument(
        "--require-levels",
        default="advanced,beginner,intermediate",
        help="Comma-separated difficulty levels required to have >=10 valid scenarios",
    )
    args = parser.parse_args()
    required = {lvl.strip().lower() for lvl in args.require_levels.split(",") if lvl.strip()}

    errors = validate_seed(args.seed, required)
    if errors:
        print(f"Scenario bank validation FAILED with {len(errors)} error(s):", file=sys.stderr)
        for err in errors:
            print(f"  - {err}", file=sys.stderr)
        return 1

    scenarios = json.loads(args.seed.read_text(encoding="utf-8"))
    counts = {}
    for sc in scenarios:
        lvl = (sc.get("difficulty_level") or "advanced").strip().lower()
        counts[lvl] = counts.get(lvl, 0) + 1
    print(f"Scenario bank validation PASSED ({len(scenarios)} total: {counts}).")
    return 0


if __name__ == "__main__":
    sys.exit(main())
