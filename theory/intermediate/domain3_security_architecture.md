# Domain 3: Network, Cloud & Data Protection (3-Minute Essential)

> **Intermediate Track** | **Exam Weight:** 18% (`5 / 30` Questions) | **Reading Time:** ~3 min

Secure architecture limits blast radius through **Defense in Depth**, **network segmentation**, **least-privilege cloud IAM**, and resilient backup recovery.

---

## 1. Core Theory & Standards

- **Network Segmentation & Firewalls** ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline); [NIST SP 800-207](https://csrc.nist.gov/pubs/sp/800/207/final)):
  - Isolate public-facing servers in a **DMZ**; keep databases on private internal subnets unreachable directly from the internet.
  - Enforce **stateful firewalls** and **Zero Trust micro-segmentation** so compromising one web container does not grant direct access to the DB tier.
- **Cloud Shared Responsibility**:
  - Cloud providers secure the physical data center and hypervisor; the customer secures **IAM policies, OS patches, S3/storage permissions, and application data**.
- **Data Protection & Resilience** ([OWASP Cryptographic Storage](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)):
  - Encrypt data **at rest** (AES-256) and **in transit** (TLS 1.3), and define **RPO** (acceptable data loss) and **RTO** (acceptable downtime).

---

## 2. Log Telemetry & KQL Indicators

Architectural probes often appear as blocked lateral connections, exposed ports, or unauthorized cloud storage reads:

```kql
source == "firewall" and action == "deny" and dst_port in (5432, 3306, 22)
```

- **Watch for:** Internal web hosts probing database ports (`5432`/`3306`) or SSH (`22`) across subnets, or public read ACL changes on cloud buckets.

---

## 3. Alert Triage (TP vs. FP)

| True Positive (Real Incident) | False Positive (Benign Context) |
|---|---|
| Web tier host scanning internal DB subnet on port `5432` unexpectedly | Authorized deployment job running DB migrations per **`CHG-XXXX`** |
| Cloud storage bucket policy changed to public-read by an unusual IAM key | Scheduled backup sync between approved private VPC endpoints |

---

## 4. Playbook Principles & References

- **Containment:** Tighten security-group/firewall rules to isolate affected subnets and revoke exposed cloud keys.
- **Eradication:** Close unintended public ports/ACLs and remove unauthorized lateral access paths.
- **Recovery:** Validate network segmentation tests and restore clean snapshots within RTO/RPO targets.
- Reference: [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
