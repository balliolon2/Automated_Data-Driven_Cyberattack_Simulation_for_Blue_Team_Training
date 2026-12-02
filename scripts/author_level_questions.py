import argparse
from concurrent.futures import ThreadPoolExecutor, as_completed
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

SCRIPT_DIR = Path(__file__).resolve().parent
REPO_ROOT = SCRIPT_DIR.parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

import validate_question_banks as vqb

PILOT_JSON = SCRIPT_DIR / "pilot_questions.json"
PILOT_BRIEF_MD = SCRIPT_DIR / "pilot_questions_brief.md"

DOMAIN_TOPICS = {
    "beginner": {
        "domain1": (
            "General Security Concepts (High School / Everyday Cyber Hygiene): "
            "CIA Triad in plain terms (keeping secrets private, preventing tampering, keeping files accessible), "
            "strong unique passwords & password managers, MFA/2FA (authenticator app vs SMS), "
            "software & OS updates, physical device locking, least privilege in daily accounts."
        ),
        "domain2": (
            "Threats, Vulnerabilities & Mitigations (Everyday Life): "
            "phishing emails, smishing (fake parcel/bank SMS), vishing (call-center scams), "
            "LINE/social media impersonation, fake QR codes, malicious attachments & fake app downloads, "
            "ransomware basics, credential stuffing from password reuse, outdated software risks."
        ),
        "domain3": (
            "Security Architecture (Home, School & Mobile Basics): "
            "HTTPS padlock vs HTTP, home Wi-Fi security (WPA3/WPA2 & changing default router passwords), "
            "public Wi-Fi risks & VPN basics, 3-2-1 offline/cloud backups, separating guest Wi-Fi/IoT devices, "
            "official app stores & browser privacy settings."
        ),
        "domain4": (
            "Security Operations (Everyday Monitoring & Incident Response): "
            "spotting suspicious login alerts, denying unexpected MFA prompts, reporting phishing to IT/school/bank, "
            "disconnecting an infected device from Wi-Fi, recovering from ransomware using clean backups (never paying ransom), "
            "checking account activity & revoking unknown sessions, turning on automatic updates & antivirus."
        ),
        "domain5": (
            "Security Management (Digital Citizenship, Privacy & Policies): "
            "personal data privacy & PDPA basics (national ID, OTP, home address), oversharing on social media, "
            "acceptable use rules at school/work, checking app permissions, verifying urgent requests via official phone numbers, "
            "reporting cybercrime/scams to official channels (NCSA Thailand / ThaiCERT / bank hotline)."
        ),
    },
    "intermediate": {
        "domain1": (
            "Security Concepts (CS/CPE Undergrad & Junior SOC): "
            "CIA Triad & non-repudiation, authentication vs authorization (OAuth2, OIDC, JWT, MFA), "
            "RBAC/ABAC & principle of least privilege, defense in depth, Zero Trust principles (NIST SP 800-207), "
            "symmetric vs asymmetric encryption, cryptographic hashing & salting (Argon2/bcrypt), TLS handshake & PKI certificates."
        ),
        "domain2": (
            "Threats, Vulnerabilities & Mitigations (Applied Web & Enterprise Security): "
            "OWASP Top 10:2021 (Broken Access Control/IDOR, SQL Injection, XSS, CSRF, SSRF, Security Misconfiguration), "
            "MITRE ATT&CK initial access, credential access, privilege escalation, lateral movement, persistence, "
            "parameterized queries, output encoding, CSRF tokens, input validation, dependency/supply-chain CVEs."
        ),
        "domain3": (
            "Security Architecture (Network, Cloud & Application Design): "
            "network segmentation, VLANs, DMZ, stateful firewalls & WAF, reverse proxies, "
            "TLS 1.3 & HSTS, secure session management (HttpOnly/Secure/SameSite cookies, session rotation), "
            "secrets management & KMS, Zero Trust micro-segmentation, cloud IAM & S3/storage least privilege."
        ),
        "domain4": (
            "Security Operations (SOC Triage, Logging & Incident Response): "
            "NIST SP 800-61r3 incident response lifecycle (Preparation, Detection & Analysis, Containment, Eradication, Recovery, Post-Incident), "
            "SIEM correlation & log analysis (auth logs, HTTP access logs, firewall/IDS/EDR alerts), "
            "True Positive vs False Positive triage, OWASP secure logging (avoiding sensitive data in logs, preventing log injection), "
            "MITRE ATT&CK detection mapping, IOCs, digital forensics evidence preservation & chain of custody."
        ),
        "domain5": (
            "Security Management (Risk, Governance, Compliance & Frameworks): "
            "NIST SP 800-30r1 risk assessment (threat, vulnerability, likelihood, impact, residual risk, risk treatment: mitigate/transfer/avoid/accept), "
            "NIST SP 800-53r5 control families & CSF 2.0 functions (Govern, Identify, Protect, Detect, Respond, Recover), "
            "NIST NICE Workforce Framework roles, ISC2 CC governance/BCP/DRP (RPO, RTO, BIA), "
            "vulnerability management & CVSS prioritization, security awareness & change management."
        ),
    },
}


def load_llm_config() -> dict:
    cfg = {}
    env_path = REPO_ROOT / ".env"
    if env_path.is_file():
        for raw_line in env_path.read_text(encoding="utf-8").splitlines():
            line = raw_line.strip()
            if not line or line.startswith("#") or "=" not in line:
                continue
            k, v = line.split("=", 1)
            k = k.strip()
            v = v.strip().strip('"').strip("'")
            if k in ("LLM_API_KEY", "LLM_BASE_URL", "LLM_MODEL"):
                cfg[k] = v
    for k in ("LLM_API_KEY", "LLM_BASE_URL", "LLM_MODEL"):
        if os.environ.get(k):
            cfg[k] = os.environ[k]
    missing = [k for k in ("LLM_API_KEY", "LLM_BASE_URL", "LLM_MODEL") if not cfg.get(k)]
    if missing:
        raise RuntimeError(f"Missing required LLM configuration in .env or environment: {', '.join(missing)}")
    return cfg


def extract_json_object(raw_text: str) -> dict:
    cleaned = raw_text.strip()
    if cleaned.startswith("```"):
        cleaned = re.sub(r"^```(?:json)?\s*", "", cleaned)
        cleaned = re.sub(r"\s*```$", "", cleaned)
    start = cleaned.find("{")
    end = cleaned.rfind("}")
    if start >= 0 and end > start:
        cleaned = cleaned[start : end + 1]
    return json.loads(cleaned)


def sources_for_level_domain(catalog: dict, level: str, domain_id: str) -> list[dict]:
    entries = []
    for rid, meta in catalog.get("sources", {}).items():
        if meta.get("track") != level:
            continue
        for u in meta.get("urls", []):
            if domain_id in u.get("domains", []):
                entries.append({"source_id": rid, "source_ref": u["ref"], "source_url": u["url"]})
    if not entries:
        for rid, meta in catalog.get("sources", {}).items():
            if meta.get("track") != level:
                continue
            for u in meta.get("urls", []):
                entries.append({"source_id": rid, "source_ref": u["ref"], "source_url": u["url"]})
    return entries


def generate_batch_via_llm(
    level: str,
    domain_id: str,
    slots: list[dict],
    existing_stems: list[str],
    llm_cfg: dict,
    retry_hint: str = "",
) -> list[dict]:
    tone_guide = (
        "Target audience: Thai high school students / non-technical beginners. "
        "Use realistic everyday scenarios (school email, SMS/LINE scams, home/public Wi-Fi, passwords, 2FA, mobile apps, backups, privacy). "
        "Thai translation MUST use friendly, accessible everyday Thai with simple English terms in parentheses where helpful (e.g., 'การยืนยันตัวตนสองชั้น (MFA)')."
        if level == "beginner"
        else "Target audience: Computer Science / Computer Engineering undergraduates & junior SOC analysts. "
        "Use applied technical scenarios (web/API vulnerabilities, TLS/PKI, IAM/RBAC, SIEM/firewall/IDS logs, NIST IR phases, risk/CVSS, MITRE ATT&CK). "
        "Thai translation MUST use clean Hybrid Bilingual Thai (natural Thai prose retaining standard English technical terms/acronyms like 'SQL Injection', 'RBAC', 'SIEM', 'TLS 1.3', 'RPO/RTO')."
    )

    system_prompt = (
        f"You are a senior cybersecurity curriculum author writing original, authoritative bilingual (EN + TH) "
        f"multiple-choice assessment questions for the {level.upper()} track.\n"
        f"{tone_guide}\n\n"
        "STRICT OUTPUT & FORMAT RULES:\n"
        "1. Author ORIGINAL questions strictly grounded in the assigned official website reference for each slot. Do NOT copy copyrighted exam dumps.\n"
        "2. Canonical English fields (`question_text`, `options`, `explanation`) MUST contain ZERO Thai characters.\n"
        "3. Each question MUST have exactly 4 distinct, plausible options with keys A, B, C, D, and MUST use the exact `correct_answer` letter specified for that slot.\n"
        "4. Canonical EN `explanation` MUST strictly follow this Distractor Breakdown format:\n"
        "   'Correct Answer: <CORRECT>. <Clear rationale why CORRECT is right.> Option <W1> is incorrect because <reason>. Option <W2> is incorrect because <reason>. Option <W3> is incorrect because <reason>.'\n"
        "5. Thai `translations.th.explanation` MUST strictly follow this Thai Distractor Breakdown format:\n"
        "   'คำตอบที่ถูกต้อง: <CORRECT>. <อธิบายเหตุผลที่ถูกต้อง> ตัวเลือก <W1> ไม่ถูกต้อง เพราะ<เหตุผล> ตัวเลือก <W2> ไม่ถูกต้อง เพราะ<เหตุผล> ตัวเลือก <W3> ไม่ถูกต้อง เพราะ<เหตุผล>'\n"
        "6. Preserve `source_question_key`, `source_id`, `source_ref`, `source_url`, and `correct_answer` EXACTLY as assigned in each slot.\n"
        "7. Every question in the batch must test a distinct concept and must NOT repeat any previously used scenario/stem.\n"
        "8. Output ONLY valid JSON matching:\n"
        '{"items":[{"source_question_key":"...","correct_answer":"A","difficulty":1,"question_text":"...","options":{"A":"...","B":"...","C":"...","D":"..."},"explanation":"...","translations":{"th":{"question_text":"...","options":{"A":"...","B":"...","C":"...","D":"..."},"explanation":"..."}}}]}'
    )

    recent_stems = existing_stems[-25:]
    user_payload = {
        "difficulty_level": level,
        "domain_id": domain_id,
        "domain_focus": DOMAIN_TOPICS[level][domain_id],
        "slots": slots,
        "avoid_repeating_stems": recent_stems,
    }
    user_content = (
        f"Generate {len(slots)} distinct, high-quality bilingual questions for {level}/{domain_id}:\n"
        f"{json.dumps(user_payload, ensure_ascii=False)}"
    )
    if retry_hint:
        user_content += f"\n\nFix these validation errors from the previous attempt:\n{retry_hint}"

    req_body = json.dumps(
        {
            "model": llm_cfg["LLM_MODEL"],
            "temperature": 0.5,
            "response_format": {"type": "json_object"},
            "messages": [
                {"role": "system", "content": system_prompt},
                {"role": "user", "content": user_content},
            ],
        }
    ).encode("utf-8")

    endpoint = llm_cfg["LLM_BASE_URL"].rstrip("/") + "/chat/completions"
    req = urllib.request.Request(
        endpoint,
        data=req_body,
        headers={
            "Content-Type": "application/json",
            "Authorization": f"Bearer {llm_cfg['LLM_API_KEY']}",
        },
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=150) as resp:
        data = json.loads(resp.read().decode("utf-8"))
    content = data["choices"][0]["message"]["content"]
    parsed = extract_json_object(content)
    return parsed.get("items") or []


def assemble_and_validate_batch(
    raw_items: list[dict],
    slots: list[dict],
    level: str,
    domain_id: str,
    registered_rids: set[str],
    catalog_sources: dict,
    seen_stems: set[str],
) -> tuple[list[dict], list[str]]:
    by_key = {it.get("source_question_key"): it for it in raw_items if isinstance(it, dict)}
    valid_items = []
    errors = []

    for slot in slots:
        key = slot["source_question_key"]
        raw = by_key.get(key)
        if not raw:
            errors.append(f"[{key}] missing from LLM response")
            continue

        default_diff = 1 if level == "beginner" else 3
        diff_val = raw.get("difficulty", default_diff)
        if not isinstance(diff_val, int):
            diff_val = default_diff
        diff_val = max(1, min(2, diff_val)) if level == "beginner" else max(2, min(3, diff_val))

        item = {
            "source_question_key": key,
            "difficulty_level": level,
            "domain_id": domain_id,
            "sub_topic_id": None,
            "type": "multiple_choice",
            "difficulty": diff_val,
            "provenance_type": "authored_from_source",
            "source_id": slot["source_id"],
            "source_ref": slot["source_ref"],
            "source_url": slot["source_url"],
            "question_text": (raw.get("question_text") or "").strip(),
            "options": raw.get("options"),
            "correct_answer": slot["correct_answer"],
            "explanation": (raw.get("explanation") or "").strip(),
            "translations": raw.get("translations"),
        }
        item_errs = vqb.validate_question_item(
            item, level, domain_id, registered_rids, catalog_sources
        )
        stem = vqb.normalize_text(item["question_text"])
        if stem in seen_stems:
            item_errs.append(f"[{key}] duplicate question_text stem")
        if item_errs:
            errors.extend(item_errs)
        else:
            valid_items.append(item)

    return valid_items, errors


def author_slots(
    level: str,
    domain_id: str,
    slots: list[dict],
    existing_stems: list[str],
    seen_stems: set[str],
    registered_rids: set[str],
    catalog_sources: dict,
    llm_cfg: dict,
    max_attempts: int = 4,
) -> list[dict]:
    pending = list(slots)
    collected: dict[str, dict] = {}
    hint = ""

    for attempt in range(1, max_attempts + 1):
        if not pending:
            break
        try:
            raw_items = generate_batch_via_llm(
                level, domain_id, pending, existing_stems, llm_cfg, retry_hint=hint
            )
        except Exception as e:
            hint = f"API/JSON error: {e}"
            print(f"  [retry {attempt}/{max_attempts}] {level}/{domain_id}: {e}", file=sys.stderr)
            time.sleep(2 * attempt)
            continue

        valid_items, errs = assemble_and_validate_batch(
            raw_items, pending, level, domain_id, registered_rids, catalog_sources, seen_stems
        )
        for it in valid_items:
            collected[it["source_question_key"]] = it
            stem = vqb.normalize_text(it["question_text"])
            seen_stems.add(stem)
            existing_stems.append(it["question_text"])

        pending = [s for s in pending if s["source_question_key"] not in collected]
        if pending:
            hint = "\n".join(errs[:12])
            print(
                f"  [retry {attempt}/{max_attempts}] {level}/{domain_id}: {len(pending)} slot(s) need fix ({errs[0] if errs else 'incomplete'})",
                file=sys.stderr,
            )
            time.sleep(1)

    if pending:
        raise RuntimeError(
            f"Failed to author {len(pending)} slot(s) for {level}/{domain_id}: {[s['source_question_key'] for s in pending]}"
        )
    return [collected[s["source_question_key"]] for s in slots]


def write_pilot_brief(pilot_items: list[dict]) -> None:
    lines = [
        "# Pilot Batch Calibration Brief (10 Questions — Issue #108 / #129)",
        "",
        "This brief presents **10 reference-grounded bilingual questions** (5 Beginner + 5 Intermediate, 1 per domain) for difficulty calibration, Thai tone review, and website citation verification before scaling to all 300 questions.",
        "",
    ]
    for level in ("beginner", "intermediate"):
        lines.append(f"## {level.capitalize()} Track (5 Sample Questions)")
        lines.append("")
        for q in [x for x in pilot_items if x["difficulty_level"] == level]:
            th = q["translations"]["th"]
            lines.append(f"### `{q['source_question_key']}` — `{q['domain_id']}` (Answer: `{q['correct_answer']}`)")
            lines.append(f"- **Source:** [{q['source_ref']}]({q['source_url']})")
            lines.append(f"- **EN:** {q['question_text']}")
            for k in ("A", "B", "C", "D"):
                lines.append(f"  - **{k}.** {q['options'][k]}")
            lines.append(f"- **EN Explanation:** {q['explanation']}")
            lines.append(f"- **TH:** {th['question_text']}")
            for k in ("A", "B", "C", "D"):
                lines.append(f"  - **{k}.** {th['options'][k]}")
            lines.append(f"- **TH Explanation:** {th['explanation']}")
            lines.append("")
    PILOT_BRIEF_MD.write_text("\n".join(lines), encoding="utf-8")


def run_pilot(llm_cfg: dict) -> int:
    catalog = vqb.load_reference_catalog()
    catalog_sources = catalog["sources"]
    registered_rids = vqb.load_registered_rids()
    seen_stems = vqb.load_advanced_stems()
    pilot_items: list[dict] = []

    answer_cycle = ("A", "B", "C", "D")
    idx = 0
    for level in ("beginner", "intermediate"):
        for domain_id in vqb.EXPECTED_DOMAIN_COUNTS:
            src_pool = sources_for_level_domain(catalog, level, domain_id)
            chosen_src = src_pool[idx % len(src_pool)]
            slot = {
                "source_question_key": f"{level}:{domain_id}:pilot01",
                "correct_answer": answer_cycle[idx % 4],
                "source_id": chosen_src["source_id"],
                "source_ref": chosen_src["source_ref"],
                "source_url": chosen_src["source_url"],
            }
            idx += 1
            print(f"Authoring pilot question {slot['source_question_key']} ({chosen_src['source_id']})...")
            batch = author_slots(
                level, domain_id, [slot], [], seen_stems, registered_rids, catalog_sources, llm_cfg
            )
            pilot_items.extend(batch)

    PILOT_JSON.write_text(json.dumps(pilot_items, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    write_pilot_brief(pilot_items)
    print(f"Wrote {len(pilot_items)} pilot questions to {PILOT_JSON.relative_to(REPO_ROOT)} and {PILOT_BRIEF_MD.relative_to(REPO_ROOT)}.")

    errs, summary = vqb.validate_banks(levels=[], check_urls=True, pilot_file=PILOT_JSON)
    if errs:
        print("Pilot validation failed:", file=sys.stderr)
        for e in errs:
            print(f"  - {e}", file=sys.stderr)
        return 1
    print("Pilot validation (with live URL check) PASSED:", json.dumps(summary))
    return 0


def author_domain_file(
    level: str,
    domain_id: str,
    target_count: int,
    catalog: dict,
    registered_rids: set[str],
    llm_cfg: dict,
    batch_size: int = 5,
) -> tuple[str, int]:
    out_dir = vqb.EXAM_DIR / level
    out_dir.mkdir(parents=True, exist_ok=True)
    out_path = out_dir / f"{domain_id}.json"

    items: list[dict] = []
    if out_path.is_file():
        items = json.loads(out_path.read_text(encoding="utf-8"))

    seen_stems = vqb.load_advanced_stems()
    existing_stems: list[str] = []
    for it in items:
        seen_stems.add(vqb.normalize_text(it.get("question_text", "")))
        existing_stems.append(it.get("question_text", ""))

    src_pool = sources_for_level_domain(catalog, level, domain_id)
    answer_cycle = ("A", "B", "C", "D")

    while len(items) < target_count:
        start_num = len(items) + 1
        end_num = min(target_count, len(items) + batch_size)
        slots = []
        for n in range(start_num, end_num + 1):
            src = src_pool[(n - 1) % len(src_pool)]
            slots.append(
                {
                    "source_question_key": f"{level}:{domain_id}:{n:03d}",
                    "correct_answer": answer_cycle[(n - 1) % 4],
                    "source_id": src["source_id"],
                    "source_ref": src["source_ref"],
                    "source_url": src["source_url"],
                }
            )
        print(f"Authoring {level}/{domain_id} ({start_num}..{end_num}/{target_count})...")
        batch = author_slots(
            level,
            domain_id,
            slots,
            existing_stems,
            seen_stems,
            registered_rids,
            catalog["sources"],
            llm_cfg,
        )
        items.extend(batch)
        out_path.write_text(json.dumps(items, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")

    return f"{level}/{domain_id}", len(items)


def run_level_authoring(levels: list[str], llm_cfg: dict, workers: int = 3, batch_size: int = 5) -> int:
    catalog = vqb.load_reference_catalog()
    registered_rids = vqb.load_registered_rids()

    tasks = []
    for level in levels:
        for domain_id, count in vqb.EXPECTED_DOMAIN_COUNTS.items():
            tasks.append((level, domain_id, count))

    with ThreadPoolExecutor(max_workers=workers) as pool:
        futs = [
            pool.submit(
                author_domain_file, level, domain_id, count, catalog, registered_rids, llm_cfg, batch_size
            )
            for level, domain_id, count in tasks
        ]
        for fut in as_completed(futs):
            label, total = fut.result()
            print(f"Completed {label}: {total} questions.")

    errs, summary = vqb.validate_banks(levels=levels, check_urls=True)
    if errs:
        print(f"Validation FAILED with {len(errs)} error(s):", file=sys.stderr)
        for e in errs[:30]:
            print(f"  - {e}", file=sys.stderr)
        return 1
    print("Full validation (with live URL check) PASSED:", json.dumps(summary, indent=2))
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description="Author cited bilingual Beginner/Intermediate question banks.")
    parser.add_argument("--pilot", action="store_true", help="Generate 10-question Pilot Batch & Brief")
    parser.add_argument(
        "--level",
        choices=["beginner", "intermediate", "all"],
        default=None,
        help="Generate full 150-question bank(s) for beginner, intermediate, or all",
    )
    parser.add_argument("--workers", type=int, default=3, help="Concurrent domain workers (default: 3)")
    parser.add_argument("--batch-size", type=int, default=5, help="Questions per LLM call (default: 5)")
    args = parser.parse_args()

    llm_cfg = load_llm_config()
    if args.pilot:
        return run_pilot(llm_cfg)
    if args.level:
        levels = ["beginner", "intermediate"] if args.level == "all" else [args.level]
        return run_level_authoring(levels, llm_cfg, workers=args.workers, batch_size=args.batch_size)

    parser.print_help()
    return 1


if __name__ == "__main__":
    sys.exit(main())
