# i5.2 Security Governance, Policies, Compliance & Third-Party Risk

## 1. Core Technical Theory

**Security Governance** aligns technical security operations with organizational goals, legal duties, and vendor accountability ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline); [NIST NICE Framework](https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center)):

- **Policy Hierarchy:**
  - **Policies:** High-level mandatory rules approved by leadership (e.g., Acceptable Use, Data Protection).
  - **Standards:** Specific technical requirements (e.g., minimum 12-char passwords, AES-256).
  - **Guidelines & Procedures:** Recommended practices and step-by-step operational checklists.
- **Compliance & Privacy:** Frameworks such as **PDPA**, **GDPR**, **ISO/IEC 27001**, and **PCI-DSS** mandate data minimization, access logging, and timely breach notification.
- **Third-Party Risk:** Software supply chains, cloud APIs, and external contractors extend your attack surface—require least-privilege API scopes, security questionnaires, and clear incident-notification SLAs.

## 2. Practical Defense & Triage

- Enforce policy-as-code in CI/CD (secret scanning, dependency checks, branch protection) rather than relying on manual spreadsheets alone.
- Audit third-party OAuth/API tokens periodically and revoke unused integrations.

## 3. References

- [ISC2 CC Official Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)
- [NIST NICE Cybersecurity Workforce Framework](https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center)
- [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
