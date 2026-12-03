import copy
import io
import json
import tempfile
import unittest
from contextlib import redirect_stderr
from pathlib import Path

import generate_scenarios
import validate_evidence_mapping as validator

SCRIPT_DIR = Path(__file__).resolve().parent
MAPPING_PATH = SCRIPT_DIR / "evidence_mapping.json"


def make_logs(count, severity="info"):
    logs = []
    for index in range(count):
        row_severity = "warning" if count >= 6 and index >= count - 2 else severity
        logs.append(
            {
                "timestamp": f"2026-07-13T08:00:{index:02d}Z",
                "source": "test_source",
                "severity": row_severity,
                "message": f"log message {index}",
            }
        )
    return logs


def make_base_scenario(title="Scenario One", is_true_positive=True, log_count=10, findings=None):
    if findings is None:
        findings = [
            {"id": "f1", "points": 10},
            {"id": "f2", "points": 10},
        ]

    return {
        "title": title,
        "description": "test scenario",
        "domain_id": "domain1",
        "difficulty": 1,
        "is_true_positive": is_true_positive,
        "tp_fp_explanation": "test explanation",
        "initial_logs": make_logs(log_count),
        "expected_outcomes": {"key_findings": findings},
    }


def make_mapping(findings, title="Scenario One", schema_version=1):
    return {
        "schema_version": schema_version,
        "scenarios": [
            {
                "scenario_title": title,
                "findings": findings,
            }
        ],
    }


def make_finding(finding_id="f1", indices=None, rationale="Logs prove the finding.", support="malicious"):
    return {
        "finding_id": finding_id,
        "evidence_log_indices": [0, 1] if indices is None else indices,
        "rationale": rationale,
        "verdict_support": support,
    }


def approve(mapping, approved_by="balliolon2", approved_at="2026-11-05T07:34:36Z"):
    mapping["approval"] = {
        "approved": True,
        "approved_by": approved_by,
        "approved_at": approved_at,
        "mapping_sha256": validator.mapping_sha256(mapping),
    }
    return mapping


def make_seed_fixture(is_true_positive=True, findings=None, title="Scenario One"):
    scenario = make_base_scenario(title=title, is_true_positive=is_true_positive)
    scenario["expected_outcomes"]["key_findings"] = findings or [
        {"id": "f1", "points": 10, "evidence_log_indices": [0, 1], "verdict_support": "malicious"},
        {"id": "f2", "points": 10, "evidence_log_indices": [2, 3], "verdict_support": "supporting"},
    ]
    return scenario


def mapping_from_seed(seed):
    entries = []
    for scenario in seed:
        entries.append(
            {
                "scenario_title": scenario["title"],
                "findings": [
                    {
                        "finding_id": finding["id"],
                        "evidence_log_indices": list(finding.get("evidence_log_indices", [])),
                        "rationale": "Approved evidence for the test fixture.",
                        "verdict_support": finding.get("verdict_support"),
                    }
                    for finding in scenario["expected_outcomes"]["key_findings"]
                ],
            }
        )
    return approve({"schema_version": 1, "scenarios": entries})


class ValidatorTestCase(unittest.TestCase):
    def assert_valid(self, errors):
        self.assertEqual([], errors)

    def assert_invalid(self, errors, *fragments):
        self.assertTrue(errors, "expected validation errors, got none")
        joined = "\n".join(errors)
        for fragment in fragments:
            self.assertIn(fragment, joined)

    def validate(self, mapping, base, **kwargs):
        return validator.validate_mapping(mapping, base, **kwargs)


class MappingSchemaTests(ValidatorTestCase):
    def test_valid_mapping_passes(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding(), make_finding("f2", [2, 3])])
        self.assert_valid(self.validate(mapping, base))

    def test_missing_schema_version_fails(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding()])
        del mapping["schema_version"]
        self.assert_invalid(self.validate(mapping, base), "schema_version")

    def test_unsupported_schema_version_fails(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding()], schema_version=2)
        self.assert_invalid(self.validate(mapping, base), "schema_version", "2")


class ApprovalTests(ValidatorTestCase):
    def approved_mapping(self):
        mapping = make_mapping([make_finding(), make_finding("f2", [2, 3])])
        return approve(mapping)

    def test_approved_mapping_with_matching_hash_passes(self):
        base = [make_base_scenario()]
        self.assert_valid(
            self.validate(self.approved_mapping(), base, require_approval=True)
        )

    def test_unapproved_mapping_fails(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding(), make_finding("f2", [2, 3])])
        self.assert_invalid(
            self.validate(mapping, base, require_approval=True),
            "approval",
            "missing",
        )

    def test_explicitly_unapproved_mapping_fails(self):
        base = [make_base_scenario()]
        mapping = approve(make_mapping([make_finding(), make_finding("f2", [2, 3])]))
        mapping["approval"]["approved"] = False
        self.assert_invalid(
            self.validate(mapping, base, require_approval=True),
            "not approved",
        )

    def test_scenarios_edit_invalidates_approved_hash(self):
        base = [make_base_scenario()]
        mapping = self.approved_mapping()
        mapping["scenarios"][0]["findings"][0]["evidence_log_indices"] = [4, 5]
        self.assert_invalid(
            self.validate(mapping, base, require_approval=True),
            "hash mismatch",
        )

    def test_reordering_scenarios_does_not_invalidate_hash(self):
        base = [
            make_base_scenario(),
            make_base_scenario(title="Scenario Two"),
        ]
        mapping = approve(
            {
                "schema_version": 1,
                "scenarios": [
                    {
                        "scenario_title": "Scenario Two",
                        "findings": [
                            make_finding("f1", [0, 1]),
                            make_finding("f2", [2, 3]),
                        ],
                    },
                    {
                        "scenario_title": "Scenario One",
                        "findings": [
                            make_finding("f1", [0, 1]),
                            make_finding("f2", [2, 3]),
                        ],
                    },
                ],
            }
        )
        mapping["scenarios"].reverse()
        self.assert_valid(self.validate(mapping, base, require_approval=True))

    def test_approval_is_optional_for_unapproved_draft_validation(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding(), make_finding("f2", [2, 3])])
        self.assert_valid(self.validate(mapping, base))


class MalformedInputTests(ValidatorTestCase):
    def test_list_verdict_support_fails_cleanly(self):
        base = [make_base_scenario()]
        mapping = make_mapping(
            [make_finding("f1", support=["malicious"]), make_finding("f2", [4, 5])]
        )
        self.assert_invalid(self.validate(mapping, base), "f1", "verdict_support")

    def test_dict_schema_version_fails_cleanly(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding(), make_finding("f2", [4, 5])], schema_version={})
        self.assert_invalid(self.validate(mapping, base), "schema_version")

    def test_cli_malformed_mapping_exits_one_without_traceback(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "broken_mapping.json"
            path.write_text(
                json.dumps({"schema_version": {}, "scenarios": []}),
                encoding="utf-8",
            )
            stderr = io.StringIO()
            with redirect_stderr(stderr):
                return_code = validator.main(["--mapping", str(path)])

        self.assertEqual(1, return_code)
        self.assertNotIn("Traceback", stderr.getvalue())
        self.assertIn("schema_version", stderr.getvalue())


class ScenarioSetTests(ValidatorTestCase):
    def test_missing_scenario_fails_when_complete_coverage_required(self):
        base = [make_base_scenario(), make_base_scenario(title="Scenario Two")]
        mapping = make_mapping([make_finding(), make_finding("f2", [2, 3])])
        self.assert_invalid(
            self.validate(mapping, base, require_complete=True),
            "Scenario Two",
            "missing scenario",
        )

    def test_extra_scenario_fails(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding()], title="Unknown Scenario")
        self.assert_invalid(self.validate(mapping, base), "Unknown Scenario", "not in base")

    def test_duplicate_scenario_fails(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding()])
        mapping["scenarios"].append(copy.deepcopy(mapping["scenarios"][0]))
        self.assert_invalid(self.validate(mapping, base), "duplicate scenario")


class FindingSetTests(ValidatorTestCase):
    def test_missing_finding_fails(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding("f1")])
        self.assert_invalid(self.validate(mapping, base), "Scenario One", "f2", "missing finding")

    def test_extra_finding_fails(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding("f1"), make_finding("f2", [2, 3]), make_finding("f9", [4])])
        self.assert_invalid(self.validate(mapping, base), "Scenario One", "f9", "not in base")

    def test_duplicate_finding_fails(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding("f1"), make_finding("f2", [2, 3]), make_finding("f2", [4, 5])])
        self.assert_invalid(self.validate(mapping, base), "f2", "duplicate finding")


class EvidenceIndexTests(ValidatorTestCase):
    def validate_single(self, indices):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding("f1", indices), make_finding("f2", [4, 5])])
        return self.validate(mapping, base)

    def test_empty_evidence_fails(self):
        self.assert_invalid(self.validate_single([]), "f1", "empty")

    def test_duplicate_index_fails(self):
        self.assert_invalid(self.validate_single([0, 0]), "f1", "duplicate")

    def test_out_of_range_index_fails(self):
        self.assert_invalid(self.validate_single([0, 10]), "f1", "out of range")

    def test_negative_index_fails(self):
        self.assert_invalid(self.validate_single([-1, 0]), "f1", "out of range")

    def test_non_integer_index_fails(self):
        self.assert_invalid(self.validate_single([0, "1"]), "f1", "integer")


class RationaleTests(ValidatorTestCase):
    def validate_rationale(self, rationale):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding("f1", rationale=rationale), make_finding("f2", [4, 5])])
        return self.validate(mapping, base)

    def test_empty_rationale_fails(self):
        self.assert_invalid(self.validate_rationale("   "), "f1", "rationale")

    def test_rationale_longer_than_300_chars_fails(self):
        self.assert_invalid(self.validate_rationale("x" * 301), "f1", "rationale", "300")

    def test_rationale_at_300_chars_passes(self):
        self.assert_valid(self.validate_rationale("x" * 300))


class VerdictSupportTests(ValidatorTestCase):
    def test_invalid_verdict_support_fails(self):
        base = [make_base_scenario()]
        mapping = make_mapping([make_finding("f1", support="unknown"), make_finding("f2", [4, 5])])
        self.assert_invalid(self.validate(mapping, base), "f1", "verdict_support")

    def test_missing_verdict_support_fails(self):
        base = [make_base_scenario()]
        finding = make_finding("f1")
        del finding["verdict_support"]
        mapping = make_mapping([finding, make_finding("f2", [4, 5])])
        self.assert_invalid(self.validate(mapping, base), "f1", "verdict_support")

    def test_true_positive_without_malicious_support_fails(self):
        base = [make_base_scenario(is_true_positive=True)]
        mapping = make_mapping([make_finding("f1", support="supporting"), make_finding("f2", [4, 5], support="benign")])
        self.assert_invalid(self.validate(mapping, base), "Scenario One", "malicious")

    def test_false_positive_without_benign_support_fails(self):
        base = [make_base_scenario(is_true_positive=False)]
        mapping = make_mapping([make_finding("f1", support="malicious"), make_finding("f2", [4, 5], support="supporting")])
        self.assert_invalid(self.validate(mapping, base), "Scenario One", "benign")


class CoverageTests(ValidatorTestCase):
    def test_union_at_fifty_percent_passes(self):
        base = [make_base_scenario(log_count=100)]
        mapping = make_mapping([make_finding("f1", list(range(0, 96, 2)) + [95, 97]), make_finding("f2", [97])])
        self.assert_valid(self.validate(mapping, base))

    def test_union_above_fifty_percent_fails(self):
        base = [make_base_scenario(log_count=100)]
        mapping = make_mapping([make_finding("f1", list(range(50))), make_finding("f2", [50])])
        self.assert_invalid(self.validate(mapping, base), "Scenario One", "union", "50%")

    def test_shared_evidence_is_counted_once_in_union(self):
        base = [make_base_scenario(log_count=10)]
        mapping = make_mapping([make_finding("f1", [0, 1, 2]), make_finding("f2", [2, 3, 4])])
        self.assert_valid(self.validate(mapping, base))

    def test_evidence_equal_to_all_logs_fails(self):
        base = [make_base_scenario(log_count=4)]
        mapping = make_mapping([make_finding("f1", [0, 1, 2, 3]), make_finding("f2", [0])])
        self.assert_invalid(self.validate(mapping, base), "Scenario One", "all logs")


class PointsTests(ValidatorTestCase):
    def validate_points(self, points):
        base = [make_base_scenario(findings=[{"id": "f1", "points": 10}, {"id": "f2", "points": 10}])]
        finding = make_finding("f1")
        finding["points"] = points
        mapping = make_mapping([finding, make_finding("f2", [4, 5])])
        return self.validate(mapping, base)

    def test_zero_points_fails(self):
        self.assert_invalid(self.validate_points(0), "f1", "points")

    def test_negative_points_fails(self):
        self.assert_invalid(self.validate_points(-5), "f1", "points")

    def test_fractional_points_fails(self):
        self.assert_invalid(self.validate_points(10.5), "f1", "points")

    def test_missing_points_defaults_to_positive(self):
        base = [make_base_scenario(findings=[{"id": "f1"}, {"id": "f2", "points": 10}])]
        mapping = make_mapping([make_finding("f1"), make_finding("f2", [4, 5])])
        self.assert_valid(self.validate(mapping, base))


class SeedValidationTests(ValidatorTestCase):
    def make_seed_scenario(self, is_true_positive=True, findings=None, title="Scenario One"):
        scenario = make_base_scenario(title=title, is_true_positive=is_true_positive)
        scenario["expected_outcomes"]["key_findings"] = findings or [
            {"id": "f1", "points": 10, "evidence_log_indices": [0, 1], "verdict_support": "malicious"},
            {"id": "f2", "points": 10, "evidence_log_indices": [2, 3], "verdict_support": "supporting"},
        ]
        return scenario

    def validate(self, seed, base=None, mapping=None, **kwargs):
        if base is None:
            first = seed[0]
            base = [
                make_base_scenario(
                    title=first.get("title"),
                    is_true_positive=first.get("is_true_positive"),
                    log_count=len(first.get("initial_logs", [])),
                )
            ]
        if mapping is None:
            canonical = [
                make_seed_fixture(
                    title=scenario.get("title"),
                    is_true_positive=scenario.get("is_true_positive"),
                )
                for scenario in base
            ]
            mapping = mapping_from_seed(canonical)
        return validator.validate_seed(seed, base, mapping=mapping, **kwargs)

    def test_valid_seed_passes(self):
        self.assert_valid(self.validate([self.make_seed_scenario()]))

    def test_seed_with_missing_evidence_array_fails(self):
        scenario = self.make_seed_scenario()
        del scenario["expected_outcomes"]["key_findings"][0]["evidence_log_indices"]
        self.assert_invalid(self.validate([scenario]), "Scenario One", "f1", "empty")

    def test_seed_with_duplicate_index_fails(self):
        scenario = self.make_seed_scenario()
        scenario["expected_outcomes"]["key_findings"][0]["evidence_log_indices"] = [0, 0]
        self.assert_invalid(self.validate([scenario]), "Scenario One", "f1", "duplicate")

    def test_seed_with_out_of_range_index_fails(self):
        scenario = self.make_seed_scenario()
        scenario["expected_outcomes"]["key_findings"][0]["evidence_log_indices"] = [0, 99]
        self.assert_invalid(self.validate([scenario]), "Scenario One", "f1", "out of range")

    def test_seed_without_verdict_support_fails(self):
        scenario = self.make_seed_scenario()
        for finding in scenario["expected_outcomes"]["key_findings"]:
            del finding["verdict_support"]
        self.assert_invalid(self.validate([scenario]), "Scenario One", "f1", "verdict_support")

    def test_seed_with_partial_verdict_support_fails(self):
        scenario = self.make_seed_scenario()
        del scenario["expected_outcomes"]["key_findings"][1]["verdict_support"]
        self.assert_invalid(self.validate([scenario]), "Scenario One", "f2", "verdict_support")

    def test_seed_true_positive_without_malicious_fails(self):
        scenario = self.make_seed_scenario()
        scenario["expected_outcomes"]["key_findings"][0]["verdict_support"] = "benign"
        self.assert_invalid(self.validate([scenario]), "Scenario One", "malicious")

    def test_seed_false_positive_without_benign_fails(self):
        scenario = self.make_seed_scenario(is_true_positive=False)
        self.assert_invalid(self.validate([scenario]), "Scenario One", "benign")

    def test_seed_missing_scenario_fails(self):
        base = [make_base_scenario(), make_base_scenario(title="Scenario Two")]
        self.assert_invalid(
            self.validate([self.make_seed_scenario()], base),
            "Scenario Two",
            "missing scenario",
        )

    def test_seed_extra_scenario_fails(self):
        extra = self.make_seed_scenario(title="Scenario Two")
        self.assert_invalid(
            self.validate([self.make_seed_scenario(), extra], [make_base_scenario()]),
            "Scenario Two",
            "extra scenario",
        )

    def test_seed_duplicate_scenario_titles_fail(self):
        scenario = self.make_seed_scenario()
        self.assert_invalid(
            self.validate([scenario, copy.deepcopy(scenario)]),
            "Scenario One",
            "duplicate scenario",
        )

    def test_seed_duplicate_finding_ids_fail(self):
        scenario = self.make_seed_scenario()
        findings = scenario["expected_outcomes"]["key_findings"]
        findings.append(copy.deepcopy(findings[0]))
        self.assert_invalid(self.validate([scenario]), "Scenario One", "f1", "duplicate finding")

    def test_seed_empty_findings_fail(self):
        scenario = self.make_seed_scenario()
        scenario["expected_outcomes"]["key_findings"] = []
        self.assert_invalid(self.validate([scenario]), "Scenario One", "key_findings", "empty")

    def test_seed_missing_finding_fails(self):
        scenario = self.make_seed_scenario()
        scenario["expected_outcomes"]["key_findings"] = scenario["expected_outcomes"]["key_findings"][:1]
        self.assert_invalid(self.validate([scenario]), "Scenario One", "f2", "missing finding")

    def test_seed_extra_finding_fails(self):
        scenario = self.make_seed_scenario()
        scenario["expected_outcomes"]["key_findings"].append(
            {"id": "f9", "points": 10, "evidence_log_indices": [4], "verdict_support": "supporting"}
        )
        self.assert_invalid(self.validate([scenario]), "Scenario One", "f9", "extra finding")

    def test_seed_malformed_expected_outcomes_fails_cleanly(self):
        scenario = self.make_seed_scenario()
        scenario["expected_outcomes"] = ["not", "an", "object"]
        self.assert_invalid(self.validate([scenario]), "Scenario One", "expected_outcomes")


class SeedMappingBindingTests(ValidatorTestCase):
    def setUp(self):
        self.base = [make_base_scenario()]
        self.seed = [make_seed_fixture()]
        self.mapping = mapping_from_seed(self.seed)

    def test_seed_matching_approved_mapping_passes(self):
        self.assert_valid(
            validator.validate_seed(self.seed, self.base, mapping=self.mapping)
        )

    def test_seed_with_hand_edited_evidence_fails(self):
        self.seed[0]["expected_outcomes"]["key_findings"][0]["evidence_log_indices"] = [4, 5]
        self.assert_invalid(
            validator.validate_seed(self.seed, self.base, mapping=self.mapping),
            "Scenario One",
            "f1",
            "do not match the approved mapping",
        )

    def test_seed_with_reordered_approved_indices_passes(self):
        self.seed[0]["expected_outcomes"]["key_findings"][0]["evidence_log_indices"] = [1, 0]
        self.assert_valid(
            validator.validate_seed(self.seed, self.base, mapping=self.mapping)
        )

    def test_seed_with_hand_edited_verdict_support_fails(self):
        self.seed[0]["expected_outcomes"]["key_findings"][1]["verdict_support"] = "benign"
        self.assert_invalid(
            validator.validate_seed(self.seed, self.base, mapping=self.mapping),
            "Scenario One",
            "f2",
            "verdict_support",
            "does not match the approved mapping",
        )

    def test_seed_without_approved_mapping_block_fails(self):
        unapproved = copy.deepcopy(self.mapping)
        del unapproved["approval"]
        self.assert_invalid(
            validator.validate_seed(self.seed, self.base, mapping=unapproved),
            "approval block is missing",
        )

    def test_seed_with_unapproved_mapping_fails(self):
        self.mapping["approval"]["approved"] = False
        self.assert_invalid(
            validator.validate_seed(self.seed, self.base, mapping=self.mapping),
            "not approved",
        )

    def test_seed_with_hash_mismatched_mapping_fails(self):
        self.mapping["scenarios"][0]["findings"][0]["evidence_log_indices"] = [4, 5]
        self.assert_invalid(
            validator.validate_seed(self.seed, self.base, mapping=self.mapping),
            "hash mismatch",
        )

    def test_seed_with_missing_mapping_file_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "missing_mapping.json"
            errors = validator.validate_seed(
                self.seed, self.base, mapping_path=str(path)
            )
        self.assert_invalid(errors, "Could not load approved evidence mapping")

    def test_explicit_approved_mapping_path_passes(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "approved_mapping.json"
            path.write_text(json.dumps(self.mapping), encoding="utf-8")
            self.assert_valid(
                validator.validate_seed(self.seed, self.base, mapping_path=str(path))
            )


class SeedCliTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.mapping = generate_scenarios.load_evidence_mapping(str(MAPPING_PATH))
        cls.untranslated_seed = generate_scenarios.apply_evidence_mapping(
            generate_scenarios.create_scenarios(), cls.mapping
        )
        cls.full_seed = generate_scenarios.apply_scenario_translations(
            copy.deepcopy(cls.untranslated_seed),
            generate_scenarios.load_scenario_translations_th(),
        )

    def write_seed(self, directory, seed):
        path = Path(directory) / "scenarios_seed.json"
        path.write_text(json.dumps(seed), encoding="utf-8")
        return path

    def write_mapping(self, directory, mapping):
        path = Path(directory) / "evidence_mapping.json"
        path.write_text(json.dumps(mapping), encoding="utf-8")
        return path

    def test_cli_rejects_truncated_seed(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = self.write_seed(tmp, self.full_seed[:1])
            stderr = io.StringIO()
            with redirect_stderr(stderr):
                return_code = validator.main(["--seed", str(path)])

        self.assertEqual(1, return_code)
        self.assertIn("missing scenario", stderr.getvalue())
        self.assertNotIn("Traceback", stderr.getvalue())

    def test_cli_accepts_full_seed(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = self.write_seed(tmp, self.full_seed)
            stderr = io.StringIO()
            with redirect_stderr(stderr):
                return_code = validator.main(["--seed", str(path)])

        self.assertEqual(0, return_code, stderr.getvalue())

    def test_cli_accepts_explicit_approved_mapping_path(self):
        with tempfile.TemporaryDirectory() as tmp:
            seed_path = self.write_seed(tmp, self.full_seed)
            mapping_path = self.write_mapping(tmp, self.mapping)
            stderr = io.StringIO()
            with redirect_stderr(stderr):
                return_code = validator.main(
                    ["--seed", str(seed_path), "--mapping", str(mapping_path)]
                )

        self.assertEqual(0, return_code, stderr.getvalue())

    def test_cli_rejects_hand_edited_seed(self):
        seed = copy.deepcopy(self.full_seed)
        seed[0]["expected_outcomes"]["key_findings"][0]["evidence_log_indices"] = [0]
        with tempfile.TemporaryDirectory() as tmp:
            path = self.write_seed(tmp, seed)
            stderr = io.StringIO()
            with redirect_stderr(stderr):
                return_code = validator.main(["--seed", str(path)])

        self.assertEqual(1, return_code)
        self.assertIn("do not match the approved mapping", stderr.getvalue())
        self.assertNotIn("Traceback", stderr.getvalue())

    def test_cli_rejects_unapproved_mapping_in_seed_mode(self):
        mapping = copy.deepcopy(self.mapping)
        mapping["approval"]["approved"] = False
        with tempfile.TemporaryDirectory() as tmp:
            seed_path = self.write_seed(tmp, self.full_seed)
            mapping_path = self.write_mapping(tmp, mapping)
            stderr = io.StringIO()
            with redirect_stderr(stderr):
                return_code = validator.main(
                    ["--seed", str(seed_path), "--mapping", str(mapping_path)]
                )

        self.assertEqual(1, return_code)
        self.assertIn("not approved", stderr.getvalue())
        self.assertNotIn("Traceback", stderr.getvalue())

    def test_cli_rejects_missing_mapping_in_seed_mode(self):
        with tempfile.TemporaryDirectory() as tmp:
            seed_path = self.write_seed(tmp, self.full_seed)
            mapping_path = Path(tmp) / "missing_mapping.json"
            stderr = io.StringIO()
            with redirect_stderr(stderr):
                return_code = validator.main(
                    ["--seed", str(seed_path), "--mapping", str(mapping_path)]
                )

        self.assertEqual(1, return_code)
        self.assertIn("Could not read mapping", stderr.getvalue())
        self.assertNotIn("Traceback", stderr.getvalue())

    def test_cli_rejects_untranslated_seed_by_default(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = self.write_seed(tmp, self.untranslated_seed)
            stderr = io.StringIO()
            with redirect_stderr(stderr):
                return_code = validator.main(["--seed", str(path)])

        self.assertEqual(1, return_code)
        self.assertIn("missing translations.th", stderr.getvalue())
        self.assertNotIn("Traceback", stderr.getvalue())

    def test_cli_accepts_untranslated_seed_with_opt_out(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = self.write_seed(tmp, self.untranslated_seed)
            stderr = io.StringIO()
            with redirect_stderr(stderr):
                return_code = validator.main(["--seed", str(path), "--no-require-all-th"])

        self.assertEqual(0, return_code, stderr.getvalue())


class WarningTests(ValidatorTestCase):
    def collect(self, mapping, base):
        warnings = []
        errors = self.validate(mapping, base, warnings=warnings)
        return errors, warnings

    def test_shared_log_emits_warning_without_failing(self):
        base = [make_base_scenario()]
        mapping = make_mapping(
            [make_finding("f1", [0, 1]), make_finding("f2", [1, 2])]
        )
        errors, warnings = self.collect(mapping, base)
        self.assert_valid(errors)
        self.assertTrue(any("shared" in warning for warning in warnings), warnings)

    def test_false_positive_all_high_severity_emits_warning(self):
        base = [make_base_scenario(is_true_positive=False)]
        base[0]["initial_logs"] = make_logs(10, severity="high")
        mapping = make_mapping(
            [
                make_finding("f1", [0], support="benign"),
                make_finding("f2", [1], support="supporting"),
            ]
        )
        errors, warnings = self.collect(mapping, base)
        self.assert_valid(errors)
        self.assertTrue(
            any("False Positive" in warning and "high/critical" in warning for warning in warnings),
            warnings,
        )

    def test_true_positive_all_info_severity_emits_warning(self):
        base = [make_base_scenario(is_true_positive=True)]
        base[0]["initial_logs"] = make_logs(10, severity="info")
        mapping = make_mapping(
            [
                make_finding("f1", [0], support="malicious"),
                make_finding("f2", [1], support="supporting"),
            ]
        )
        errors, warnings = self.collect(mapping, base)
        self.assert_valid(errors)
        self.assertTrue(
            any("True Positive" in warning and "info/low" in warning for warning in warnings),
            warnings,
        )

    def test_union_between_forty_and_fifty_percent_emits_warning(self):
        base = [make_base_scenario(log_count=10)]
        mapping = make_mapping(
            [
                make_finding("f1", [0, 1, 2], support="malicious"),
                make_finding("f2", [3], support="supporting"),
            ]
        )
        errors, warnings = self.collect(mapping, base)
        self.assert_valid(errors)
        self.assertTrue(
            any("union" in warning and "40%" in warning for warning in warnings), warnings
        )

    def test_seed_warnings_are_reported_without_failing(self):
        scenario = make_base_scenario(log_count=10)
        scenario["expected_outcomes"]["key_findings"] = [
            {"id": "f1", "points": 10, "evidence_log_indices": [0, 1], "verdict_support": "malicious"},
            {"id": "f2", "points": 10, "evidence_log_indices": [1, 2], "verdict_support": "supporting"},
        ]
        warnings = []
        errors = validator.validate_seed(
            [scenario],
            [scenario],
            mapping=mapping_from_seed([scenario]),
            warnings=warnings,
        )
        self.assert_valid(errors)
        self.assertTrue(any("shared" in warning for warning in warnings), warnings)
        self.assertTrue(any("finding 'f1'" in warning for warning in warnings), warnings)


class ApplyGuardTests(unittest.TestCase):
    def setUp(self):
        self.mapping = generate_scenarios.load_evidence_mapping(str(MAPPING_PATH))

    def base(self):
        return generate_scenarios.create_scenarios()

    def reapprove(self, mapping):
        mapping["approval"]["mapping_sha256"] = validator.mapping_sha256(mapping)
        return mapping

    def test_unknown_scenario_is_rejected(self):
        mapping = copy.deepcopy(self.mapping)
        mapping["scenarios"].append(
            {"scenario_title": "Unknown", "findings": []}
        )
        self.reapprove(mapping)
        with self.assertRaises(ValueError) as caught:
            generate_scenarios.apply_evidence_mapping(self.base(), mapping)
        self.assertIn("Unknown", str(caught.exception))

    def test_unknown_finding_id_is_rejected(self):
        mapping = copy.deepcopy(self.mapping)
        entry = mapping["scenarios"][0]
        entry["findings"].append(
            {
                "finding_id": "not_a_real_finding",
                "evidence_log_indices": [15],
                "rationale": "fabricated",
                "verdict_support": "malicious",
            }
        )
        self.reapprove(mapping)
        with self.assertRaises(ValueError) as caught:
            generate_scenarios.apply_evidence_mapping(self.base(), mapping)
        self.assertIn("not_a_real_finding", str(caught.exception))

    def test_partial_finding_coverage_is_rejected(self):
        mapping = copy.deepcopy(self.mapping)
        mapping["scenarios"][0]["findings"] = mapping["scenarios"][0]["findings"][:1]
        self.reapprove(mapping)
        with self.assertRaises(ValueError) as caught:
            generate_scenarios.apply_evidence_mapping(self.base(), mapping)
        self.assertIn("missing finding", str(caught.exception))

    def test_unapproved_mapping_is_rejected(self):
        mapping = copy.deepcopy(self.mapping)
        mapping["approval"]["approved"] = False
        with self.assertRaises(ValueError) as caught:
            generate_scenarios.apply_evidence_mapping(self.base(), mapping)
        self.assertIn("not approved", str(caught.exception))

    def test_hash_mismatch_is_rejected(self):
        mapping = copy.deepcopy(self.mapping)
        mapping["scenarios"][0]["findings"][0]["evidence_log_indices"] = [15]
        with self.assertRaises(ValueError) as caught:
            generate_scenarios.apply_evidence_mapping(self.base(), mapping)
        self.assertIn("hash mismatch", str(caught.exception))

    def test_malformed_mapping_root_is_rejected(self):
        with self.assertRaises(ValueError):
            generate_scenarios.apply_evidence_mapping(
                self.base(), {"schema_version": {}, "scenarios": []}
            )


class SeedApplicationTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.mapping = generate_scenarios.load_evidence_mapping(str(MAPPING_PATH))

    def test_mapping_applies_when_every_scenario_is_authored(self):
        base = generate_scenarios.create_scenarios()
        mapped_titles = {entry["scenario_title"] for entry in self.mapping["scenarios"]}
        self.assertEqual(15, len(mapped_titles), "the mapping must cover the full scenario set")

        applied = generate_scenarios.apply_evidence_mapping(base, self.mapping)

        for scenario in applied:
            entry = next(e for e in self.mapping["scenarios"] if e["scenario_title"] == scenario["title"])
            by_id = {f["finding_id"]: f for f in entry["findings"]}
            for finding in scenario["expected_outcomes"]["key_findings"]:
                authored = by_id[finding["id"]]
                self.assertEqual(authored["evidence_log_indices"], finding["evidence_log_indices"])
                self.assertEqual(authored["verdict_support"], finding["verdict_support"])

        self.assertEqual([], validator.validate_seed(applied, base))

    def test_real_mapping_passes_complete_approved_validation(self):
        errors = validator.validate_mapping(
            self.mapping,
            generate_scenarios.create_scenarios(),
            require_complete=True,
            require_approval=True,
        )
        self.assertEqual([], errors)

    def test_authored_mapping_chooses_semantic_logs(self):
        entry = self.mapping["scenarios"][0]
        self.assertEqual("Multi-Factor Authentication Bypass (Push Fatigue)", entry["scenario_title"])
        base = next(
            item for item in generate_scenarios.create_scenarios()
            if item["title"] == entry["scenario_title"]
        )
        logs = base["initial_logs"]
        by_id = {f["finding_id"]: f for f in entry["findings"]}
        f1_messages = [logs[i]["message"].lower() for i in by_id["d1_f1"]["evidence_log_indices"]]
        f2_messages = [logs[i]["message"].lower() for i in by_id["d1_f2"]["evidence_log_indices"]]
        self.assertTrue(any("mfa push sent to user 'ajones'" in msg for msg in f1_messages))
        self.assertTrue(any("hijacked session token" in msg for msg in f2_messages))
        self.assertNotEqual([15, 16, 17, 18], by_id["d1_f1"]["evidence_log_indices"])


class AntiRepetitionTests(ValidatorTestCase):
    def test_rejects_banned_legacy_boilerplate_substrings_in_mapping_and_seed(self):
        banned_samples = [
            "SIEM Alert Rule [CORR-9901]: Multi-stage incident correlation triggered on host SRV-WEB01 involving IP 198.51.100.10",
            "Routine network telemetry event 21 logged for internal-service-21.corp.local",
            "Kerberos ticket TGT requested for user account user0@corp.local",
        ]
        for sample in banned_samples:
            with self.subTest(sample=sample):
                base = [make_base_scenario(log_count=10)]
                base[0]["initial_logs"][6]["message"] = sample
                mapping = make_mapping([make_finding("f1", [0, 1]), make_finding("f2", [2, 3])])
                self.assert_invalid(self.validate(mapping, base), "boilerplate")

                seed_scenario = make_seed_fixture()
                seed_scenario["initial_logs"][6]["message"] = sample
                approved = mapping_from_seed([seed_scenario])
                self.assert_invalid(
                    validator.validate_seed([seed_scenario], [seed_scenario], mapping=approved),
                    "boilerplate",
                )

    def test_rejects_message_repeated_more_than_three_times(self):
        base = [make_base_scenario(log_count=10)]
        for idx in (4, 5, 6, 7):
            base[0]["initial_logs"][idx]["message"] = "  User login successful  "
        base[0]["initial_logs"][4]["message"] = "user login successful"
        mapping = make_mapping([make_finding("f1", [0, 1]), make_finding("f2", [2, 3])])
        self.assert_invalid(self.validate(mapping, base), "repeated")

        seed_scenario = copy.deepcopy(base[0])
        seed_scenario["expected_outcomes"]["key_findings"] = [
            {"id": "f1", "points": 10, "evidence_log_indices": [0, 1], "verdict_support": "malicious"},
            {"id": "f2", "points": 10, "evidence_log_indices": [2, 3], "verdict_support": "supporting"},
        ]
        approved = mapping_from_seed([seed_scenario])
        self.assert_invalid(
            validator.validate_seed([seed_scenario], [seed_scenario], mapping=approved),
            "repeated",
        )

    def test_allows_message_repeated_three_times(self):
        base = [make_base_scenario(log_count=10)]
        for idx in (4, 5, 6):
            base[0]["initial_logs"][idx]["message"] = "Heartbeat ping ok"
        mapping = make_mapping([make_finding("f1", [0, 1]), make_finding("f2", [2, 3])])
        self.assert_valid(self.validate(mapping, base))

    def test_requires_at_least_two_non_evidence_decoy_warning_or_medium_logs(self):
        base = [make_base_scenario(log_count=10)]
        # Make only 1 non-evidence log warning; evidence logs being warning must not count
        base[0]["initial_logs"][0]["severity"] = "warning"
        base[0]["initial_logs"][1]["severity"] = "warning"
        base[0]["initial_logs"][8]["severity"] = "info"
        mapping = make_mapping([make_finding("f1", [0, 1]), make_finding("f2", [2, 3])])
        self.assert_invalid(self.validate(mapping, base), "decoy")

        seed_scenario = copy.deepcopy(base[0])
        seed_scenario["expected_outcomes"]["key_findings"] = [
            {"id": "f1", "points": 10, "evidence_log_indices": [0, 1], "verdict_support": "malicious"},
            {"id": "f2", "points": 10, "evidence_log_indices": [2, 3], "verdict_support": "supporting"},
        ]
        approved = mapping_from_seed([seed_scenario])
        self.assert_invalid(
            validator.validate_seed([seed_scenario], [seed_scenario], mapping=approved),
            "decoy",
        )

    def test_rejects_contiguous_evidence_clustering_on_multi_finding_scenario(self):
        base = [make_base_scenario(log_count=28)]
        mapping = make_mapping(
            [
                make_finding("f1", [15, 16], support="malicious"),
                make_finding("f2", [17, 18], support="supporting"),
            ]
        )
        self.assert_invalid(self.validate(mapping, base), "contiguous")

        seed_scenario = copy.deepcopy(base[0])
        seed_scenario["expected_outcomes"]["key_findings"] = [
            {"id": "f1", "points": 10, "evidence_log_indices": [15, 16], "verdict_support": "malicious"},
            {"id": "f2", "points": 10, "evidence_log_indices": [17, 18], "verdict_support": "supporting"},
        ]
        approved = mapping_from_seed([seed_scenario])
        self.assert_invalid(
            validator.validate_seed([seed_scenario], [seed_scenario], mapping=approved),
            "contiguous",
        )


class NoChunkingTests(unittest.TestCase):
    def test_chunking_helper_is_gone(self):
        self.assertFalse(hasattr(generate_scenarios, "assign_evidence_indices"))
        source = Path(generate_scenarios.__file__).read_text(encoding="utf-8")
        self.assertNotIn("assign_evidence_indices", source)
        self.assertNotIn("evidence_start", source)
        self.assertNotIn("chunk_size", source)


class FinalSeedTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.seed = json.loads(
            (SCRIPT_DIR.parent / "scenarios_seed.json").read_text(encoding="utf-8")
        )
        cls.advanced_seed = [
            s
            for s in cls.seed
            if (s.get("difficulty_level") or "advanced").strip().lower() == "advanced"
        ]
        cls.base = generate_scenarios.create_scenarios()

    def test_committed_seed_passes_validation(self):
        self.assertEqual([], validator.validate_seed(self.seed, self.base))

    def test_committed_seed_has_all_scenarios_and_findings(self):
        self.assertEqual(15, len(self.advanced_seed))
        self.assertEqual(27, sum(
            len(scenario["expected_outcomes"]["key_findings"]) for scenario in self.advanced_seed
        ))

    def test_every_committed_finding_has_authored_evidence_and_verdict_support(self):
        for scenario in self.seed:
            for finding in scenario["expected_outcomes"]["key_findings"]:
                self.assertTrue(finding["evidence_log_indices"], finding["id"])
                self.assertIn(
                    finding["verdict_support"],
                    {"malicious", "benign", "supporting"},
                    finding["id"],
                )

    def test_no_scenario_exceeds_the_fifty_percent_union_cap(self):
        for scenario in self.seed:
            union = set()
            for finding in scenario["expected_outcomes"]["key_findings"]:
                union.update(finding["evidence_log_indices"])
            self.assertLessEqual(
                len(union), len(scenario["initial_logs"]) // 2, scenario["title"]
            )

    def test_guest_streaming_scenario_stays_benign(self):
        scenario = next(
            item for item in self.seed
            if item["title"] == "Exorbitant Bandwidth Consumption on Guest Network"
        )
        self.assertFalse(scenario["is_true_positive"])
        finding = scenario["expected_outcomes"]["key_findings"][0]
        self.assertEqual("benign", finding["verdict_support"])
        logs = scenario["initial_logs"]
        evidence_msgs = [logs[i]["message"].lower() for i in finding["evidence_log_indices"]]
        self.assertTrue(any("youtube.com" in msg for msg in evidence_msgs))
        self.assertTrue(any("netflix.com" in msg for msg in evidence_msgs))
        self.assertTrue(any("excessive outbound bandwidth" in msg for msg in evidence_msgs))

    def test_committed_seed_telemetry_is_interleaved_and_varied(self):
        lengths = set()
        for scenario in self.advanced_seed:
            logs = scenario["initial_logs"]
            lengths.add(len(logs))
            self.assertGreaterEqual(len(logs), 28, scenario["title"])
            self.assertLessEqual(len(logs), 42, scenario["title"])

            union = set()
            for finding in scenario["expected_outcomes"]["key_findings"]:
                union.update(finding["evidence_log_indices"])
            sorted_union = sorted(union)
            if len(sorted_union) >= 2:
                # Ensure evidence logs are not all packed in one contiguous range
                span = sorted_union[-1] - sorted_union[0] + 1
                self.assertGreater(span, len(sorted_union), scenario["title"])

            decoy_count = sum(
                1 for idx, log in enumerate(logs)
                if idx not in union and str(log.get("severity", "")).lower() in {"warning", "medium"}
            )
            self.assertGreaterEqual(decoy_count, 2, scenario["title"])
            self.assertLessEqual(decoy_count, 4, scenario["title"])
        self.assertGreater(len(lengths), 1, "scenarios should vary in total log count")


class BilingualTranslationSeedTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.seed = json.loads(
            (SCRIPT_DIR.parent / "scenarios_seed.json").read_text(encoding="utf-8")
        )
        cls.advanced_seed = [
            s
            for s in cls.seed
            if (s.get("difficulty_level") or "advanced").strip().lower() == "advanced"
        ]
        cls.base = generate_scenarios.create_scenarios()

    def test_committed_seed_has_zero_thai_in_initial_logs_and_all_translations(self):
        self.assertEqual(
            [],
            validator.validate_seed(self.seed, self.base, require_all_th=True),
        )
        expected_titles = {s["title"] for s in self.base}
        self.assertEqual(15, len(expected_titles))
        translated = {
            s["title"]
            for s in self.advanced_seed
            if isinstance(s.get("translations"), dict) and s["translations"].get("th")
        }
        self.assertEqual(
            expected_titles,
            translated,
            f"missing Thai translations: {expected_titles - translated}",
        )
        for scenario in self.seed:
            self.assertFalse(
                validator._value_contains_thai(scenario.get("initial_logs", [])),
                f"{scenario['title']} must have zero Thai characters in initial_logs",
            )

    def test_rejects_thai_unicode_inside_initial_logs(self):
        seed_scenario = make_seed_fixture()
        seed_scenario["initial_logs"][0]["message"] = "ตรวจพบข้อความภาษาไทยใน log"
        approved = mapping_from_seed([seed_scenario])
        errors = validator.validate_seed([seed_scenario], [seed_scenario], mapping=approved)
        self.assertTrue(any("prohibited Thai Unicode" in err for err in errors), errors)

    def test_rejects_incomplete_translations_th(self):
        seed_scenario = make_seed_fixture()
        seed_scenario["playbook_steps"] = {
            "containment": [{"id": "c1", "label": "Contain", "explanation": "Why"}],
            "eradication": [{"id": "e1", "label": "Eradicate", "explanation": "Why"}],
            "recovery": [{"id": "r1", "label": "Recover", "explanation": "Why"}],
        }
        seed_scenario["translations"] = {
            "th": {
                "title": "ชื่อไทย",
                "description": "คำอธิบายไทย",
                "tp_fp_explanation": "คำอธิบายเฉลยไทย",
                "playbook_steps": {
                    "c1": {"label": "กักกัน", "explanation": "เหตุผล"}
                },
                "findings": {
                    "f1": {"description": "จุดสังเกต 1", "explanation": "เหตุผล"}
                },
            }
        }
        approved = mapping_from_seed([seed_scenario])
        errors = validator.validate_seed(
            [seed_scenario],
            [seed_scenario],
            mapping=approved,
            require_all_th=True,
        )
        self.assertTrue(any("playbook_steps missing 'e1'" in err for err in errors), errors)
        self.assertTrue(any("findings missing 'f2'" in err for err in errors), errors)

    def test_committed_seed_has_complete_four_beat_stories(self):
        self.assertEqual(15, len(self.advanced_seed))
        beat_keys = ("role_context", "current_activity", "what_happened", "potential_impact")
        for scenario in self.advanced_seed:
            title = scenario["title"]
            en_paras = [p.strip() for p in scenario["description"].split("\n\n") if p.strip()]
            self.assertEqual(3, len(en_paras), f"{title}: expected 3 EN narrative paragraphs")

            translations = scenario.get("translations") or {}
            en_story = (translations.get("en") or {}).get("story") or {}
            th_entry = translations.get("th") or {}
            th_story = th_entry.get("story") or {}

            th_paras = [p.strip() for p in th_entry.get("description", "").split("\n\n") if p.strip()]
            self.assertEqual(3, len(th_paras), f"{title}: expected 3 TH narrative paragraphs")

            for key in beat_keys:
                self.assertTrue(
                    isinstance(en_story.get(key), str) and en_story[key].strip(),
                    f"{title}: missing translations.en.story.{key}",
                )
                self.assertTrue(
                    isinstance(th_story.get(key), str) and th_story[key].strip() and validator._contains_thai(th_story[key]),
                    f"{title}: missing Thai text in translations.th.story.{key}",
                )


if __name__ == "__main__":
    unittest.main(verbosity=2)
