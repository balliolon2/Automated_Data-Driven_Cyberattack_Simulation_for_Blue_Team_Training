# References & Source Provenance

This document is the canonical registry of all references used in the **Automated Data-Driven Cyberattack Simulation for Blue Team Training** project. It records where each dataset comes from, which Domain it is mapped to, what usage restrictions apply, and how it must be cited in reports or publications.

This document is documentation only. It does not change the database schema or the data formats used by the system.

## 1. Purpose

- Define a stable reference key for every data source used by the project.
- Record the provenance of the Pre-test/Post-test question bank, from chapter and question range down to the source file.
- Define a consistent citation format across the project, in project documents, reports, and source code.
- Record copyright restrictions and open risks so that stakeholders can make informed decisions.
- Serve as a template for adding new sources in the future.

## 2. Status and Dates

| Item | Value |
|---|---|
| Status | Active — used as the project's primary registry |
| Date created | 2026-10-20 |
| Last updated | 2026-12-02 |
| Document owner | Project Owner |
| Scope | Content sources and data ingested into the database |

## 3. Citation Convention

The project uses a two-tier citation convention, with **APA 7th** as the primary citation style:

1. **Project key `[R1]`** — used for internal traceability, such as in design documents, the Decision Log, issues, and comments in code or scripts. This key is bound to the registry in this document only.
2. **In-text citation `(Gorgotsias, 2024)`** — used in narrative sentences in reports, theses, and publications, following APA 7th.
3. **BibTeX key `gorgotsias2024securityplus`** — used when producing documents with LaTeX or tools that read `docs/references.bib`.

In project text and reports, use both `[R1]` and `(Gorgotsias, 2024)` together: `[R1]` identifies the source at the registry level, while `(Gorgotsias, 2024)` provides the academic citation under APA 7th.

Example:

> The project's Pre-test and Post-test question banks are reproduced from the Security+ SY0-701 practice-test book [R1] (Gorgotsias, 2024).

## 4. Reference Registry

| R-ID | Short citation | Source type | Used in project | Status |
|---|---|---|---|---|
| R1 | (Gorgotsias, 2024) | Book — practice tests & PBQs | Pre-test/Post-test question bank, 540 questions (`examination/`) | Active |
| R2 | (CompTIA, 2023) | Domain Taxonomy Syllabus | Five-domain syllabus mapping (`domain1`–`domain5`) for UI & assessment parity | Active |
| R3 | (Cichonski et al., 2012; NIST, 2020, 2024, 2025) | U.S. Federal Agency Standards (NIST CSRC: SP 800-53r5, SP 800-61r2/r3, SP 800-207, SP 800-30r1, CSF 2.0) | Core controls, Zero Trust Architecture, risk assessment, and incident response lifecycle in Theory Modules (`theory/`) | Active |
| R4 | (The MITRE Corporation, 2024) | Threat Knowledge Base (ATT&CK® Enterprise) | Clickable adversary tactics, techniques, and telemetry detection mappings in Theory Modules & Scenarios | Active |
| R5 | (OWASP Foundation, 2021; Wikipedia contributors, 2026) | Open Web Standard & Wikipedia Reference Articles | Core security terminology, CIA triad, cryptography/PKI, vulnerabilities, network defense, SIEM, and compliance in Theory Modules | Active |
| R6 | (CISA, 2023–2025; CMU ISO, 2025; Stanford UIT, 2025; Microsoft Learn, 2025) | Federal Cybersecurity Agency (CISA), Universities (CMU & Stanford), & Query Docs | Ransomware/phishing/Zero Trust maturity guidance, university IR procedures, and KQL reference in Theory Modules | Active |
| R7 | (NIST, 2006–2024; Wikipedia contributors, 2026) | Federal Technical Publications & Open Encyclopedia | Sub-topic curriculum modules (`1.1`–`5.6`) across `theory/domain1/`–`theory/domain5/` | Active |
| R8 | (Lewis, 1995, 2018) | Peer-Reviewed Psychometric Usability Instrument (CSUQ v3) | Post-Test Evaluation Questionnaire usability items (`q1`–`q16`) & subscales (`SYSUSE`, `INFOQUAL`, `INTERQUAL`, `OVERALL`) | Active |
| R9 | (Hart & Staveland, 1988; Hart, 2006) | Peer-Reviewed Cognitive Workload Instrument (NASA-TLX / Raw TLX) | Post-Test Evaluation Questionnaire 6-dimension workload assessment (`nasa_tlx_scores`) & Paper Statistics methodology guide | Active |
| R10 | (ISO/IEC, 2023) | International Software Quality Standard (SQuaRE — ISO/IEC 25010:2023; superseding 25010:2011) | 10-dimension System-Level Non-Functional Requirement (NFR) Evaluation Matrix & IEEE engineering report (`/admin/nfr`, Issue #15) | Active |
| R11 | (CISA, 2024) | U.S. Federal Agency Website — *Secure Our World* & *Cyber Essentials* | Beginner Track Pre-Test / Post-Test bilingual question bank (`examination/beginner/`, Domains 1–5; Issue #108), Beginner Learning Theory Hub (`theory/beginner/`, Issue #109), & Beginner Static Fallback Scenarios (`scripts/scenarios_beginner.json`, Issue #110) | Active |
| R12 | (NIST, 2024) | U.S. Federal Agency Website — *Small Business Cybersecurity Corner* & *CSF 2.0* | Beginner Track Pre-Test / Post-Test bilingual question bank (`examination/beginner/`, Domains 1–5; Issue #108), Beginner Learning Theory Hub (`theory/beginner/`, Issue #109), & Beginner Static Fallback Scenarios (`scripts/scenarios_beginner.json`, Issue #110) | Active |
| R13 | (NCSA Thailand, 2024) | Thai National Cybersecurity Agency Website — *NCSA / ThaiCERT Cyber Hygiene Guides* | Beginner Track Pre-Test / Post-Test bilingual question bank (`examination/beginner/`, Domains 1–5; Issue #108), Beginner Learning Theory Hub (`theory/beginner/`, Issue #109), & Beginner Static Fallback Scenarios (`scripts/scenarios_beginner.json`, Issue #110) | Active |
| R14 | (ISC2, 2024) | Professional Certification Body Website — *Certified in Cybersecurity (CC) Official Exam Outline* | Intermediate Track Pre-Test / Post-Test bilingual question bank (`examination/intermediate/`, Domains 1–5; Issue #108), Intermediate Learning Theory Hub (`theory/intermediate/`, Issue #109), & Intermediate Static Fallback Scenarios (`scripts/scenarios_intermediate.json`, Issue #110) | Active |
| R15 | (OWASP Foundation, 2021–2024) | Open Web Security Standard Website — *OWASP Top 10:2021* & *OWASP Cheat Sheet Series* | Intermediate Track Pre-Test / Post-Test bilingual question bank (`examination/intermediate/`, Domains 1–5; Issue #108), Intermediate Learning Theory Hub (`theory/intermediate/`, Issue #109), & Intermediate Static Fallback Scenarios (`scripts/scenarios_intermediate.json`, Issue #110) | Active |
| R16 | (NIST, 2020–2025; The MITRE Corporation, 2024) | Federal Technical Standards & Threat Knowledge Base Websites — *NIST CSRC (SP 800-53r5/61r3/207/30r1), NICE Framework, & MITRE ATT&CK®* | Intermediate Track Pre-Test / Post-Test bilingual question bank (`examination/intermediate/`, Domains 1–5; Issue #108), Intermediate Learning Theory Hub (`theory/intermediate/`, Issue #109), & Intermediate Static Fallback Scenarios (`scripts/scenarios_intermediate.json`, Issue #110) | Active |

`R-ID` codes are permanent. They must never be reused or redefined, even after the reference is retired.

## 5. R1 — Full Reference (APA 7th)

Gorgotsias, N. (2024). *CompTIA Security+ SY0-701 practice tests & PBQs: Exam SY0-701* (3rd ed.). ExamsDigest LLC; LabsDigest LLC.

| Field | Value |
|---|---|
| Author | Gorgotsias, Nikolaos |
| Year | 2024 |
| Title | CompTIA Security+ SY0-701 Practice Tests & PBQs: Exam SY0-701 |
| Edition | 3rd |
| Publisher | ExamsDigest LLC and LabsDigest LLC |
| ISBN | 9781953041241 |
| Pages | 1620 |
| Language | English |

Notes:

- The edition information (3rd ed.) is recorded as confirmed by the Project Owner on 2026-10-20.
- No place of publication is recorded in this registry, and none should be invented.
- The BibTeX entry is in [`docs/references.bib`](references.bib) under the key `gorgotsias2024securityplus`.

## 6. Provenance and Chapter → Domain Mapping

Chapters 1–5 of the source book are used as the source of the question bank, mapped one chapter per project Domain as follows:

| Chapter | Book TOC chapter title | domain_id | Project domain name | Question range | Source file | Count in original | Count ingested |
|---|---|---|---|---|---|---|---|
| Ch1 | General Security Concepts | domain1 | Security Concepts | Q1–Q110 | `examination/domain1_security_concepts.md` | 110 | 110 |
| Ch2 | Threats, Vulnerabilities, and Mitigations | domain2 | Threats, Vulnerabilities, and Mitigations | Q111–Q220 | `examination/domain2_threats_vulnerabilities.md` | 110 | 110 |
| Ch3 | Implementation | domain3 | Security Architecture | Q221–Q310 | `examination/domain3_security_architecture.md` | 90 | 90 |
| Ch4 | Security Operations | domain4 | Security Operations | Q311–Q460 | `examination/domain4_security_operations.md` | 150 | 150 |
| Ch5 | Security Program Management and Oversight | domain5 | Security Management | Q461–Q540 | `examination/domain5_security_management.md` | 80 | 80 |
| **Total** | | | | **Q1–Q540** | | **540** | **540** |

Note: The ingested counts in the table reflect the correct state after normalization (see Section 10), and `parsed_questions.json` at the repository root records 540 entries. If the counts do not match, run `python scripts/parse_exams.py` from the repository root to regenerate.

## 7. Use of the Question Bank

- The system generates Pre-test and Post-test sets of **30 questions each** per learner.
- The per-Domain quota in each set is **Domain 1 = 4, Domain 2 = 7, Domain 3 = 5, Domain 4 = 8, Domain 5 = 6** (30 total).
- The system enforces **Zero Overlap**: questions that appear in a learner's Pre-test are not used in the same learner's Post-test.
- **Question text, options, answers, and explanations are content-verbatim**: no rewording or editing; the substantive content remains unchanged.
- The parser performs Markdown/whitespace normalization during extraction (for example, stripping `**` and collapsing consecutive spaces to one). This is existing extraction behavior and does not change the substantive content.
- The only edit to the source text is the single added period in the Question 444 heading, recorded in Section 10.

## 8. Note: Chapter 3 Title Does Not Match the Domain Name

The source book names Chapter 3 **"Implementation"** in its table of contents, while the project maps this chapter to **CompTIA Domain 3 "Security Architecture"**.

This difference is a naming difference, not a data discrepancy:

- The mapping follows the **chapter order and question ranges** (Q221–Q310) as the primary basis.
- Project Domain names follow the CompTIA Security+ SY0-701 Domain structure used by the system.
- When referring to Chapter 3 in reports, cite both the book's chapter title and the project's Domain name to avoid confusion.

## 9. Data Traceability

The parser-generated file (`parsed_questions.json` at the repository root) records flat provenance fields on every question:

| Field | Type | Meaning |
|---|---|---|
| `source_ref` | string | Reference key in this registry; the current value is `"R1"`. |
| `source_chapter` | integer | Source book chapter number (1–5). |
| `source_question_no` | integer | Source book question number (1–540). |

How it works:

- The parser sets `source_ref` from the source reference constant and derives `source_chapter` from the Domain → Chapter mapping table (`domain1` → Chapter 1, …, `domain5` → Chapter 5).
- `source_question_no` is read directly from the question headings in the source Markdown files.
- **No database schema changes** are made. These fields are artifact metadata used for traceability, not new PostgreSQL columns.
- `examination/questions.json` was once a duplicate file not referenced by any script and has been removed. The only official artifact is `parsed_questions.json` at the repository root.

## 10. Normalization Record — Question 444

Date: **2026-10-20**

The source file `examination/domain4_security_operations.md` had a formatting defect in the **Question 444** heading: **there was no period after the question number**, so the parser's heading pattern did not match and the question was skipped.

Fix:

- Add **only a period after the question number** (`**Question 444**` → `**Question 444.**`).
- **No question text, options, answers, or explanations were changed.**

Result:

| State | Questions ingested |
|---|---|
| Before normalization | 539 |
| After normalization | **540** |

The expected total for the question bank is **540 questions**, and this number must match the total in the table in Section 6.

## 11. Usage Restrictions and Copyright

- The source book and question bank are **copyrighted** works. The question text, options, answers, and explanations remain the copyright of the **author and publisher**.
- This project uses this material for **internal academic use and training only**.
- **Do not publish, resell, or redistribute the question text or explanations** in any form outside the project's internal use scope.
- Reports, presentations, and publications that reference the question bank **must cite the source** using the formats in Sections 3 and 5.
- This document records facts and usage restrictions only. It is **not legal advice** and does not confirm or grant any rights.

## 12. Open Risk

| Item | Detail |
|---|---|
| Risk | The project's current public GitHub repository includes a verbatim copy of the question bank, which may conflict with the usage restrictions of the source book. |
| Status | **Open** as of 2026-10-20 |
| Owner | Project Owner |
| Decision | Under discussion with the academic advisor; no conclusion yet. |
| Permission document | **No document confirming permission from the publisher exists**, and this document is not a claim that permission has been granted. |
| Impact | May affect publication of the repository, submission of the work, and downstream use of the work. |

Options considered (not confirmed): restrict repository access, separate the question bank from the public area, or replace some questions with self-authored items. A decision is pending from the Project Owner and the academic advisor.

## 13. Adding a New Reference

When the project adopts a new content source, the following steps must be completed **before** parsing or ingesting the data:

1. Assign the next `R-ID` in sequence (`R2`, `R3`, …); never reuse a code.
2. Add the full APA 7th reference entry in the registry section of this document.
3. Add a BibTeX entry to [`docs/references.bib`](references.bib) with a key consistent with the author name and year.
4. Record provenance: chapter/section, data range, source file, item count, and mapping to project Domains or entities.
5. Record usage and copyright restrictions, including any open risks.
6. Update the last-updated date and add an entry to the Revision History.

Sources that do not complete these steps must not enter the parsing or ingestion pipeline.

## 14. Learning Theory Curriculum Provenance (R2–R6)

The Learning Theory Hub (`theory/domain1_*.md` through `theory/domain5_*.md`) synthesizes educational prose exclusively from **verifiable public websites**—**Wikipedia**, **U.S. federal cybersecurity agencies (NIST & CISA)**, **academic universities (Carnegie Mellon University & Stanford University)**, and **open technical standards (MITRE ATT&CK, OWASP, Microsoft Learn)**—rather than copyrighted textbooks, with clickable HTTPS links embedded directly inside each Theory Module. No textbook prose is reproduced.

### R2 — Domain Taxonomy Alignment (Domain 1–Domain 5 Syllabus)

CompTIA, Inc. (2023). *CompTIA Security+ certification exam objectives (Exam SY0-701)*. Computing Technology Industry Association. [https://www.comptia.org/certifications/security](https://www.comptia.org/certifications/security)

- **BibTeX key**: `comptia2023sy0701`
- **Mapping**: Defines only the 5 domain IDs and question quotas (`Domain 1.0` 12%, `Domain 2.0` 22%, `Domain 3.0` 18%, `Domain 4.0` 28%, `Domain 5.0` 20%) mapped 1:1 to `theory/domain1_security_concepts.md` – `theory/domain5_security_management.md`. Explanatory content comes from `R3`–`R6`.
- **Usage & Copyright**: Publicly published domain taxonomy outline.

### R3 — NIST Computer Security Resource Center (CSRC) Publications

1. National Institute of Standards and Technology. (2020). *Security and privacy controls for information systems and organizations* (NIST SP 800-53 Rev. 5). [https://csrc.nist.gov/pubs/sp/800/53/r5/final](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
2. Rose, S., Borchert, O., Mitchell, S., & Connelly, S. (2020). *Zero trust architecture* (NIST SP 800-207). [https://csrc.nist.gov/pubs/sp/800/207/final](https://csrc.nist.gov/pubs/sp/800/207/final)
3. Cichonski, P., Millar, T., Grance, T., & Scarfone, K. (2012). *Computer security incident handling guide* (NIST SP 800-61 Rev. 2). [https://csrc.nist.gov/pubs/sp/800/61/r2/final](https://csrc.nist.gov/pubs/sp/800/61/r2/final)
4. National Institute of Standards and Technology. (2025). *Incident response recommendations and considerations for cybersecurity risk management: A CSF 2.0 community profile* (NIST SP 800-61 Rev. 3). [https://csrc.nist.gov/pubs/sp/800/61/r3/final](https://csrc.nist.gov/pubs/sp/800/61/r3/final)
5. National Institute of Standards and Technology. (2012). *Guide for conducting risk assessments* (NIST SP 800-30 Rev. 1). [https://csrc.nist.gov/pubs/sp/800/30/r1/final](https://csrc.nist.gov/pubs/sp/800/30/r1/final)
6. NIST Cybersecurity Framework (CSF 2.0) & CSRC Glossary: [https://www.nist.gov/cyberframework](https://www.nist.gov/cyberframework) | [https://csrc.nist.gov/glossary](https://csrc.nist.gov/glossary)

- **BibTeX keys**: `cichonski2012nist80061r2`, `nist2020sp80053r5`, `rose2020nist800207`, `nist2025sp80061r3`, `nist2012sp80030r1`
- **Mapping**: Authoritative agency foundation across all five Theory Modules (`domain1`–`domain5`).
- **Usage & Copyright**: U.S. federal government publications in the public domain; unrestricted academic and educational use with attribution.

### R4 — MITRE ATT&CK® Enterprise Matrix

The MITRE Corporation. (2024). *MITRE ATT&CK® Enterprise Matrix*. [https://attack.mitre.org/matrices/enterprise/](https://attack.mitre.org/matrices/enterprise/)

- **BibTeX key**: `mitre2024attack`
- **Mapping**: Used in Section 2 of all five Theory Modules with direct clickable links (`https://attack.mitre.org/techniques/Txxxx/`) for `T1621`, `T1078`, `T1556`, `T1553`, `T1566`, `T1190`, `T1059`, `T1486`, `T1021`, `T1562`, `T1048`, `T1090`, `T1003`, `T1053`, `T1110`, `T1071`, `T1070`, `T1567`, `T1199`, `T1530`.
- **Usage & Copyright**: Openly accessible knowledge base licensed under the MITRE ATT&CK Terms of Use with attribution.

### R5 — OWASP Top 10 (2021) & Wikipedia Security Reference Articles

1. OWASP Foundation. (2021). *OWASP Top 10:2021 — The ten most critical web application security risks*. [https://owasp.org/Top10/](https://owasp.org/Top10/)
2. Wikipedia contributors. (2026). Encyclopedia reference articles with direct clickable URLs in `theory/*.md`, including [Information security](https://en.wikipedia.org/wiki/Information_security), [Public-key cryptography](https://en.wikipedia.org/wiki/Public-key_cryptography), [Public key infrastructure](https://en.wikipedia.org/wiki/Public_key_infrastructure), [Access control](https://en.wikipedia.org/wiki/Access_control), [Authentication](https://en.wikipedia.org/wiki/Authentication), [Zero trust security model](https://en.wikipedia.org/wiki/Zero_trust_security_model), [Phishing](https://en.wikipedia.org/wiki/Phishing), [Social engineering](https://en.wikipedia.org/wiki/Social_engineering_%28security%29), [Malware](https://en.wikipedia.org/wiki/Malware), [Ransomware](https://en.wikipedia.org/wiki/Ransomware), [SQL injection](https://en.wikipedia.org/wiki/SQL_injection), [Cross-site scripting](https://en.wikipedia.org/wiki/Cross-site_scripting), [Defense in depth](https://en.wikipedia.org/wiki/Defense_in_depth_%28computing%29), [DMZ](https://en.wikipedia.org/wiki/DMZ_%28computing%29), [Firewall](https://en.wikipedia.org/wiki/Firewall_%28computing%29), [Security operations center](https://en.wikipedia.org/wiki/Security_operations_center), [SIEM](https://en.wikipedia.org/wiki/Security_information_and_event_management), [Intrusion detection system](https://en.wikipedia.org/wiki/Intrusion_detection_system), [Computer security incident management](https://en.wikipedia.org/wiki/Computer_security_incident_management), [Digital forensics](https://en.wikipedia.org/wiki/Digital_forensics), [Risk management](https://en.wikipedia.org/wiki/Risk_management), [Data loss prevention](https://en.wikipedia.org/wiki/Data_loss_prevention_software), [Business continuity](https://en.wikipedia.org/wiki/Business_continuity), and [GDPR](https://en.wikipedia.org/wiki/General_Data_Protection_Regulation).

- **BibTeX keys**: `owasp2021top10`, `wikipedia2026infosec`
- **Usage & Copyright**: OWASP documentation and Wikipedia articles are licensed under CC BY-SA 4.0; synthesized into original educational prose with direct clickable links.

### R6 — CISA Federal Guidance, University Security Programs (CMU & Stanford), & KQL Reference

1. Cybersecurity and Infrastructure Security Agency (CISA). *Zero Trust Maturity Model*: [https://www.cisa.gov/zero-trust-maturity-model](https://www.cisa.gov/zero-trust-maturity-model) | *#StopRansomware*: [https://www.cisa.gov/stopransomware](https://www.cisa.gov/stopransomware) | *Phishing Guidance*: [https://www.cisa.gov/topics/cyber-threats-and-responses/phishing](https://www.cisa.gov/topics/cyber-threats-and-responses/phishing)
2. Carnegie Mellon University — Information Security Office (ISO). *Computer Security Incident Response Plan*: [https://www.cmu.edu/iso/governance/procedures/incident-response.html](https://www.cmu.edu/iso/governance/procedures/incident-response.html)
3. Stanford University — University IT Information Security (SISA). *Information Security Portal*: [https://uit.stanford.edu/security](https://uit.stanford.edu/security) | *Incident Reporting & Response*: [https://uit.stanford.edu/security/report-incident](https://uit.stanford.edu/security/report-incident)
4. Microsoft Learn. *Kusto Query Language (KQL) Overview*: [https://learn.microsoft.com/en-us/kusto/query/](https://learn.microsoft.com/en-us/kusto/query/)

- **BibTeX keys**: `cisa2023ztmm`, `cmu2025irplan`, `stanford2025infosec`, `microsoft2025kql`
- **Mapping**: Grounds federal threat advisories (`domain2`, `domain3`), university governance & incident response procedures (`domain4`, `domain5`), and SOC query patterns (`domain1`–`domain5`).
- **Usage & Copyright**: CISA publications are U.S. government public domain; CMU ISO, Stanford UIT, and Microsoft Learn pages are publicly published institutional/technical documentation cited via clickable URLs.

### Provenance Summary Table (`theory/` Curriculum)

| Domain ID | Project Domain Name | Source File | Registered Sources | Primary Web Reference |
|---|---|---|---|---|
| `domain1` | General Security Concepts | `theory/domain1_security_concepts.md` | R2, R3, R4, R5, R6 | [NIST SP 800-53r5](https://csrc.nist.gov/pubs/sp/800/53/r5/final) |
| `domain2` | Threats, Vulnerabilities, and Mitigations | `theory/domain2_threats_vulnerabilities.md` | R2, R3, R4, R5, R6 | [OWASP Top 10:2021](https://owasp.org/Top10/) |
| `domain3` | Security Architecture | `theory/domain3_security_architecture.md` | R2, R3, R4, R5, R6 | [NIST SP 800-207](https://csrc.nist.gov/pubs/sp/800/207/final) |
| `domain4` | Security Operations | `theory/domain4_security_operations.md` | R2, R3, R4, R5, R6 | [NIST SP 800-61r3](https://csrc.nist.gov/pubs/sp/800/61/r3/final) |
| `domain5` | Security Management | `theory/domain5_security_management.md` | R2, R3, R4, R5, R6 | [CMU ISO Incident Response](https://www.cmu.edu/iso/governance/procedures/incident-response.html) |

### R7 — Sub-Topic Agency, Encyclopedia & Technical Reference Extensions (SY0-701 Sub-Topics 1.1–5.6)

To ground all **28 granular SY0-701 Sub-Topic Markdown modules** (`theory/domain1/*.md` through `theory/domain5/*.md`) in verified public web sources with zero textbook dependency, the following additional NIST CSRC and Wikipedia articles are registered:

1. National Institute of Standards and Technology:
   - NIST SP 800-88 Rev. 1 (*Guidelines for Media Sanitization*): [https://csrc.nist.gov/pubs/sp/800/88/r1/final](https://csrc.nist.gov/pubs/sp/800/88/r1/final)
   - NIST SP 800-40 Rev. 4 (*Guide to Enterprise Patch Management Planning*): [https://csrc.nist.gov/pubs/sp/800/40/r4/final](https://csrc.nist.gov/pubs/sp/800/40/r4/final)
   - NIST SP 800-63-3 (*Digital Identity Guidelines*): [https://csrc.nist.gov/pubs/sp/800/63/3/final](https://csrc.nist.gov/pubs/sp/800/63/3/final)
   - NIST SP 800-161 Rev. 1 (*Cybersecurity Supply Chain Risk Management Practices*): [https://csrc.nist.gov/pubs/sp/800/161/r1/final](https://csrc.nist.gov/pubs/sp/800/161/r1/final)
   - NIST SP 800-86 (*Guide to Integrating Forensic Techniques into Incident Response*): [https://csrc.nist.gov/pubs/sp/800/86/final](https://csrc.nist.gov/pubs/sp/800/86/final)
   - NIST SP 800-115 (*Technical Guide to Information Security Testing and Assessment*): [https://csrc.nist.gov/pubs/sp/800/115/final](https://csrc.nist.gov/pubs/sp/800/115/final)
   - NIST SP 800-50 Rev. 1 (*Building a Cybersecurity and Privacy Learning Program*): [https://csrc.nist.gov/pubs/sp/800/50/r1/final](https://csrc.nist.gov/pubs/sp/800/50/r1/final)
2. Wikipedia contributors (CC BY-SA 4.0) additional verified articles: [Security controls](https://en.wikipedia.org/wiki/Security_controls), [Change management (engineering)](https://en.wikipedia.org/wiki/Change_management_(engineering)), [Change control](https://en.wikipedia.org/wiki/Change_control), [Hardware security module](https://en.wikipedia.org/wiki/Hardware_security_module), [Threat (computer)](https://en.wikipedia.org/wiki/Threat_(computer)), [Advanced persistent threat](https://en.wikipedia.org/wiki/Advanced_persistent_threat), [Attack surface](https://en.wikipedia.org/wiki/Attack_surface), [Vulnerability (computing)](https://en.wikipedia.org/wiki/Vulnerability_(computing)), [Indicator of compromise](https://en.wikipedia.org/wiki/Indicator_of_compromise), [Endpoint detection and response](https://en.wikipedia.org/wiki/Endpoint_detection_and_response), [Cloud computing security](https://en.wikipedia.org/wiki/Cloud_computing_security), [Infrastructure as code](https://en.wikipedia.org/wiki/Infrastructure_as_code), [Network segmentation](https://en.wikipedia.org/wiki/Network_segmentation), [Data sanitization](https://en.wikipedia.org/wiki/Data_sanitization), [Data remanence](https://en.wikipedia.org/wiki/Data_remanence), [Vulnerability management](https://en.wikipedia.org/wiki/Vulnerability_management), [CVSS](https://en.wikipedia.org/wiki/CVSS), [Security orchestration](https://en.wikipedia.org/wiki/Security_orchestration), [Identity management](https://en.wikipedia.org/wiki/Identity_management), [Multi-factor authentication](https://en.wikipedia.org/wiki/Multi-factor_authentication), [Chain of custody](https://en.wikipedia.org/wiki/Chain_of_custody), [Information security governance](https://en.wikipedia.org/wiki/Information_security_governance), [Business impact analysis](https://en.wikipedia.org/wiki/Business_impact_analysis), [Supply chain security](https://en.wikipedia.org/wiki/Supply_chain_security), [Regulatory compliance](https://en.wikipedia.org/wiki/Regulatory_compliance), [Penetration test](https://en.wikipedia.org/wiki/Penetration_test), [Information technology security audit](https://en.wikipedia.org/wiki/Information_technology_security_audit), and [Security awareness](https://en.wikipedia.org/wiki/Security_awareness).

- **BibTeX keys**: `nist2015sp80088r1`, `nist2022sp80040r4`, `nist2017sp80063_3`, `nist2022sp800161r1`, `nist2006sp80086`, `nist2008sp800115`, `nist2024sp80050r1`, `wikipedia2026infosec`
- **Mapping**: Covers all 28 SY0-701 Sub-topics (`1.1`–`5.6`) under `theory/domain1/` through `theory/domain5/` and database table `theory_subtopics`.
- **Usage & Copyright**: NIST SPs are U.S. government public domain; Wikipedia articles are CC BY-SA 4.0. All prose is originally synthesized with direct clickable HTTPS links.

## 15. Post-Test Evaluation Instruments Provenance (R8–R9)

### R8 — Computer System Usability Questionnaire (CSUQ Version 3)

1. Lewis, J. R. (1995). IBM computer usability satisfaction questionnaires: Psychometric evaluation and instructions for use. *International Journal of Human-Computer Interaction*, 7(1), 57–78. [https://doi.org/10.1080/10447319509526110](https://doi.org/10.1080/10447319509526110)
2. Lewis, J. R. (2018). Measuring perceived usability: The CSUQ, SUS, and UMUX. *International Journal of Human-Computer Interaction*, 34(12), 1148–1156. [https://doi.org/10.1080/10447318.2017.1418805](https://doi.org/10.1080/10447318.2017.1418805)

- **BibTeX keys**: `lewis1995csuq`, `lewis2018measuring`
- **Mapping**: Grounds the 16-item Post-Test usability survey (`q1`–`q16`), ascending `1–7` Likert scoring with `N/A` omission rules, and subscale definitions (`SYSUSE` Q1–Q6, `INFOQUAL` Q7–Q12, `INTERQUAL` Q13–Q15, `OVERALL` Q1–Q16) persisted in `evaluation_metrics.csuq_scores`.
- **Usage & Copyright**: Standard published academic psychometric instrument; cited in research publications and thesis methodology per APA 7th.

### R9 — NASA Task Load Index (NASA-TLX & Raw NASA-TLX)

1. Hart, S. G., & Staveland, L. E. (1988). Development of NASA-TLX (Task Load Index): Results of empirical and theoretical research. In P. A. Hancock & N. Meshkati (Eds.), *Human Mental Workload* (*Advances in Psychology*, Vol. 52, pp. 139–183). North-Holland. [https://doi.org/10.1016/S0166-4115(08)62386-9](https://doi.org/10.1016/S0166-4115(08)62386-9)
2. Hart, S. G. (2006). NASA-Task Load Index (NASA-TLX); 20 years later. *Proceedings of the Human Factors and Ergonomics Society Annual Meeting*, 50(9), 904–908. [https://doi.org/10.1177/154193120605000909](https://doi.org/10.1177/154193120605000909)

- **BibTeX keys**: `hart1988nasatlx`, `hart2006nasatlx`
- **Mapping**: Grounds the unweighted 6-dimension Raw NASA-TLX (`Mental Demand`, `Physical Demand`, `Temporal Demand`, `Performance`, `Effort`, `Frustration` on a `0–100` step-`5` scale, with `performance_workload = 100 - performance_rating`) persisted in `evaluation_metrics.nasa_tlx_scores`.
- **Usage & Copyright**: Originally developed at NASA Ames Research Center; widely documented public research workload assessment methodology cited via `[R9]`.

## 16. System Quality Model Provenance (R10)

### R10 — ISO/IEC 25010 Systems and Software Quality Requirements and Evaluation (SQuaRE)

1. International Organization for Standardization & International Electrotechnical Commission. (2023). *Systems and software engineering — Systems and software Quality Requirements and Evaluation (SQuaRE) — Product quality model* (ISO/IEC Standard No. 25010:2023). ISO/IEC. [https://www.iso.org/standard/78176.html](https://www.iso.org/standard/78176.html)
2. International Organization for Standardization & International Electrotechnical Commission. (2011). *Systems and software engineering — Systems and software Quality Requirements and Evaluation (SQuaRE) — System and software quality models* (ISO/IEC Standard No. 25010:2011). ISO/IEC. [https://www.iso.org/standard/35733.html](https://www.iso.org/standard/35733.html)

- **BibTeX keys**: `iso25010_2023`, `iso25010_2011`
- **Mapping**: Grounds the 10-dimension Non-Functional Requirement (NFR) evaluation matrix (`Performance`, `Availability`, `Scalability`, `Reliability`, `Security`, `Data Integrity`, `Reproducibility`, `Usability`, `Maintainability`, `Safety`), metric rubric (`nfr-rubric-v1`), and Admin paper-ready LaTeX/Markdown/Narrative reporting on `/admin/nfr` (Issue #15).
- **Usage & Copyright**: Official international standard citation referenced via standard metadata and APA 7th attribution (`[R10]`); no copyrighted ISO standard text is reproduced.

## 17. Beginner & Intermediate Question Bank Provenance (R11–R16)

All **Beginner** (`examination/beginner/domain{1..5}.json`, 150 questions: `20/35/25/40/30`) and **Intermediate** (`examination/intermediate/domain{1..5}.json`, 150 questions: `20/35/25/40/30`) bilingual (EN + TH) assessment items are **originally authored from registered official public websites** (`provenance_type: "authored_from_source"`, schema also supporting `"public_qa"` when open-licensed public Q&A items are adopted). No copyrighted exam dumps or third-party question banks are scraped or reproduced. Every question carries both a human-readable `source_ref` (`[Rxx] <Document / Topic>`) and a live-verified clickable `source_url` (`https://...`) validated against `scripts/reference_sources.json`.

### R11 — CISA Secure Our World & Cyber Essentials (Beginner Track)

1. Cybersecurity and Infrastructure Security Agency (CISA). (2024). *Secure our world*. U.S. Department of Homeland Security. [https://www.cisa.gov/secure-our-world](https://www.cisa.gov/secure-our-world)
   - Strong Passwords: [https://www.cisa.gov/secure-our-world/use-strong-passwords](https://www.cisa.gov/secure-our-world/use-strong-passwords)
   - Multifactor Authentication (MFA): [https://www.cisa.gov/secure-our-world/turn-mfa](https://www.cisa.gov/secure-our-world/turn-mfa)
   - Recognize and Report Phishing: [https://www.cisa.gov/secure-our-world/recognize-and-report-phishing](https://www.cisa.gov/secure-our-world/recognize-and-report-phishing)
   - Update Software: [https://www.cisa.gov/secure-our-world/update-software](https://www.cisa.gov/secure-our-world/update-software)
2. Cybersecurity and Infrastructure Security Agency (CISA). (2024). *Cyber essentials* & *#StopRansomware*. [https://www.cisa.gov/resources-tools/resources/cyber-essentials](https://www.cisa.gov/resources-tools/resources/cyber-essentials) | [https://www.cisa.gov/stopransomware](https://www.cisa.gov/stopransomware)

- **BibTeX key**: `cisa2024secureourworld`
- **Allowed hostnames**: `www.cisa.gov`, `cisa.gov`
- **Domain Mapping**: Beginner `domain1`–`domain5` (everyday password/MFA hygiene, phishing awareness, software updates, ransomware recovery, and basic security habits).
- **Usage & Copyright**: U.S. federal government publication in the public domain; unrestricted educational use with attribution.

### R12 — NIST Small Business Cybersecurity Corner & CSF 2.0 (Beginner Track)

1. National Institute of Standards and Technology (NIST). (2024). *Small business cybersecurity corner — Cybersecurity basics*. U.S. Department of Commerce. [https://www.nist.gov/itl/smallbusinesscyber](https://www.nist.gov/itl/smallbusinesscyber) | [https://www.nist.gov/itl/smallbusinesscyber/cybersecurity-basics](https://www.nist.gov/itl/smallbusinesscyber/cybersecurity-basics)
2. National Institute of Standards and Technology (NIST). (2024). *NIST cybersecurity framework (CSF 2.0)* & *CSRC glossary*. [https://www.nist.gov/cyberframework](https://www.nist.gov/cyberframework) | [https://csrc.nist.gov/glossary](https://csrc.nist.gov/glossary)

- **BibTeX key**: `nist2024smallbusinesscyber`
- **Allowed hostnames**: `www.nist.gov`, `csrc.nist.gov`
- **Domain Mapping**: Beginner `domain1`–`domain5` (core CIA concepts, device/Wi-Fi protection, backups, incident reporting, and basic risk/governance hygiene).
- **Usage & Copyright**: U.S. federal government public domain; unrestricted educational use with attribution.

### R13 — NCSA Thailand (สกมช.) & ThaiCERT Cyber Hygiene Resources (Beginner Track)

1. National Cyber Security Agency (NCSA Thailand / สำนักงานคณะกรรมการการรักษาความมั่นคงปลอดภัยไซเบอร์แห่งชาติ). (2024). *Public cybersecurity awareness and cyber hygiene portal*. [https://www.ncsa.or.th/](https://www.ncsa.or.th/)
2. ThaiCERT (ศูนย์ประสานการรักษาความมั่นคงปลอดภัยระบบคอมพิวเตอร์ประเทศไทย). (2024). *Public cybersecurity advisories and awareness resources*. [https://www.thaicert.or.th/](https://www.thaicert.or.th/)

- **BibTeX key**: `ncsa2024cyberhygiene`
- **Allowed hostnames**: `www.ncsa.or.th`, `ncsa.or.th`, `www.thaicert.or.th`, `thaicert.or.th`
- **Domain Mapping**: Beginner `domain1`–`domain5` (Thai-context SMS/LINE/call-center scams, personal data & PDPA awareness, safe social media/device usage, and incident reporting channels).
- **Usage & Copyright**: Official Thai public agency educational portals; original scenario questions authored with explicit attribution and clickable URLs.

### R14 — ISC2 Certified in Cybersecurity (CC) Official Exam Outline (Intermediate Track)

1. ISC2, Inc. (2024). *Certified in Cybersecurity (CC) certification & official exam outline*. [https://www.isc2.org/certifications/cc](https://www.isc2.org/certifications/cc) | [https://www.isc2.org/certifications/cc/cc-certification-exam-outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)

- **BibTeX key**: `isc22024cc`
- **Allowed hostnames**: `www.isc2.org`, `isc2.org`
- **Domain Mapping**: Intermediate `domain1`–`domain5` (security principles, access controls, network security, incident response/BC/DR, and security operations fundamentals).
- **Usage & Copyright**: Publicly published official exam syllabus/outline; used strictly as a domain concept taxonomy for originally authored questions (zero copyrighted ISC2 exam questions reproduced).

### R15 — OWASP Top 10:2021 & OWASP Cheat Sheet Series (Intermediate Track)

1. OWASP Foundation. (2021). *OWASP Top 10:2021 — The ten most critical web application security risks*. [https://owasp.org/Top10/](https://owasp.org/Top10/)
2. OWASP Foundation. (2024). *OWASP cheat sheet series*. [https://cheatsheetseries.owasp.org/](https://cheatsheetseries.owasp.org/)
   - Verified topic pages: [Authentication](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html), [SQL Injection Prevention](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html), [XSS Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html), [Session Management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html), [Logging](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html), [Authorization](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html), [CSRF Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html), [Cryptographic Storage](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html), [Transport Layer Security (TLS)](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html).

- **BibTeX key**: `owasp2024cheatsheets`
- **Allowed hostnames**: `owasp.org`, `www.owasp.org`, `cheatsheetseries.owasp.org`
- **Domain Mapping**: Intermediate `domain1`–`domain4` (applied web/API vulnerabilities, authentication/session/authorization controls, cryptography/TLS, and security logging).
- **Usage & Copyright**: Licensed under CC BY-SA 4.0; original questions authored with explicit attribution and clickable URLs.

### R16 — NIST CSRC, NICE Cybersecurity Workforce Framework & MITRE ATT&CK® (Intermediate Track)

1. National Institute of Standards and Technology (NIST). (2024). *NICE cybersecurity workforce framework resource center*. [https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center](https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center)
2. National Institute of Standards and Technology (NIST). *SP 800-61 Rev. 3* ([https://csrc.nist.gov/pubs/sp/800/61/r3/final](https://csrc.nist.gov/pubs/sp/800/61/r3/final)), *SP 800-53 Rev. 5* ([https://csrc.nist.gov/pubs/sp/800/53/r5/final](https://csrc.nist.gov/pubs/sp/800/53/r5/final)), *SP 800-207* ([https://csrc.nist.gov/pubs/sp/800/207/final](https://csrc.nist.gov/pubs/sp/800/207/final)), *SP 800-30 Rev. 1* ([https://csrc.nist.gov/pubs/sp/800/30/r1/final](https://csrc.nist.gov/pubs/sp/800/30/r1/final)).
3. The MITRE Corporation. (2024). *MITRE ATT&CK® Enterprise Matrix*. [https://attack.mitre.org/](https://attack.mitre.org/) | [https://attack.mitre.org/matrices/enterprise/](https://attack.mitre.org/matrices/enterprise/)

- **BibTeX key**: `nist2024niceframework`
- **Allowed hostnames**: `csrc.nist.gov`, `www.nist.gov`, `attack.mitre.org`
- **Domain Mapping**: Intermediate `domain1`–`domain5` (SOC triage, incident handling lifecycle, Zero Trust & defense-in-depth architecture, risk assessment, and ATT&CK adversary tactics).
- **Usage & Copyright**: NIST publications are U.S. government public domain; MITRE ATT&CK® is openly accessible under the MITRE ATT&CK Terms of Use with attribution.

## 18. Revision History

| Date | Item |
|---|---|
| 2026-10-20 | Created the document and registered reference R1 (Gorgotsias, 2024), with the provenance table, Question 444 normalization record, copyright restrictions, and open risk. |
| 2026-11-15 | Registered references R2–R6 (Domain taxonomy, NIST SP 800-53r5/800-61r2/800-61r3/800-207/800-30r1, CISA guides, CMU ISO & Stanford UIT resources, MITRE ATT&CK, OWASP Top 10 2021, Microsoft Learn KQL, and Wikipedia Security Articles) with clickable URLs across all 5 `theory/*.md` modules. |
| 2026-11-16 | Registered reference R7 covering verified NIST CSRC SPs (`800-88r1`, `800-40r4`, `800-63-3`, `800-161r1`, `800-86`, `800-115`, `800-50r1`) and Wikipedia encyclopedia articles for all 28 SY0-701 Sub-topic Markdown files (`theory/domain1/*.md`–`theory/domain5/*.md`). |
| 2026-11-25 | Registered permanent references **R8** (CSUQ v3 — Lewis, 1995; 2018) and **R9** (NASA-TLX / Raw TLX — Hart & Staveland, 1988; Hart, 2006) for Spec 14 Post-Test Evaluation Questionnaire and Paper Statistics (`#13`). |
| 2026-11-25 | Registered permanent reference **R10** (ISO/IEC 25010:2023 / 2011 SQuaRE Product Quality Model) for Spec 15 System-Level Non-Functional Requirement Evaluation Portal (`#15`). |
| 2026-12-02 | Registered permanent references **R11–R16** (CISA Secure Our World/Cyber Essentials, NIST Small Business Cyber/CSF 2.0, NCSA Thailand/ThaiCERT, ISC2 CC Exam Outline, OWASP Top 10 & Cheat Sheet Series, and NIST CSRC/NICE/MITRE ATT&CK) with live-verified official website URLs for Beginner and Intermediate bilingual question banks (`#108` / `#128`). |
| 2026-12-03 | Extended **R11–R13** (`theory/beginner/`) and **R14–R16** (`theory/intermediate/`) provenance to cover the Beginner and Intermediate Learning Theory Hub curricula (`5` Domain Essentials + `10` Optional Deep Dive sub-topics per track in EN and TH; Issue `#109`). |
