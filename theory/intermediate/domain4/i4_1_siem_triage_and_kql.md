# i4.1 SIEM Log Triage, Basic KQL Filtering & Alert Validation

## 1. Core Technical Theory

Effective **SIEM (Security Information and Event Management)** triage depends on structured, tamper-resistant logging and systematic filtering ([OWASP Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html)):

- **Log Quality Essentials:** Record authentication successes/failures, privilege changes, input validation rejections, and outbound network connections with consistent UTC timestamps and correlation IDs.
- **KQL Investigation Pattern:** Filter by `source`, `host`, `src_ip`, or `user`, then widen the time window around an alert to inspect what happened *before* and *after* the trigger.
- **Context Correlation (TP vs. FP):** High/warning severity alone does not prove an attack. Always check for benign context logs—such as approved `CHG-` maintenance tickets, authorized scanner IPs, or HR travel notices—before isolating hosts ([NIST SP 800-61 Rev. 3](https://csrc.nist.gov/pubs/sp/800/61/r3/final)).

## 2. Practical Defense & Triage

- Build KQL queries targeting specific entities (`host == "api-prod-01"` or `src_ip == "203.0.113.45"`) rather than clicking every high-severity row blindly.
- Protect log integrity by shipping logs off-host to append-only SIEM storage so attackers cannot wipe local trails.

## 3. References

- [OWASP Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html)
- [NIST SP 800-61 Rev. 3 — Incident Response Recommendations](https://csrc.nist.gov/pubs/sp/800/61/r3/final)
- [MITRE ATT&CK® Enterprise Matrix](https://attack.mitre.org/matrices/enterprise/)
