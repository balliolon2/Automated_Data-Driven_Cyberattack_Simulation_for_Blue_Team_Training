import unittest

import repair_tp_fp_verdicts as repair


class TestVerdictInference(unittest.TestCase):
    def test_benign_only_is_false_positive(self):
        outcomes = {
            "key_findings": [
                {"id": "f1", "verdict_support": "benign"},
                {"id": "f2", "verdict_support": "supporting"},
            ]
        }
        verdict, counts = repair.infer_verdict(outcomes)
        self.assertIs(verdict, False)
        self.assertEqual(counts["benign"], 1)
        self.assertEqual(counts["malicious"], 0)

    def test_malicious_only_is_true_positive(self):
        outcomes = {
            "key_findings": [
                {"id": "f1", "verdict_support": "malicious"},
                {"id": "f2", "verdict_support": "supporting"},
            ]
        }
        verdict, _ = repair.infer_verdict(outcomes)
        self.assertIs(verdict, True)

    def test_both_benign_and_malicious_is_ambiguous(self):
        outcomes = {
            "key_findings": [
                {"id": "f1", "verdict_support": "benign"},
                {"id": "f2", "verdict_support": "malicious"},
            ]
        }
        verdict, _ = repair.infer_verdict(outcomes)
        self.assertIsNone(verdict)

    def test_missing_verdict_support_is_ambiguous(self):
        outcomes = {"key_findings": [{"id": "f1", "verdict_support": "supporting"}]}
        verdict, _ = repair.infer_verdict(outcomes)
        self.assertIsNone(verdict)


class _FakeCursor:
    def __init__(self, scenarios, snapshots, affected_rows):
        self.scenarios = scenarios
        self.snapshots = snapshots
        self.affected_rows = affected_rows
        self.executed = []
        self._last_rows = []

    def execute(self, sql, params=None):
        self.executed.append((sql.strip(), params))
        norm = " ".join(sql.split())
        if norm.startswith("SELECT scenario_id, title"):
            self._last_rows = list(self.scenarios)
        elif norm.startswith("SELECT snapshot_id, session_id"):
            self._last_rows = list(self.snapshots)
        elif norm.startswith("SELECT ss.session_id"):
            self._last_rows = list(self.affected_rows)
        elif norm.startswith("UPDATE scenarios"):
            target_val, sid = params
            for idx, row in enumerate(self.scenarios):
                if row[0] == sid:
                    lst = list(row)
                    lst[2] = target_val
                    self.scenarios[idx] = tuple(lst)
        elif norm.startswith("UPDATE scenario_snapshots"):
            target_json, snap_id = params
            target_val = target_json == "true"
            for idx, row in enumerate(self.snapshots):
                if row[0] == snap_id:
                    lst = list(row)
                    lst[3] = dict(lst[3], is_true_positive=target_val)
                    self.snapshots[idx] = tuple(lst)

    def fetchall(self):
        return self._last_rows

    def close(self):
        pass


class _FakeConn:
    def __init__(self, cursor):
        self._cursor = cursor
        self.committed = 0
        self.rolled_back = 0

    def cursor(self):
        return self._cursor

    def commit(self):
        self.committed += 1

    def rollback(self):
        self.rolled_back += 1

    def close(self):
        pass


class TestRepairExecution(unittest.TestCase):
    def _sample_data(self):
        fp_outcomes = {"key_findings": [{"id": "f1", "verdict_support": "benign"}]}
        amb_outcomes = {
            "key_findings": [
                {"id": "f1", "verdict_support": "benign"},
                {"id": "f2", "verdict_support": "malicious"},
            ]
        }
        scenarios = [
            ("sc-1", "PKI Rotation", True, "This is a False Positive.", fp_outcomes),
            ("sc-2", "Ambiguous Case", True, "Mixed signals.", amb_outcomes),
        ]
        snapshots = [
            (
                "snap-1",
                "sess-1",
                "sc-1",
                {
                    "title": "PKI Rotation",
                    "is_true_positive": True,
                    "tp_fp_explanation": "This is a False Positive.",
                    "expected_outcomes": fp_outcomes,
                },
            )
        ]
        affected = [
            ("sess-1", "sc-1", "u-1", "alice", "2026-11-30T10:00:00", 28.0, True, True),
        ]
        return scenarios, snapshots, affected

    def test_dry_run_makes_no_writes_and_reports_affected(self):
        scenarios, snapshots, affected = self._sample_data()
        cur = _FakeCursor(scenarios, snapshots, affected)
        conn = _FakeConn(cur)

        report = repair.run_repair(conn, apply=False)
        self.assertEqual(report["mode"], "dry-run")
        self.assertEqual(report["summary"]["scenarios"]["to_fix"], 1)
        self.assertEqual(report["summary"]["scenarios"]["ambiguous"], 1)
        self.assertEqual(report["summary"]["snapshots"]["to_fix"], 1)
        self.assertEqual(len(report["affected_completed_sessions"]), 1)
        self.assertTrue(report["affected_completed_sessions"][0]["would_flip_triage"])
        self.assertEqual(conn.committed, 0)
        self.assertFalse(any(sql.startswith("UPDATE") for sql, _ in cur.executed))

    def test_apply_updates_in_single_transaction_and_is_idempotent(self):
        scenarios, snapshots, affected = self._sample_data()
        cur = _FakeCursor(scenarios, snapshots, affected)
        conn = _FakeConn(cur)

        first = repair.run_repair(conn, apply=True)
        self.assertEqual(first["mode"], "apply")
        self.assertEqual(first["summary"]["scenarios"]["fixed"], 1)
        self.assertEqual(first["summary"]["snapshots"]["fixed"], 1)
        self.assertEqual(conn.committed, 1)
        self.assertIs(scenarios[0][2], False)
        self.assertIs(scenarios[1][2], True)  # ambiguous untouched
        self.assertIs(snapshots[0][3]["is_true_positive"], False)

        # Second run finds 0 mismatches
        second = repair.run_repair(conn, apply=False)
        self.assertEqual(second["summary"]["scenarios"]["to_fix"], 0)
        self.assertEqual(second["summary"]["snapshots"]["to_fix"], 0)


if __name__ == "__main__":
    unittest.main()
