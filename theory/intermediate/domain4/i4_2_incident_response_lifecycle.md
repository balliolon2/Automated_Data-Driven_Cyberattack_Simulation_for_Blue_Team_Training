# i4.2 Incident Response Lifecycle (NIST SP 800-61) & Containment Basics

## 1. Core Technical Theory

**NIST SP 800-61** defines a structured workflow for handling security incidents without causing unnecessary business outages ([NIST SP 800-61 Rev. 3](https://csrc.nist.gov/pubs/sp/800/61/r3/final); [ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)):

1. **Preparation:** Establish IR playbooks, SIEM/EDR visibility, contact trees, and tested backups before an incident occurs.
2. **Detection & Analysis:** Triage alerts, collect volatile/log evidence, scope affected hosts/accounts, and classify True Positive vs. False Positive.
3. **Containment, Eradication & Recovery:**
   - **Containment** stops lateral spread (network-isolate compromised host, revoke tokens, block C2).
   - **Eradication** removes root cause (kill persistence, rotate keys, patch vulnerability).
   - **Recovery** restores verified services cleanly and monitors closely.
4. **Post-Incident Activity:** Hold a blameless lessons-learned review and tune detection rules.

## 2. Practical Defense & Triage

- Never take destructive containment actions (like wiping a production server or locking all accounts) on a False Positive—verify benign context first.
- Preserve logs and memory snapshots before re-imaging a compromised host.

## 3. References

- [NIST SP 800-61 Rev. 3 — Incident Response Recommendations](https://csrc.nist.gov/pubs/sp/800/61/r3/final)
- [ISC2 CC Official Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)
- [NIST NICE Cybersecurity Workforce Framework](https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center)
