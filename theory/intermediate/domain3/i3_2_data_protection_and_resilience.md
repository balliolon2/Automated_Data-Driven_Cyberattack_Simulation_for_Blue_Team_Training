# i3.2 Data Protection, Cryptographic Storage & Resilience (RPO/RTO)

## 1. Core Technical Theory

Protecting sensitive data requires matching controls to **Data States** (at rest, in transit, in use) and preparing for disruption ([OWASP Cryptographic Storage](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)):

- **Data at Rest & Key Management:** Encrypt databases and backups with AES-256; store encryption keys in a dedicated KMS/HSM separate from the encrypted data and never hardcode keys in source code.
- **Data Classification & DLP:** Label data (`Public`, `Internal`, `Confidential`, `Restricted`) to enforce retention, access rules, and Data Loss Prevention (DLP) policies.
- **Resilience Metrics (RPO & RTO)** ([NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)):
  - **RPO (Recovery Point Objective):** Maximum tolerable age of lost data (e.g., 15 minutes → requires frequent snapshots).
  - **RTO (Recovery Time Objective):** Maximum tolerable downtime before service restoration.

## 2. Practical Defense & Triage

- Keep immutable, isolated backups so ransomware cannot encrypt recovery points.
- Alert on bulk exports, large outbound transfers, or unencrypted secret commits in CI pipelines.

## 3. References

- [OWASP Cryptographic Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)
- [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
