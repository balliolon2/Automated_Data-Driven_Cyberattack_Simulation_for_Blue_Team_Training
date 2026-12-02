# i1.1 Security Principles, Access Control Models & Zero Trust

## 1. Core Technical Theory

In software and network engineering, **Authentication** (verifying who you are) must be cleanly separated from **Authorization** (verifying what you are allowed to do) ([OWASP Authorization Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html)).

- **Least Privilege & Default Deny:** Every user, API service, and container should start with zero permissions and receive only the exact scopes required for its task.
- **Access Control Models:**
  - **DAC (Discretionary):** Resource owners decide permissions (e.g., POSIX file `chmod`).
  - **RBAC (Role-Based):** Permissions attach to roles (`learner`, `specialist`, `admin`), simplifying enterprise onboarding.
  - **ABAC (Attribute-Based):** Policies evaluate dynamic attributes (time of day, TLS client cert, geo-IP).
- **Zero Trust Architecture** ([NIST SP 800-207](https://csrc.nist.gov/pubs/sp/800/207/final)): Eliminates implicit trust based on IP subnet or VPN membership. Every API call passes through a Policy Enforcement Point (PEP) that validates JWT claims, session state, and device posture.

## 2. Practical Defense & Triage

- Enforce authorization checks server-side on every endpoint—never rely on hiding UI buttons client-side (prevents IDOR and privilege escalation).
- Audit `403 Forbidden` spikes and unexpected role changes in SIEM logs to spot lateral movement or broken access control early.

## 3. References

- [NIST SP 800-207 — Zero Trust Architecture](https://csrc.nist.gov/pubs/sp/800/207/final)
- [OWASP Authorization Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html)
- [ISC2 CC Official Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)
