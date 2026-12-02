# Domain 5: Risk, Governance & Compliance (3-Minute Essential)

> **Intermediate Track** | **Exam Weight:** 20% (`6 / 30` Questions) | **Reading Time:** ~3 min

Technical controls only succeed when backed by clear **risk assessment**, **security policies**, **vendor risk checks**, and **compliance** oversight.

---

## 1. Core Theory & Standards

- **Risk Management Process** ([NIST SP 800-30 Rev. 1](https://csrc.nist.gov/pubs/sp/800/30/r1/final)):
  - **Risk = Likelihood × Impact** of a threat exploiting a vulnerability.
  - Four risk responses: **Mitigate** (apply MFA/patches), **Transfer** (cyber insurance), **Avoid** (retire legacy service), or **Accept** (documented sign-off for low risk).
- **Governance, Policies & Compliance** ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline); [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)):
  - **Policies** state mandatory rules; **Standards** set technical baselines (e.g., TLS 1.3); **Procedures** give step-by-step instructions.
  - Privacy and regulatory frameworks (e.g., PDPA, GDPR, PCI-DSS) require lawful data handling and breach reporting.
- **Third-Party & Supply Chain Risk** ([NIST NICE Framework](https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center)):
  - Vet third-party libraries, SaaS vendors, and APIs via dependency scanning and Security SLAs.

---

## 2. Log Telemetry & KQL Indicators

Governance and compliance audits monitor policy violations, unapproved software installs, and privileged audit trail changes:

```kql
source == "audit" and (action == "policy_disabled" or action == "public_export")
```

- **Watch for:** Disabled audit logging, unapproved bulk PII exports, or critical CVEs left unpatched past SLA deadlines.

---

## 3. Alert Triage (TP vs. FP)

| True Positive (Real Incident) | False Positive (Benign Context) |
|---|---|
| Unapproved bulk export of customer PII outside business hours | Scheduled compliance report exported by an authorized auditor under **`CHG-XXXX`** |
| Audit logging disabled on a production database without approval | Planned log-collector upgrade matching an approved maintenance ticket |

---

## 4. Playbook Principles & References

- **Containment:** Suspend unauthorized data exports and re-enable tamper-resistant audit logging immediately.
- **Eradication:** Revoke excessive vendor/user permissions and patch overdue critical dependencies.
- **Recovery:** Document findings for governance review, update policy controls, and verify compliance checks pass.
- Reference: [NIST SP 800-61 Rev. 3](https://csrc.nist.gov/pubs/sp/800/61/r3/final)
