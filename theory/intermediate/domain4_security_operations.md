# Domain 4: SIEM Triage & Incident Response (3-Minute Essential)

> **Intermediate Track** | **Exam Weight:** 28% (`8 / 30` Questions) | **Reading Time:** ~3 min

Security Operations (SecOps) turns raw logs into actionable detections, validates alerts against context, and executes the **NIST SP 800-61 Incident Response lifecycle**.

---

## 1. Core Theory & Standards

- **SIEM Logging & Alert Triage** ([OWASP Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html); [MITRE ATT&CK®](https://attack.mitre.org/matrices/enterprise/)):
  - Centralize identity, firewall, EDR, and application logs with synchronized UTC timestamps, user IDs, source IPs, and HTTP/process outcomes.
  - Never log raw passwords, API keys, or session tokens.
- **Incident Response Lifecycle** ([NIST SP 800-61 Rev. 3](https://csrc.nist.gov/pubs/sp/800/61/r3/final)):
  - **Preparation → Detection & Analysis → Containment, Eradication & Recovery → Post-Incident Activity** (integrated with NIST CSF 2.0).
- **Identity & Vulnerability Operations** ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)):
  - Combine continuous vulnerability scanning with prioritized patching and least-privilege IAM reviews.

---

## 2. Log Telemetry & KQL Indicators

Junior SOC analysts correlate process execution, EDR alerts, and outbound network connections using KQL filters:

```kql
source == "edr" and (severity in ("high", "critical") or process_name in ("powershell.exe", "curl"))
```

- **Watch for:** Encoded PowerShell (`-enc`), unexpected `curl`/`wget` from web worker processes, or disabled logging services.

---

## 3. Alert Triage (TP vs. FP)

| True Positive (Real Incident) | False Positive (Benign Context) |
|---|---|
| `node` or `apache` spawning `/bin/sh` and curling an unknown external IP | Scheduled DevOps health-check script verified in **`CHG-XXXX`** |
| Multiple failed SSH logins followed by root shell session at 03:00 UTC | Authorized admin maintenance from a known jump host during change window |

---

## 4. Playbook Principles & References

- **Containment:** Isolate the compromised host from the network and block malicious C2 IPs/domains.
- **Eradication:** Terminate malicious processes, remove persistence (cron jobs/scheduled tasks), and patch the entry vector.
- **Recovery:** Re-image or restore from verified clean snapshots and monitor SIEM alerts for recurrence.
- Reference: [NIST NICE Framework](https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center)
