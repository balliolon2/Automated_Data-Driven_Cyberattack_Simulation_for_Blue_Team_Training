import argparse
import json
import os
import re
import sys
from urllib.parse import urlparse

THAI_CHAR_RE = re.compile(r"[\u0E00-\u0E7F]")
MARKDOWN_HTTPS_LINK_RE = re.compile(r"\]\((https://[^)\s]+)\)")
CODE_BLOCK_RE = re.compile(r"```.*?```", flags=re.DOTALL)
PILOT_DOMAIN_IDS = {"domain1"}
PILOT_SUBTOPIC_IDS = {"1.1", "1.2", "1.3", "1.4"}
LEVEL_PILOT_SUBTOPIC_IDS = {
    "beginner": {"b1.1", "b1.2"},
    "intermediate": {"i1.1", "i1.2"},
}
MAX_ESSENTIAL_EN_WORDS = 620
MAX_ESSENTIAL_TH_CHARS = 4000
BEGINNER_MAX_ESSENTIAL_EN_WORDS = 550
BEGINNER_MAX_ESSENTIAL_TH_CHARS = 3500

BEGINNER_DOMAIN_TITLES = {
    "domain1": "Domain 1: Everyday Security Concepts",
    "domain2": "Domain 2: Recognizing Scams & Malware",
    "domain3": "Domain 3: Safe Wi-Fi, Devices & Backups",
    "domain4": "Domain 4: Spotting & Responding to Attacks",
    "domain5": "Domain 5: Privacy, Habits & Reporting",
}

INTERMEDIATE_DOMAIN_TITLES = {
    "domain1": "Domain 1: Security Principles & Controls",
    "domain2": "Domain 2: Threats, Vulnerabilities & Web Attacks",
    "domain3": "Domain 3: Network, Cloud & Data Protection",
    "domain4": "Domain 4: SIEM Triage & Incident Response",
    "domain5": "Domain 5: Risk, Governance & Compliance",
}

BEGINNER_SUBTOPIC_SPECS = [
    ("b1.1", "domain1", 1, "Everyday Security Basics & The CIA Triad", "domain1/b1_1_cia_and_security_basics.md", "https://www.nist.gov/itl/smallbusinesscyber/cybersecurity-basics"),
    ("b1.2", "domain1", 2, "Strong Passwords, Passkeys & Multi-Factor Authentication (MFA)", "domain1/b1_2_passwords_and_mfa.md", "https://www.cisa.gov/secure-our-world/turn-mfa"),
    ("b2.1", "domain2", 1, "Spotting Phishing Emails, Fake SMS & Call-Center Scams", "domain2/b2_1_phishing_and_scams.md", "https://www.cisa.gov/secure-our-world/recognize-and-report-phishing"),
    ("b2.2", "domain2", 2, "Malware Popups, Fake Downloads & Keeping Apps Updated", "domain2/b2_2_malware_and_updates.md", "https://www.cisa.gov/secure-our-world/update-software"),
    ("b3.1", "domain3", 1, "Safe Home & Public Wi-Fi, HTTPS & Device Locks", "domain3/b3_1_safe_wifi_and_devices.md", "https://www.nist.gov/itl/smallbusinesscyber/cybersecurity-basics"),
    ("b3.2", "domain3", 2, "Protecting Personal Files & Smart Backups (3-2-1 Rule)", "domain3/b3_2_backups_and_file_safety.md", "https://www.cisa.gov/stopransomware"),
    ("b4.1", "domain4", 1, "Recognizing Account Takeover & Unusual Device Signs", "domain4/b4_1_spotting_account_takeover.md", "https://www.cisa.gov/secure-our-world"),
    ("b4.2", "domain4", 2, "First Steps When Hacked: Disconnect, Change Passwords & Report", "domain4/b4_2_what_to_do_when_hacked.md", "https://www.ncsa.or.th/"),
    ("b5.1", "domain5", 1, "Personal Data Privacy, Social Media & Basic PDPA Awareness", "domain5/b5_1_privacy_and_pdpa.md", "https://www.ncsa.or.th/"),
    ("b5.2", "domain5", 2, "Building Safe Daily Cyber Habits & Reporting Channels", "domain5/b5_2_safe_habits_and_reporting.md", "https://www.cisa.gov/resources-tools/resources/cyber-essentials"),
]

INTERMEDIATE_SUBTOPIC_SPECS = [
    ("i1.1", "domain1", 1, "Security Principles, Access Control Models & Zero Trust", "domain1/i1_1_security_principles_and_access_control.md", "https://csrc.nist.gov/pubs/sp/800/207/final"),
    ("i1.2", "domain1", 2, "Applied Cryptography: Hashing, AES/RSA & TLS/PKI", "domain1/i1_2_applied_cryptography_and_tls.md", "https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html"),
    ("i2.1", "domain2", 1, "Web & Application Attacks (OWASP Top 10: SQLi, XSS, CSRF, IDOR)", "domain2/i2_1_owasp_web_vulnerabilities.md", "https://owasp.org/Top10/"),
    ("i2.2", "domain2", 2, "Threat Vectors, Credential Attacks & ATT&CK Tactics", "domain2/i2_2_threat_vectors_and_attack_tactics.md", "https://attack.mitre.org/matrices/enterprise/"),
    ("i3.1", "domain3", 1, "Network Segmentation, Firewalls, DMZ & Cloud Shared Responsibility", "domain3/i3_1_network_and_cloud_architecture.md", "https://www.isc2.org/certifications/cc"),
    ("i3.2", "domain3", 2, "Data Protection, Cryptographic Storage & Resilience (RPO/RTO)", "domain3/i3_2_data_protection_and_resilience.md", "https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html"),
    ("i4.1", "domain4", 1, "SIEM Log Triage, Basic KQL Filtering & Alert Validation", "domain4/i4_1_siem_triage_and_kql.md", "https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html"),
    ("i4.2", "domain4", 2, "Incident Response Lifecycle (NIST SP 800-61) & Containment Basics", "domain4/i4_2_incident_response_lifecycle.md", "https://csrc.nist.gov/pubs/sp/800/61/r3/final"),
    ("i5.1", "domain5", 1, "Risk Assessment (NIST SP 800-30), Vulnerability Prioritization & CVSS", "domain5/i5_1_risk_and_vulnerability_management.md", "https://csrc.nist.gov/pubs/sp/800/30/r1/final"),
    ("i5.2", "domain5", 2, "Security Governance, Policies, Compliance & Third-Party Risk", "domain5/i5_2_governance_compliance_and_vendor_risk.md", "https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center"),
]


DOMAIN_SPECS = [
    ("domain1", "Domain 1: General Security Concepts", "domain1_security_concepts.md", "https://csrc.nist.gov/pubs/sp/800/53/r5/final"),
    ("domain2", "Domain 2: Threats, Vulnerabilities, and Mitigations", "domain2_threats_vulnerabilities.md", "https://owasp.org/Top10/"),
    ("domain3", "Domain 3: Security Architecture", "domain3_security_architecture.md", "https://csrc.nist.gov/pubs/sp/800/207/final"),
    ("domain4", "Domain 4: Security Operations", "domain4_security_operations.md", "https://csrc.nist.gov/pubs/sp/800/61/r3/final"),
    ("domain5", "Domain 5: Security Program Management and Oversight", "domain5_security_management.md", "https://www.cmu.edu/iso/governance/procedures/incident-response.html"),
]

SUBTOPIC_SPECS = [
    ("1.1", "domain1", 1, "Compare and contrast various types of security controls", "domain1/1_1_security_controls.md", "https://csrc.nist.gov/pubs/sp/800/53/r5/final"),
    ("1.2", "domain1", 2, "Summarize fundamental security concepts", "domain1/1_2_fundamental_security_concepts.md", "https://csrc.nist.gov/pubs/sp/800/207/final"),
    ("1.3", "domain1", 3, "Explain change management best practices", "domain1/1_3_change_management.md", "https://en.wikipedia.org/wiki/Change_control"),
    ("1.4", "domain1", 4, "Explain the importance of using appropriate cryptographic solutions", "domain1/1_4_cryptographic_solutions.md", "https://en.wikipedia.org/wiki/Public_key_infrastructure"),
    ("2.1", "domain2", 1, "Compare and contrast threat actors and intelligence sources", "domain2/2_1_threat_actors_and_motivations.md", "https://attack.mitre.org/matrices/enterprise/"),
    ("2.2", "domain2", 2, "Analyze common threat vectors and attack surfaces", "domain2/2_2_threat_vectors_and_attack_surfaces.md", "https://www.cisa.gov/topics/cyber-threats-and-responses/phishing"),
    ("2.3", "domain2", 3, "Explain various types of vulnerabilities", "domain2/2_3_types_of_vulnerabilities.md", "https://owasp.org/Top10/"),
    ("2.4", "domain2", 4, "Analyze indicators of malicious activity", "domain2/2_4_indicators_of_malicious_activity.md", "https://en.wikipedia.org/wiki/Indicator_of_compromise"),
    ("2.5", "domain2", 5, "Explain mitigation techniques used to secure the enterprise", "domain2/2_5_mitigation_techniques.md", "https://csrc.nist.gov/pubs/sp/800/40/r4/final"),
    ("3.1", "domain3", 1, "Compare and contrast security architecture models", "domain3/3_1_security_architecture_models.md", "https://csrc.nist.gov/pubs/sp/800/207/final"),
    ("3.2", "domain3", 2, "Apply security principles to secure enterprise infrastructure", "domain3/3_2_enterprise_infrastructure_security.md", "https://en.wikipedia.org/wiki/Defense_in_depth_%28computing%29"),
    ("3.3", "domain3", 3, "Compare and contrast concepts and strategies to protect data", "domain3/3_3_data_protection_strategies.md", "https://en.wikipedia.org/wiki/Data_loss_prevention_software"),
    ("3.4", "domain3", 4, "Explain the importance of resilience and recovery in security architecture", "domain3/3_4_resilience_and_recovery.md", "https://www.cisa.gov/stopransomware"),
    ("4.1", "domain4", 1, "Apply common security techniques to computing resources", "domain4/4_1_computing_resource_security.md", "https://en.wikipedia.org/wiki/Endpoint_detection_and_response"),
    ("4.2", "domain4", 2, "Explain security implications of hardware, software, and data asset management", "domain4/4_2_asset_management.md", "https://csrc.nist.gov/pubs/sp/800/88/r1/final"),
    ("4.3", "domain4", 3, "Explain various activities associated with vulnerability management", "domain4/4_3_vulnerability_management.md", "https://en.wikipedia.org/wiki/Vulnerability_management"),
    ("4.4", "domain4", 4, "Explain security alerting and monitoring concepts and tools", "domain4/4_4_security_alerting_and_monitoring.md", "https://en.wikipedia.org/wiki/Security_information_and_event_management"),
    ("4.5", "domain4", 5, "Modify enterprise capabilities to enhance security", "domain4/4_5_modifying_enterprise_capabilities.md", "https://csrc.nist.gov/pubs/sp/800/53/r5/final"),
    ("4.6", "domain4", 6, "Implement and maintain identity and access management", "domain4/4_6_identity_and_access_management.md", "https://csrc.nist.gov/pubs/sp/800/63/3/final"),
    ("4.7", "domain4", 7, "Explain the importance of automation and orchestration", "domain4/4_7_automation_and_orchestration.md", "https://en.wikipedia.org/wiki/Security_orchestration"),
    ("4.8", "domain4", 8, "Explain appropriate incident response activities", "domain4/4_8_incident_response_activities.md", "https://csrc.nist.gov/pubs/sp/800/61/r3/final"),
    ("4.9", "domain4", 9, "Use data sources to support an investigation and digital forensics", "domain4/4_9_data_sources_and_digital_forensics.md", "https://csrc.nist.gov/pubs/sp/800/86/final"),
    ("5.1", "domain5", 1, "Summarize elements of effective security governance", "domain5/5_1_security_governance.md", "https://en.wikipedia.org/wiki/Information_security_governance"),
    ("5.2", "domain5", 2, "Explain elements of the risk management process", "domain5/5_2_risk_management_process.md", "https://csrc.nist.gov/pubs/sp/800/30/r1/final"),
    ("5.3", "domain5", 3, "Explain third-party risk assessment and management processes", "domain5/5_3_third_party_risk_management.md", "https://csrc.nist.gov/pubs/sp/800/161/r1/final"),
    ("5.4", "domain5", 4, "Summarize elements of effective security compliance", "domain5/5_4_security_compliance.md", "https://en.wikipedia.org/wiki/Regulatory_compliance"),
    ("5.5", "domain5", 5, "Explain types and purposes of audits and assessments", "domain5/5_5_audits_and_assessments.md", "https://csrc.nist.gov/pubs/sp/800/115/final"),
    ("5.6", "domain5", 6, "Implement security awareness practices", "domain5/5_6_security_awareness_practices.md", "https://csrc.nist.gov/pubs/sp/800/50/r1/final"),
]

REQUIRED_SUBTOPIC_SECTION_PATTERNS = [
    ("Section 1 (Core Security+ Theory)", r"^##\s+1\.\s+Core Security\+ Theory"),
    ("Section 2 (SOC & Blue-Team Practice)", r"^##\s+2\.\s+SOC & Blue-Team"),
    ("Section 3 (References)", r"^##\s+3\.\s+References"),
]

REQUIRED_SECTION_PATTERNS = [
    ("Section 1 (Core Security+ Theory)", r"^##\s+1\.\s+Core Security\+ Theory"),
    ("Section 2 (SOC Telemetry & MITRE)", r"^##\s+2\.\s+SOC Telemetry"),
    ("Section 3 (Alert Triage & Playbook)", r"^##\s+3\.\s+Alert Triage"),
    ("Section 4 (Key Takeaways & References)", r"^##\s+4\.\s+Key Takeaways"),
]


def resolve_theory_dir(theory_dir=None):
    if theory_dir:
        return theory_dir
    script_dir = os.path.dirname(os.path.abspath(__file__))
    candidates = [
        os.path.join(os.getcwd(), "theory"),
        os.path.join(script_dir, "..", "theory"),
        "/app/theory",
    ]
    for candidate in candidates:
        if os.path.isdir(candidate):
            return candidate
    raise FileNotFoundError(
        "Could not locate theory directory (checked ./theory, ../theory, and /app/theory)."
    )


BEGINNER_DOMAIN_SOURCE_URLS = {
    "domain1": "https://www.cisa.gov/secure-our-world",
    "domain2": "https://www.cisa.gov/secure-our-world/recognize-and-report-phishing",
    "domain3": "https://www.nist.gov/itl/smallbusinesscyber/cybersecurity-basics",
    "domain4": "https://www.cisa.gov/stopransomware",
    "domain5": "https://www.ncsa.or.th/",
}

INTERMEDIATE_DOMAIN_SOURCE_URLS = {
    "domain1": "https://csrc.nist.gov/pubs/sp/800/207/final",
    "domain2": "https://owasp.org/Top10/",
    "domain3": "https://www.isc2.org/certifications/cc/cc-certification-exam-outline",
    "domain4": "https://csrc.nist.gov/pubs/sp/800/61/r3/final",
    "domain5": "https://csrc.nist.gov/pubs/sp/800/30/r1/final",
}

LEVEL_SECTION_PATTERNS = {
    "advanced": REQUIRED_SECTION_PATTERNS,
    "beginner": [
        ("Section 1 (Core Concepts)", r"^##\s+1\.\s+Core Concepts"),
        ("Section 2 (Spotting Red Flags)", r"^##\s+2\.\s+Spotting Red Flags"),
        ("Section 3 (Real Threat vs. False Alarm)", r"^##\s+3\.\s+Real Threat vs\. False Alarm"),
        ("Section 4 (Key Takeaways & References)", r"^##\s+4\.\s+Key Takeaways & References"),
    ],
    "intermediate": [
        ("Section 1 (Core Theory & Standards)", r"^##\s+1\.\s+Core Theory & Standards"),
        ("Section 2 (Log Telemetry & KQL Indicators)", r"^##\s+2\.\s+Log Telemetry & KQL Indicators"),
        ("Section 3 (Alert Triage (TP vs. FP))", r"^##\s+3\.\s+Alert Triage \(TP vs\. FP\)"),
        ("Section 4 (Playbook Principles & References)", r"^##\s+4\.\s+Playbook Principles & References"),
    ],
}


def load_allowed_hostnames_by_track():
    script_dir = os.path.dirname(os.path.abspath(__file__))
    ref_path = os.path.join(script_dir, "reference_sources.json")
    if not os.path.isfile(ref_path):
        raise FileNotFoundError(f"Required reference allowlist not found: {ref_path}")
    with open(ref_path, "r", encoding="utf-8") as f:
        data = json.load(f)
    by_track = {}
    for src in data.get("sources", {}).values():
        track = src.get("track")
        if not track:
            continue
        hosts = by_track.setdefault(track, set())
        for host in src.get("allowed_hostnames", []):
            hosts.add(host.lower())
    return by_track


def validate_level_citations(label_id, content, difficulty_level):
    if difficulty_level not in ("beginner", "intermediate"):
        return []
    try:
        allowed_by_track = load_allowed_hostnames_by_track()
    except FileNotFoundError as exc:
        return [f"{label_id} ({difficulty_level}): {exc}"]
    allowed_hosts = allowed_by_track.get(difficulty_level, set())
    if not allowed_hosts:
        return [f"{label_id} ({difficulty_level}): no registered allowed_hostnames found in reference_sources.json"]
    errors = []
    for url in sorted(extract_https_links(content)):
        host = (urlparse(url).hostname or "").lower()
        if host not in allowed_hosts:
            errors.append(
                f"{label_id} ({difficulty_level}): URL hostname '{host}' is not in registered {difficulty_level} allowlist ({url})"
            )
    return errors


def validate_theory_content(domain_id, title, content, difficulty_level="advanced"):
    errors = []
    if not content or not content.strip():
        errors.append(f"{domain_id}: theory markdown content is empty")
        return errors

    first_line = content.lstrip().splitlines()[0].strip()
    if not first_line.startswith("# "):
        errors.append(f"{domain_id}: expected top-level '# ' heading, got '{first_line[:40]}'")

    patterns = LEVEL_SECTION_PATTERNS.get(difficulty_level, REQUIRED_SECTION_PATTERNS)
    for label, pattern in patterns:
        if not re.search(pattern, content, flags=re.MULTILINE):
            errors.append(f"{domain_id} ({title}): missing required {label}")

    if difficulty_level in ("advanced", "intermediate"):
        if "kql" not in content.lower():
            errors.append(f"{domain_id} ({title}): missing KQL investigation patterns")
        if "false positive" not in content.lower() or "true positive" not in content.lower():
            errors.append(f"{domain_id} ({title}): missing True Positive / False Positive triage guidance")

    if "](https://" not in content:
        errors.append(f"{domain_id} ({title}): missing clickable https:// reference links")

    errors.extend(validate_level_citations(domain_id, content, difficulty_level))
    return errors


def validate_domain_essential_length(domain_id, content, locale="en", difficulty_level="advanced"):
    errors = []
    max_th = BEGINNER_MAX_ESSENTIAL_TH_CHARS if difficulty_level == "beginner" else MAX_ESSENTIAL_TH_CHARS
    max_en = BEGINNER_MAX_ESSENTIAL_EN_WORDS if difficulty_level == "beginner" else MAX_ESSENTIAL_EN_WORDS
    if locale == "th":
        char_count = len(content or "")
        if char_count > max_th:
            errors.append(
                f"{domain_id} ({difficulty_level}): TH Domain Essential exceeds 3-minute budget ({char_count} > {max_th} chars)"
            )
    else:
        word_count = len((content or "").split())
        if word_count > max_en:
            errors.append(
                f"{domain_id} ({difficulty_level}): EN Domain Essential exceeds 3-minute budget ({word_count} > {max_en} words)"
            )
    return errors


def load_and_validate_modules(theory_dir=None):
    resolved_dir = resolve_theory_dir(theory_dir)
    modules = []
    all_errors = []

    for domain_id, title, filename, source_url in DOMAIN_SPECS:
        file_path = os.path.join(resolved_dir, filename)
        if not os.path.isfile(file_path):
            all_errors.append(f"{domain_id}: missing file {file_path}")
            continue

        with open(file_path, "r", encoding="utf-8") as f:
            content = f.read().replace("\r\n", "\n")

        errs = validate_theory_content(domain_id, title, content)
        errs.extend(validate_domain_essential_length(domain_id, content, locale="en"))
        all_errors.extend(errs)
        modules.append(
            {
                "domain_id": domain_id,
                "title": title,
                "content": content,
                "source_url": source_url,
            }
        )

    if all_errors:
        raise ValueError("Theory validation failed:\n- " + "\n- ".join(all_errors))

    return modules


def validate_subtopic_content(sub_topic_id, title, content, difficulty_level="advanced"):
    errors = []
    if not content or not content.strip():
        errors.append(f"{sub_topic_id}: sub-topic markdown content is empty")
        return errors

    first_line = content.lstrip().splitlines()[0].strip()
    if not first_line.startswith(f"# {sub_topic_id}"):
        errors.append(f"{sub_topic_id}: expected heading starting with '# {sub_topic_id}', got '{first_line[:50]}'")

    if difficulty_level == "advanced":
        for label, pattern in REQUIRED_SUBTOPIC_SECTION_PATTERNS:
            if not re.search(pattern, content, flags=re.MULTILINE):
                errors.append(f"{sub_topic_id} ({title}): missing required {label}")
    else:
        for idx in range(1, 4):
            if not re.search(rf"^##\s+{idx}\.\s+", content, flags=re.MULTILINE):
                errors.append(f"{sub_topic_id} ({title}): missing required Section {idx}")

    if "](https://" not in content:
        errors.append(f"{sub_topic_id} ({title}): missing clickable https:// reference links")

    errors.extend(validate_level_citations(sub_topic_id, content, difficulty_level))
    return errors


def load_and_validate_subtopics(theory_dir=None):
    resolved_dir = resolve_theory_dir(theory_dir)
    subtopics = []
    all_errors = []

    for sub_topic_id, domain_id, order_index, title, rel_path, source_url in SUBTOPIC_SPECS:
        file_path = os.path.join(resolved_dir, rel_path)
        if not os.path.isfile(file_path):
            all_errors.append(f"{sub_topic_id}: missing file {file_path}")
            continue

        with open(file_path, "r", encoding="utf-8") as f:
            content = f.read().replace("\r\n", "\n")

        errs = validate_subtopic_content(sub_topic_id, title, content)
        all_errors.extend(errs)
        subtopics.append(
            {
                "sub_topic_id": sub_topic_id,
                "domain_id": domain_id,
                "order_index": order_index,
                "title": title,
                "content": content,
                "source_url": source_url,
            }
        )

    if all_errors:
        raise ValueError("Sub-topic validation failed:\n- " + "\n- ".join(all_errors))

    return subtopics


def extract_markdown_heading_title(content, fallback):
    for line in content.lstrip().splitlines():
        stripped = line.strip()
        if stripped.startswith("# "):
            heading = stripped[2:].strip()
            if heading:
                return heading[:255]
            break
    return fallback[:255]


def extract_https_links(content):
    return set(MARKDOWN_HTTPS_LINK_RE.findall(content))


def _validate_thai_shared(label_id, en_content, th_content, expected_sections):
    errors = []
    if not th_content or not th_content.strip():
        return [f"{label_id}: Thai markdown content is empty"]

    if not THAI_CHAR_RE.search(th_content):
        errors.append(f"{label_id}: Thai translation must contain Thai Unicode characters")

    for idx in range(1, expected_sections + 1):
        if not re.search(rf"^##\s+{idx}\.\s+", th_content, flags=re.MULTILINE):
            errors.append(f"{label_id}: missing required Thai Section {idx}")

    for block in CODE_BLOCK_RE.findall(th_content):
        if THAI_CHAR_RE.search(block):
            errors.append(f"{label_id}: code block must remain strictly English (found Thai characters)")
            break

    en_links = extract_https_links(en_content)
    th_links = extract_https_links(th_content)
    missing_links = sorted(en_links - th_links)
    extra_links = sorted(th_links - en_links)
    if missing_links:
        errors.append(f"{label_id}: missing https:// citations from EN source: {', '.join(missing_links)}")
    if extra_links:
        errors.append(f"{label_id}: unregistered extra https:// citations not in EN source: {', '.join(extra_links)}")

    return errors


def validate_thai_theory_content(domain_id, title, en_content, th_content, difficulty_level="advanced"):
    errors = []
    if th_content and th_content.strip():
        first_line = th_content.lstrip().splitlines()[0].strip()
        if not first_line.startswith("# "):
            errors.append(f"{domain_id}: expected top-level '# ' heading, got '{first_line[:40]}'")
    errors.extend(_validate_thai_shared(domain_id, en_content, th_content, expected_sections=4))
    if difficulty_level in ("advanced", "intermediate"):
        lower = (th_content or "").lower()
        if "kql" not in lower:
            errors.append(f"{domain_id} ({title}): missing KQL investigation patterns")
        if "false positive" not in lower or "true positive" not in lower:
            errors.append(f"{domain_id} ({title}): missing True Positive / False Positive triage guidance")
    return errors


def validate_thai_subtopic_content(sub_topic_id, title, en_content, th_content):
    errors = []
    if th_content and th_content.strip():
        first_line = th_content.lstrip().splitlines()[0].strip()
        if not first_line.startswith(f"# {sub_topic_id}"):
            errors.append(
                f"{sub_topic_id}: expected heading starting with '# {sub_topic_id}', got '{first_line[:50]}'"
            )
    errors.extend(_validate_thai_shared(sub_topic_id, en_content, th_content, expected_sections=3))
    return errors


def load_and_validate_thai_translations(theory_dir=None, locale="th", require_all=True, require_pilot=True):
    resolved_dir = resolve_theory_dir(theory_dir)
    en_modules = {m["domain_id"]: m for m in load_and_validate_modules(resolved_dir)}
    en_subtopics = {s["sub_topic_id"]: s for s in load_and_validate_subtopics(resolved_dir)}

    locale_dir = os.path.join(resolved_dir, locale)
    thai_modules = []
    thai_subtopics = []
    all_errors = []

    for domain_id, title, filename, _ in DOMAIN_SPECS:
        file_path = os.path.join(locale_dir, filename)
        if not os.path.isfile(file_path):
            if require_all or (require_pilot and domain_id in PILOT_DOMAIN_IDS):
                all_errors.append(f"{domain_id}: missing {locale} translation file {file_path}")
            continue
        with open(file_path, "r", encoding="utf-8") as f:
            th_content = f.read().replace("\r\n", "\n")
        en_content = en_modules[domain_id]["content"]
        all_errors.extend(validate_thai_theory_content(domain_id, title, en_content, th_content))
        all_errors.extend(validate_domain_essential_length(domain_id, th_content, locale="th"))
        thai_modules.append(
            {
                "entity_type": "domain_overview",
                "entity_id": domain_id,
                "locale": locale,
                "title": extract_markdown_heading_title(th_content, title),
                "content": th_content,
            }
        )

    for sub_topic_id, _, _, title, rel_path, _ in SUBTOPIC_SPECS:
        file_path = os.path.join(locale_dir, rel_path)
        if not os.path.isfile(file_path):
            if require_all or (require_pilot and sub_topic_id in PILOT_SUBTOPIC_IDS):
                all_errors.append(f"{sub_topic_id}: missing {locale} translation file {file_path}")
            continue
        with open(file_path, "r", encoding="utf-8") as f:
            th_content = f.read().replace("\r\n", "\n")
        en_content = en_subtopics[sub_topic_id]["content"]
        all_errors.extend(validate_thai_subtopic_content(sub_topic_id, title, en_content, th_content))
        thai_subtopics.append(
            {
                "entity_type": "subtopic",
                "entity_id": sub_topic_id,
                "locale": locale,
                "title": extract_markdown_heading_title(th_content, title),
                "content": th_content,
            }
        )

    if all_errors:
        raise ValueError(f"{locale.upper()} theory translation validation failed:\n- " + "\n- ".join(all_errors))

    return thai_modules, thai_subtopics


def load_and_validate_level_curriculum(theory_dir, difficulty_level, require_all=True, require_pilot=True):
    if difficulty_level not in ("beginner", "intermediate"):
        raise ValueError(f"Unsupported level for level curriculum loader: {difficulty_level}")

    resolved_dir = resolve_theory_dir(theory_dir)
    level_dir = os.path.join(resolved_dir, difficulty_level)
    th_dir = os.path.join(level_dir, "th")
    title_map = BEGINNER_DOMAIN_TITLES if difficulty_level == "beginner" else INTERMEDIATE_DOMAIN_TITLES
    sub_specs = BEGINNER_SUBTOPIC_SPECS if difficulty_level == "beginner" else INTERMEDIATE_SUBTOPIC_SPECS
    pilot_subs = LEVEL_PILOT_SUBTOPIC_IDS[difficulty_level]

    modules = []
    subtopics = []
    translations = []
    all_errors = []

    source_map = BEGINNER_DOMAIN_SOURCE_URLS if difficulty_level == "beginner" else INTERMEDIATE_DOMAIN_SOURCE_URLS

    for domain_id, _, filename, fallback_url in DOMAIN_SPECS:
        title = title_map[domain_id]
        source_url = source_map.get(domain_id, fallback_url)
        en_path = os.path.join(level_dir, filename)
        if not os.path.isfile(en_path):
            if require_all or (require_pilot and domain_id in PILOT_DOMAIN_IDS):
                all_errors.append(f"{difficulty_level}/{domain_id}: missing EN file {en_path}")
            continue
        with open(en_path, "r", encoding="utf-8") as f:
            en_content = f.read().replace("\r\n", "\n")
        all_errors.extend(validate_theory_content(domain_id, title, en_content, difficulty_level=difficulty_level))
        all_errors.extend(
            validate_domain_essential_length(domain_id, en_content, locale="en", difficulty_level=difficulty_level)
        )
        modules.append(
            {
                "domain_id": domain_id,
                "difficulty_level": difficulty_level,
                "title": extract_markdown_heading_title(en_content, title),
                "content": en_content,
                "source_url": source_url,
            }
        )

        th_path = os.path.join(th_dir, filename)
        if not os.path.isfile(th_path):
            if require_all or (require_pilot and domain_id in PILOT_DOMAIN_IDS):
                all_errors.append(f"{difficulty_level}/{domain_id}: missing TH file {th_path}")
            continue
        with open(th_path, "r", encoding="utf-8") as f:
            th_content = f.read().replace("\r\n", "\n")
        all_errors.extend(
            validate_thai_theory_content(domain_id, title, en_content, th_content, difficulty_level=difficulty_level)
        )
        all_errors.extend(
            validate_domain_essential_length(domain_id, th_content, locale="th", difficulty_level=difficulty_level)
        )
        translations.append(
            {
                "entity_type": "domain_overview",
                "entity_id": f"{difficulty_level}:{domain_id}",
                "locale": "th",
                "title": extract_markdown_heading_title(th_content, title),
                "content": th_content,
            }
        )

    for sub_topic_id, domain_id, order_index, title, rel_path, source_url in sub_specs:
        en_path = os.path.join(level_dir, rel_path)
        if not os.path.isfile(en_path):
            if require_all or (require_pilot and sub_topic_id in pilot_subs):
                all_errors.append(f"{difficulty_level}/{sub_topic_id}: missing EN sub-topic file {en_path}")
            continue
        with open(en_path, "r", encoding="utf-8") as f:
            en_content = f.read().replace("\r\n", "\n")
        all_errors.extend(validate_subtopic_content(sub_topic_id, title, en_content, difficulty_level=difficulty_level))
        subtopics.append(
            {
                "sub_topic_id": sub_topic_id,
                "domain_id": domain_id,
                "difficulty_level": difficulty_level,
                "order_index": order_index,
                "title": extract_markdown_heading_title(en_content, title),
                "content": en_content,
                "source_url": source_url,
            }
        )

        th_path = os.path.join(th_dir, rel_path)
        if not os.path.isfile(th_path):
            if require_all or (require_pilot and sub_topic_id in pilot_subs):
                all_errors.append(f"{difficulty_level}/{sub_topic_id}: missing TH sub-topic file {th_path}")
            continue
        with open(th_path, "r", encoding="utf-8") as f:
            th_content = f.read().replace("\r\n", "\n")
        all_errors.extend(validate_thai_subtopic_content(sub_topic_id, title, en_content, th_content))
        translations.append(
            {
                "entity_type": "subtopic",
                "entity_id": sub_topic_id,
                "locale": "th",
                "title": extract_markdown_heading_title(th_content, title),
                "content": th_content,
            }
        )

    if all_errors:
        raise ValueError(f"{difficulty_level.upper()} theory validation failed:\n- " + "\n- ".join(all_errors))

    return modules, subtopics, translations


def load_theory_to_db(db_connection_string, theory_dir=None, require_all_th=True, require_all_levels=False):
    import psycopg2

    modules = load_and_validate_modules(theory_dir)
    for m in modules:
        m["difficulty_level"] = "advanced"
    subtopics = load_and_validate_subtopics(theory_dir)
    for s in subtopics:
        s["difficulty_level"] = "advanced"
    thai_modules, thai_subtopics = load_and_validate_thai_translations(
        theory_dir, locale="th", require_all=require_all_th, require_pilot=True
    )
    all_translations = thai_modules + thai_subtopics

    resolved_dir = resolve_theory_dir(theory_dir)
    for lvl in ("beginner", "intermediate"):
        lvl_dir = os.path.join(resolved_dir, lvl)
        if os.path.isdir(lvl_dir) or require_all_levels:
            lvl_mods, lvl_subs, lvl_trs = load_and_validate_level_curriculum(
                resolved_dir, lvl, require_all=require_all_levels, require_pilot=True
            )
            modules.extend(lvl_mods)
            subtopics.extend(lvl_subs)
            all_translations.extend(lvl_trs)
    conn = psycopg2.connect(db_connection_string)
    cursor = conn.cursor()

    try:
        cursor.execute(
            """
            CREATE TABLE IF NOT EXISTS theory_subtopics (
                sub_topic_id VARCHAR(16) PRIMARY KEY,
                domain_id VARCHAR REFERENCES security_domains(domain_id) ON DELETE CASCADE NOT NULL,
                difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
                order_index INT NOT NULL,
                title VARCHAR(255) NOT NULL,
                content TEXT NOT NULL,
                source_url TEXT,
                updated_at TIMESTAMP DEFAULT now()
            );
            CREATE TABLE IF NOT EXISTS theory_translations (
                entity_type VARCHAR(16) NOT NULL CHECK (entity_type IN ('domain_overview', 'subtopic')),
                entity_id VARCHAR(32) NOT NULL,
                locale VARCHAR(10) NOT NULL,
                title VARCHAR(255) NOT NULL,
                content TEXT NOT NULL,
                updated_at TIMESTAMP DEFAULT now(),
                PRIMARY KEY (entity_type, entity_id, locale)
            );
            """
        )
        domains = [
            ("domain1", "Security Concepts", "Core security concepts, principles, and control types", 1.0, "Security+ Domain 1"),
            ("domain2", "Threats, Vulnerabilities, and Mitigations", "Analyzing threat actors, vectors, vulnerabilities, and applying mitigations", 1.0, "Security+ Domain 2"),
            ("domain3", "Security Architecture", "Designing secure network, cloud, and host infrastructures", 1.0, "Security+ Domain 3"),
            ("domain4", "Security Operations", "Security monitoring, incident response, and operational security controls", 1.0, "Security+ Domain 4"),
            ("domain5", "Security Management", "Governance, risk management, compliance, and security policies", 1.0, "Security+ Domain 5"),
        ]
        for domain_id, name, desc, weight, ref in domains:
            cursor.execute(
                """
                INSERT INTO security_domains (domain_id, name, description, weight_score, compTIA_reference)
                VALUES (%s, %s, %s, %s, %s)
                ON CONFLICT (domain_id) DO NOTHING
                """,
                (domain_id, name, desc, weight, ref),
            )

        inserted_count = 0
        updated_count = 0

        for mod in modules:
            diff_level = mod.get("difficulty_level", "advanced")
            cursor.execute(
                """
                SELECT doc_id FROM rag_documents
                WHERE domain_id = %s AND difficulty_level = %s AND title LIKE 'Domain %%'
                """,
                (mod["domain_id"], diff_level),
            )
            existing = cursor.fetchone()
            if existing:
                cursor.execute(
                    """
                    UPDATE rag_documents
                    SET title = %s,
                        content = %s,
                        source_url = %s,
                        updated_at = NOW()
                    WHERE doc_id = %s
                    """,
                    (mod["title"], mod["content"], mod["source_url"], existing[0]),
                )
                updated_count += 1
            else:
                cursor.execute(
                    """
                    INSERT INTO rag_documents (title, content, domain_id, difficulty_level, source_url)
                    VALUES (%s, %s, %s, %s, %s)
                    """,
                    (mod["title"], mod["content"], mod["domain_id"], diff_level, mod["source_url"]),
                )
                inserted_count += 1

        for sub in subtopics:
            diff_level = sub.get("difficulty_level", "advanced")
            cursor.execute(
                """
                INSERT INTO theory_subtopics (sub_topic_id, domain_id, difficulty_level, order_index, title, content, source_url, updated_at)
                VALUES (%s, %s, %s, %s, %s, %s, %s, NOW())
                ON CONFLICT (sub_topic_id) DO UPDATE SET
                    domain_id = EXCLUDED.domain_id,
                    difficulty_level = EXCLUDED.difficulty_level,
                    order_index = EXCLUDED.order_index,
                    title = EXCLUDED.title,
                    content = EXCLUDED.content,
                    source_url = EXCLUDED.source_url,
                    updated_at = NOW()
                """,
                (
                    sub["sub_topic_id"],
                    sub["domain_id"],
                    diff_level,
                    sub["order_index"],
                    sub["title"],
                    sub["content"],
                    sub["source_url"],
                ),
            )

        for tr in all_translations:
            cursor.execute(
                """
                INSERT INTO theory_translations (entity_type, entity_id, locale, title, content, updated_at)
                VALUES (%s, %s, %s, %s, %s, NOW())
                ON CONFLICT (entity_type, entity_id, locale) DO UPDATE SET
                    title = EXCLUDED.title,
                    content = EXCLUDED.content,
                    updated_at = NOW()
                """,
                (
                    tr["entity_type"],
                    tr["entity_id"],
                    tr["locale"],
                    tr["title"],
                    tr["content"],
                ),
            )

        conn.commit()
        print(
            f"Safe theory seed completed: {inserted_count} inserted, {updated_count} updated across {len(modules)} domains, {len(subtopics)} sub-topics, and {len(all_translations)} Thai translations."
        )
    except Exception:
        conn.rollback()
        raise
    finally:
        cursor.close()
        conn.close()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Validate and seed English and Thai Security+ theory modules.")
    parser.add_argument("--validate-only", action="store_true", help="Validate theory files without connecting to DB.")
    parser.add_argument("--require-all-th", action="store_true", help="Require all 33 Thai translation files.")
    parser.add_argument("--require-all-levels", action="store_true", help="Require all 5 domains for beginner & intermediate tracks.")
    parser.add_argument("--theory-dir", default=None, help="Path to theory root directory.")
    args = parser.parse_args()

    if args.validate_only:
        try:
            mods = load_and_validate_modules(args.theory_dir)
            subs = load_and_validate_subtopics(args.theory_dir)
            th_mods, th_subs = load_and_validate_thai_translations(
                args.theory_dir, locale="th", require_all=True if args.require_all_th or args.theory_dir is None else args.require_all_th, require_pilot=True
            )
            resolved_dir = resolve_theory_dir(args.theory_dir)
            extra_summary = []
            for lvl in ("beginner", "intermediate"):
                lvl_dir = os.path.join(resolved_dir, lvl)
                if os.path.isdir(lvl_dir) or args.require_all_levels:
                    l_mods, l_subs, l_trs = load_and_validate_level_curriculum(
                        resolved_dir, lvl, require_all=args.require_all_levels, require_pilot=True
                    )
                    extra_summary.append(f"{lvl}: {len(l_mods)} domains/{len(l_subs)} sub-topics/{len(l_trs)} TH")
            extra_txt = (" | " + " | ".join(extra_summary)) if extra_summary else ""
            print(
                f"Theory validation passed: advanced: {len(mods)} EN domains, {len(subs)} EN sub-topics, {len(th_mods)} TH domains, {len(th_subs)} TH sub-topics{extra_txt}."
            )
            sys.exit(0)
        except Exception as e:
            print(f"Theory validation failed: {e}", file=sys.stderr)
            sys.exit(1)

    db_conn_str = os.environ.get("DATABASE_URL")
    if not db_conn_str:
        print(
            "DATABASE_URL environment variable is required (no fallback credentials).",
            file=sys.stderr,
        )
        sys.exit(1)

    try:
        load_theory_to_db(
            db_conn_str,
            theory_dir=args.theory_dir,
            require_all_th=args.require_all_th,
            require_all_levels=args.require_all_levels,
        )
    except Exception as e:
        print(f"Loading theory modules failed: {e}", file=sys.stderr)
        sys.exit(1)
