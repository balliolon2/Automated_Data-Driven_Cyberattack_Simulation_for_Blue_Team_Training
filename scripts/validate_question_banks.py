import argparse
import json
import os
import re
import sys
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

SCRIPT_DIR = Path(__file__).resolve().parent
REPO_ROOT = SCRIPT_DIR.parent
REFERENCES_MD = REPO_ROOT / "docs" / "REFERENCES.md"
REFERENCE_SOURCES_JSON = SCRIPT_DIR / "reference_sources.json"
PARSED_ADVANCED_JSON = REPO_ROOT / "parsed_questions.json"
EXAM_DIR = REPO_ROOT / "examination"

THAI_RE = re.compile(r"[\u0E00-\u0E7F]")
REG_ID_RE = re.compile(r"^\|\s*(R\d+)\s*\|", re.MULTILINE)

EXPECTED_DOMAIN_COUNTS = {
    "domain1": 20,
    "domain2": 35,
    "domain3": 25,
    "domain4": 40,
    "domain5": 30,
}

LEVEL_ALLOWED_RIDS = {
    "beginner": {"R11", "R12", "R13"},
    "intermediate": {"R14", "R15", "R16"},
}

OPTION_KEYS = ("A", "B", "C", "D")


def normalize_text(text: str) -> str:
    cleaned = re.sub(r"[*][*]", "", text or "")
    return re.sub(r"\s+", " ", cleaned).strip().lower()


def load_registered_rids(
    references_path: Path = REFERENCES_MD,
    allow_catalog_fallback: bool = False,
) -> set[str]:
    if references_path.is_file():
        content = references_path.read_text(encoding="utf-8")
        return set(REG_ID_RE.findall(content))
    if allow_catalog_fallback:
        return set(load_reference_catalog().get("sources", {}).keys())
    raise FileNotFoundError(f"Canonical reference registry not found: {references_path}")


def load_reference_catalog(catalog_path: Path = REFERENCE_SOURCES_JSON) -> dict:
    with catalog_path.open("r", encoding="utf-8") as f:
        return json.load(f)


def load_advanced_stems(parsed_path: Path = PARSED_ADVANCED_JSON) -> set[str]:
    if not parsed_path.is_file():
        return set()
    with parsed_path.open("r", encoding="utf-8") as f:
        rows = json.load(f)
    return {normalize_text(r.get("question_text", "")) for r in rows if r.get("question_text")}


def validate_en_distractor_breakdown(explanation: str, correct_answer: str) -> list[str]:
    errs = []
    exp = (explanation or "").strip()
    if not exp.startswith(f"Correct Answer: {correct_answer}."):
        errs.append(f"EN explanation must start with 'Correct Answer: {correct_answer}.'")
    for key in OPTION_KEYS:
        if key == correct_answer:
            continue
        if f"Option {key} is incorrect" not in exp:
            errs.append(f"EN explanation missing distractor rationale 'Option {key} is incorrect'")
    return errs


def validate_th_distractor_breakdown(explanation: str, correct_answer: str) -> list[str]:
    errs = []
    exp = (explanation or "").strip()
    if not exp.startswith(f"คำตอบที่ถูกต้อง: {correct_answer}."):
        errs.append(f"TH explanation must start with 'คำตอบที่ถูกต้อง: {correct_answer}.'")
    for key in OPTION_KEYS:
        if key == correct_answer:
            continue
        if f"ตัวเลือก {key} ไม่ถูกต้อง" not in exp:
            errs.append(f"TH explanation missing distractor rationale 'ตัวเลือก {key} ไม่ถูกต้อง'")
    return errs


def check_url_live(url: str, timeout: int = 12) -> tuple[bool, str]:
    headers = {"User-Agent": "Mozilla/5.0 (compatible; SOCTrainerRefCheck/1.0)"}
    for method in ("HEAD", "GET"):
        try:
            req = urllib.request.Request(url, headers=headers, method=method)
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                if 200 <= resp.status < 400:
                    return True, f"HTTP {resp.status}"
                return False, f"HTTP {resp.status}"
        except urllib.error.HTTPError as e:
            if method == "HEAD" and e.code in (403, 405):
                continue
            return False, f"HTTP {e.code}"
        except Exception as e:
            return False, str(e)
    return False, "unreachable"


def validate_question_item(
    q: dict,
    expected_level: str,
    expected_domain: str | None,
    registered_rids: set[str],
    catalog_sources: dict,
) -> list[str]:
    errs = []
    qid = q.get("source_question_key", "<missing-key>")
    prefix = f"[{qid}]"

    if not q.get("source_question_key") or not isinstance(q["source_question_key"], str):
        errs.append(f"{prefix} missing or invalid source_question_key")

    level = q.get("difficulty_level")
    if level != expected_level:
        errs.append(f"{prefix} difficulty_level={level!r}, expected {expected_level!r}")

    domain_id = q.get("domain_id")
    if domain_id not in EXPECTED_DOMAIN_COUNTS:
        errs.append(f"{prefix} invalid domain_id={domain_id!r}")
    elif expected_domain and domain_id != expected_domain:
        errs.append(f"{prefix} domain_id={domain_id!r}, expected {expected_domain!r}")

    if q.get("sub_topic_id") is not None:
        errs.append(f"{prefix} sub_topic_id must be null for {expected_level} in #108, got {q.get('sub_topic_id')!r}")

    if q.get("type") != "multiple_choice":
        errs.append(f"{prefix} type must be 'multiple_choice', got {q.get('type')!r}")

    diff = q.get("difficulty")
    allowed_diffs = (1, 2) if expected_level == "beginner" else (2, 3)
    if not isinstance(diff, int) or isinstance(diff, bool) or diff not in allowed_diffs:
        errs.append(f"{prefix} difficulty must be in {allowed_diffs} for {expected_level}, got {diff!r}")

    if q.get("provenance_type") not in ("authored_from_source", "public_qa"):
        errs.append(f"{prefix} invalid provenance_type={q.get('provenance_type')!r}")

    # Reference & Website URL checks
    source_id = (q.get("source_id") or "").strip()
    source_ref = (q.get("source_ref") or "").strip()
    source_url = (q.get("source_url") or "").strip()

    allowed_rids = LEVEL_ALLOWED_RIDS.get(expected_level, set())
    if source_id not in allowed_rids:
        errs.append(f"{prefix} source_id={source_id!r} not in allowed {sorted(allowed_rids)} for {expected_level}")
    elif source_id not in registered_rids:
        errs.append(f"{prefix} source_id={source_id!r} not registered in docs/REFERENCES.md")

    if not source_ref or not source_ref.startswith(f"[{source_id}] "):
        errs.append(f"{prefix} source_ref must start with '[{source_id}] ', got {source_ref!r}")

    parsed_url = urllib.parse.urlparse(source_url)
    if parsed_url.scheme != "https" or not parsed_url.netloc:
        errs.append(f"{prefix} source_url must be a valid https:// URL, got {source_url!r}")
    else:
        allowed_hosts = set(catalog_sources.get(source_id, {}).get("allowed_hostnames", []))
        if parsed_url.hostname and parsed_url.hostname.lower() not in allowed_hosts:
            errs.append(
                f"{prefix} source_url hostname {parsed_url.hostname!r} not in allowlist {sorted(allowed_hosts)} for {source_id}"
            )

    # Canonical EN purity (0 Thai chars)
    q_text = (q.get("question_text") or "").strip()
    exp_en = (q.get("explanation") or "").strip()
    if not q_text:
        errs.append(f"{prefix} empty question_text")
    for field_name, val in (
        ("question_text", q_text),
        ("explanation", exp_en),
        ("source_ref", source_ref),
        ("source_url", source_url),
    ):
        if THAI_RE.search(val):
            errs.append(f"{prefix} Thai Unicode forbidden in canonical EN field '{field_name}'")

    # Options & Correct Answer
    options = q.get("options")
    correct_answer = (q.get("correct_answer") or "").strip()
    if correct_answer not in OPTION_KEYS:
        errs.append(f"{prefix} invalid correct_answer={correct_answer!r}")

    if not isinstance(options, dict) or set(options.keys()) != set(OPTION_KEYS):
        errs.append(f"{prefix} options must have exact keys A, B, C, D")
    else:
        seen_opts = set()
        for k in OPTION_KEYS:
            v = (options.get(k) or "").strip()
            if not v:
                errs.append(f"{prefix} empty EN option {k}")
            if THAI_RE.search(v):
                errs.append(f"{prefix} Thai Unicode forbidden in canonical EN option {k}")
            nv = normalize_text(v)
            if nv in seen_opts:
                errs.append(f"{prefix} duplicate EN option text for {k}")
            seen_opts.add(nv)

    if correct_answer in OPTION_KEYS:
        for e in validate_en_distractor_breakdown(exp_en, correct_answer):
            errs.append(f"{prefix} {e}")

    # Thai translation checks
    th = (q.get("translations") or {}).get("th")
    if not isinstance(th, dict):
        errs.append(f"{prefix} missing translations.th object")
    else:
        th_q = (th.get("question_text") or "").strip()
        th_exp = (th.get("explanation") or "").strip()
        th_opts = th.get("options")

        if not th_q or not THAI_RE.search(th_q):
            errs.append(f"{prefix} translations.th.question_text must be non-empty Thai")
        if not th_exp or not THAI_RE.search(th_exp):
            errs.append(f"{prefix} translations.th.explanation must be non-empty Thai")

        if not isinstance(th_opts, dict) or set(th_opts.keys()) != set(OPTION_KEYS):
            errs.append(f"{prefix} translations.th.options must have exact keys A, B, C, D")
        else:
            for k in OPTION_KEYS:
                if not (th_opts.get(k) or "").strip():
                    errs.append(f"{prefix} empty TH option {k}")

        if correct_answer in OPTION_KEYS:
            for e in validate_th_distractor_breakdown(th_exp, correct_answer):
                errs.append(f"{prefix} {e}")

    return errs


def validate_banks(
    levels: list[str],
    check_urls: bool = False,
    pilot_file: Path | None = None,
    allow_catalog_fallback: bool = False,
) -> tuple[list[str], dict]:
    errors: list[str] = []
    registered_rids = load_registered_rids(allow_catalog_fallback=allow_catalog_fallback)
    catalog = load_reference_catalog()
    catalog_sources = catalog.get("sources", {})
    advanced_stems = load_advanced_stems()

    seen_keys: set[str] = set()
    seen_stems: set[str] = set()
    unique_urls: set[str] = set()
    counts: dict[str, dict[str, int]] = {}

    if pilot_file is not None:
        if not pilot_file.is_file():
            return [f"Pilot file not found: {pilot_file}"], {}
        with pilot_file.open("r", encoding="utf-8") as f:
            items = json.load(f)
        for q in items:
            lvl = q.get("difficulty_level", "")
            dom = q.get("domain_id", "")
            counts.setdefault(lvl, {})
            counts[lvl][dom] = counts[lvl].get(dom, 0) + 1
            errors.extend(validate_question_item(q, lvl, dom, registered_rids, catalog_sources))
            k = q.get("source_question_key", "")
            if k in seen_keys:
                errors.append(f"Duplicate source_question_key: {k}")
            seen_keys.add(k)
            stem = normalize_text(q.get("question_text", ""))
            if stem in seen_stems:
                errors.append(f"Duplicate EN question_text stem in pilot: {k}")
            if stem in advanced_stems:
                errors.append(f"Pilot question overlaps advanced SY0-701 bank: {k}")
            seen_stems.add(stem)
            if q.get("source_url"):
                unique_urls.add(q["source_url"].strip())
    else:
        for level in levels:
            counts[level] = {}
            for domain_id, expected_count in EXPECTED_DOMAIN_COUNTS.items():
                bank_path = EXAM_DIR / level / f"{domain_id}.json"
                if not bank_path.is_file():
                    errors.append(f"Missing question bank file: {bank_path.relative_to(REPO_ROOT)}")
                    continue
                with bank_path.open("r", encoding="utf-8") as f:
                    items = json.load(f)
                if not isinstance(items, list):
                    errors.append(f"{bank_path.relative_to(REPO_ROOT)} must contain a JSON array")
                    continue
                counts[level][domain_id] = len(items)
                if len(items) != expected_count:
                    errors.append(
                        f"{level}/{domain_id}.json has {len(items)} questions, expected {expected_count}"
                    )
                for q in items:
                    errors.extend(
                        validate_question_item(q, level, domain_id, registered_rids, catalog_sources)
                    )
                    k = q.get("source_question_key", "")
                    if k in seen_keys:
                        errors.append(f"Duplicate source_question_key across banks: {k}")
                    seen_keys.add(k)
                    stem = normalize_text(q.get("question_text", ""))
                    if stem in seen_stems:
                        errors.append(f"Duplicate EN question_text stem: {k}")
                    if stem in advanced_stems:
                        errors.append(f"Question overlaps advanced SY0-701 bank: {k}")
                    seen_stems.add(stem)
                    if q.get("source_url"):
                        unique_urls.add(q["source_url"].strip())

    if check_urls and unique_urls:
        for url in sorted(unique_urls):
            ok, detail = check_url_live(url)
            if not ok:
                errors.append(f"Live URL check failed ({detail}): {url}")

    summary = {
        "counts": counts,
        "unique_urls_checked": len(unique_urls) if check_urls else 0,
        "unique_urls_total": len(unique_urls),
    }
    return errors, summary


def main() -> int:
    parser = argparse.ArgumentParser(description="Validate Beginner & Intermediate cited bilingual question banks.")
    parser.add_argument(
        "--levels",
        nargs="+",
        default=["beginner", "intermediate"],
        choices=["beginner", "intermediate"],
        help="Difficulty levels to validate (default: beginner intermediate)",
    )
    parser.add_argument(
        "--check-urls",
        action="store_true",
        help="Verify live HTTP reachability (2xx/3xx) for every unique source_url",
    )
    parser.add_argument(
        "--pilot-file",
        type=Path,
        default=None,
        help="Validate a standalone pilot JSON file instead of full examination/{level}/ banks",
    )
    args = parser.parse_args()

    errors, summary = validate_banks(
        levels=args.levels,
        check_urls=args.check_urls,
        pilot_file=args.pilot_file,
    )
    if errors:
        print(f"VALIDATION FAILED with {len(errors)} error(s):", file=sys.stderr)
        for err in errors[:40]:
            print(f"  - {err}", file=sys.stderr)
        if len(errors) > 40:
            print(f"  ... and {len(errors) - 40} more errors.", file=sys.stderr)
        return 1

    print("Question bank validation PASSED.")
    print(json.dumps(summary, indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main())
