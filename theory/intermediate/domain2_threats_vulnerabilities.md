# Domain 2: Threats, Vulnerabilities & Web Attacks (3-Minute Essential)

> **Intermediate Track** | **Exam Weight:** 22% (`7 / 30` Questions) | **Reading Time:** ~3 min

Understanding how adversaries exploit software flaws and human trust lets engineers design resilient applications and triage security alerts accurately.

---

## 1. Core Theory & Standards

- **Threat Actors & ATT&CK Tactics** ([MITRE ATT&CK®](https://attack.mitre.org/matrices/enterprise/); [ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)):
  - Actors range from automated botnets and cybercriminals to insider threats and Advanced Persistent Threats (APTs).
  - Common Initial Access vectors include **Phishing** and **Exploit Public-Facing Application**, followed by credential access (brute force) and lateral movement.
- **OWASP Top 10 Web Vulnerabilities** ([OWASP Top 10:2021](https://owasp.org/Top10/)):
  - **Broken Access Control (A01) & IDOR:** Missing server-side authorization checks allow users to access `/api/orders/102` belonging to another account.
  - **Injection / SQLi (A03):** Untrusted input concatenated into SQL queries; prevented via parameterized queries ([OWASP SQLi Prevention](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html)).
  - **XSS & CSRF:** Untrusted scripts executing in the browser or forged state-changing requests; mitigated via context-aware output encoding, CSP, and CSRF tokens.

---

## 2. Log Telemetry & KQL Indicators

Web application attacks and brute-force attempts leave clear signatures in WAF/HTTP and authentication logs:

```kql
source == "waf" and (status_code == 500 or message contains "SQL" or message contains "<script>")
```

- **Watch for:** Repeated `UNION SELECT` / `' OR 1=1` payloads returning HTTP `200`/`500`, or high-rate `401` bursts against `/api/login`.

---

## 3. Alert Triage (TP vs. FP)

| True Positive (Real Incident) | False Positive (Benign Context) |
|---|---|
| Repeated SQLi payloads from an external IP followed by a `200` DB dump | Authorized security scanner testing staging during a **`CHG-XXXX`** window |
| Phishing email with credential-harvesting URL clicked by multiple staff | Internal security awareness simulation sent by the IT security team |

---

## 4. Playbook Principles & References

- **Containment:** Block offending source IPs at the WAF/edge and revoke compromised sessions.
- **Eradication:** Patch vulnerable endpoints with parameterized queries and sanitize stored payloads.
- **Recovery:** Redeploy fixed builds, re-run automated security tests, and monitor WAF telemetry.
- Reference: [OWASP XSS Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html)
