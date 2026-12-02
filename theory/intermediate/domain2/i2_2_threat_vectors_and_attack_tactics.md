# i2.2 Threat Vectors, Credential Attacks & ATT&CK Tactics

## 1. Core Technical Theory

The **MITRE ATT&CK® Enterprise Matrix** organizes adversary behavior into tactics (goals) and techniques (methods) ([MITRE ATT&CK®](https://attack.mitre.org/matrices/enterprise/)):

- **Initial Access & Execution:** Phishing links, malicious macros/scripts, or unpatched internet-facing services.
- **Credential Access:**
  - **Brute Force / Password Spraying:** Testing common passwords across many accounts to avoid per-account lockouts ([OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)).
  - **Credential Stuffing:** Replaying leaked username/password pairs from external breaches.
- **Session Hijacking:** Stealing active session cookies or JWTs when cookies lack `HttpOnly`, `Secure`, or short lifetimes ([OWASP Session Management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)).

## 2. Practical Defense & Triage

- Enforce rate limiting, account lockout/backoff, and MFA to defeat password spraying and credential stuffing.
- Correlate `login_failed` across multiple accounts from a single IP (spraying) vs. a single user mistyping a password.

## 3. References

- [MITRE ATT&CK® Enterprise Matrix](https://attack.mitre.org/matrices/enterprise/)
- [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [OWASP Session Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)
