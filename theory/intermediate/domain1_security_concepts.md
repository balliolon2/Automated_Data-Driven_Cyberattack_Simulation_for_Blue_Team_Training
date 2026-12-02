# Domain 1: Security Principles & Controls (3-Minute Essential)

> **Intermediate Track** | **Exam Weight:** 12% (`4 / 30` Questions) | **Reading Time:** ~3 min

At the undergraduate CS/CPE level, security engineering begins with enforcing **Confidentiality, Integrity, and Availability (CIA)** alongside **Non-Repudiation** through verifiable access controls, Zero Trust boundaries, and modern cryptography.

---

## 1. Core Theory & Standards

- **Access Control & Least Privilege** ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline); [OWASP Authorization Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html)):
  - **RBAC (Role-Based)** assigns permissions to job roles; **ABAC (Attribute-Based)** evaluates context (user department, device posture, IP).
  - **Separation of Duties (SoD)** splits critical tasks (e.g., code author vs. production approver) to prevent insider fraud.
  - **Zero Trust Architecture** ([NIST SP 800-207](https://csrc.nist.gov/pubs/sp/800/207/final)): Never trust implicit network location; authenticate and authorize every request per session.
- **Control Categories** ([NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)):
  - *Preventive* (MFA, RBAC, TLS), *Detective* (SIEM audit logs, IDS), *Corrective* (patching, key rotation), and *Deterrent* (login banners).
- **Applied Cryptography & TLS** ([OWASP TLS Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)):
  - Use **AES-GCM** for fast symmetric confidentiality + integrity, **SHA-256** / **Argon2id** for hashing, and **TLS 1.3** with X.509 certificates for transport security.

---

## 2. Log Telemetry & KQL Indicators

Identity and control bypasses often appear as repeated failed logins, privilege escalation, or legacy TLS downgrades:

```kql
source == "identity" and (action == "login_failed" or event_id == "4672")
```

- **Watch for:** Sudden `4672` (admin privilege assignment) on a standard user account, or bursts of `login_failed` followed by a single `login_success` from a new ASN.

---

## 3. Alert Triage (TP vs. FP)

| True Positive (Real Incident) | False Positive (Benign Context) |
|---|---|
| Brute-force `login_failed` burst followed by `login_success` from an unfamiliar country | User mistyping a password twice from the campus VPN IP |
| Unexpected `event_id == "4672"` privilege grant outside change windows | Scheduled CI/CD service account rotation matching a **`CHG-XXXX`** ticket |

---

## 4. Playbook Principles & References

- **Containment:** Revoke active session tokens and temporarily lock the affected account.
- **Eradication:** Rotate compromised credentials/keys and remove unauthorized role bindings.
- **Recovery:** Re-enable verified accounts under phishing-resistant MFA and monitor auth logs.
- References: [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
