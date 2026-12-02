# i3.1 Network Segmentation, Firewalls, DMZ & Cloud Shared Responsibility

## 1. Core Technical Theory

**Defense in Depth** places multiple independent security layers between attackers and critical assets ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline); [NIST SP 800-207](https://csrc.nist.gov/pubs/sp/800/207/final)):

- **DMZ & Private Subnets:** Public reverse proxies or web servers sit in a screened subnet (DMZ), while application databases reside in isolated internal subnets with no public IP.
- **Firewalls & Micro-segmentation:** Stateful firewalls inspect connection state and allow only explicitly required ports (`443` inbound to proxy, `5432` only from app tier to DB).
- **Cloud Shared Responsibility Model:** In IaaS/PaaS/SaaS, the provider secures the underlying physical infrastructure, while the tenant remains responsible for **identity configuration (IAM), network security groups, encryption keys, and data classification** ([NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)).

## 2. Practical Defense & Triage

- Never expose database ports (`5432`, `3306`, `27017`) or management ports (`22`, `3389`) directly to `0.0.0.0/0`.
- Verify unexpected `firewall deny` or cloud security-group change events against approved change tickets (`CHG-`) before escalating.

## 3. References

- [ISC2 CC Official Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)
- [NIST SP 800-207 — Zero Trust Architecture](https://csrc.nist.gov/pubs/sp/800/207/final)
- [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
