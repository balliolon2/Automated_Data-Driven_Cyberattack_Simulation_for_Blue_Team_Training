# โดเมน 1: หลักการความปลอดภัยและการควบคุมสิทธิ์ (สรุป 3 นาที)

> **ระดับ Intermediate** | **สัดส่วนข้อสอบ:** 12% (`4 / 30` ข้อ) | **เวลาอ่าน:** ~3 นาที

สำหรับนิสิตสาย CS/CPE การออกแบบระบบที่ปลอดภัยเริ่มจากการบังคับใช้หลัก **CIA Triad** และ **Non-Repudiation** ผ่านกลไกควบคุมสิทธิ์ (Access Control), สถาปัตยกรรม Zero Trust และการเข้ารหัสสมัยใหม่

---

## 1. ทฤษฎีหลักและมาตรฐาน (Core Theory & Standards)

- **การควบคุมสิทธิ์และ Least Privilege** ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline); [OWASP Authorization Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html)):
  - **RBAC (Role-Based)** กำหนดสิทธิ์ตามบทบาทหน้าที่; **ABAC (Attribute-Based)** ประเมินบริบทเพิ่มเติม เช่น อุปกรณ์และ IP ต้นทาง
  - **Separation of Duties (SoD)** แยกหน้าที่สำคัญออกจากกัน (เช่น ผู้เขียนโค้ด vs. ผู้อนุมัติ deploy) เพื่อลดความเสี่ยงทุจริต
  - **Zero Trust Architecture** ([NIST SP 800-207](https://csrc.nist.gov/pubs/sp/800/207/final)): ไม่เชื่อใจแค่เพราะอยู่ในเครือข่ายภายใน ต้องพิสูจน์ตัวตนและตรวจสิทธิ์ทุกคำขอ
- **ประเภทการควบคุม (Security Controls)** ([NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)):
  - *Preventive* (MFA, RBAC, TLS), *Detective* (SIEM logs, IDS), *Corrective* (แพตช์ระบบ, หมุนเวียนคีย์) และ *Deterrent* (ป้ายแจ้งเตือน)
- **การเข้ารหัสประยุกต์และ TLS** ([OWASP TLS Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)):
  - ใช้ **AES-GCM** เพื่อความลับและความถูกต้องแบบสมมาตร, **SHA-256** / **Argon2id** สำหรับแฮช, และ **TLS 1.3** คู่ใบรับรอง X.509 เพื่อป้องกันการดักฟัง

---

## 2. สัญญาณ Log และ KQL พื้นฐาน (Log Telemetry & KQL Indicators)

การเจาะระบบด้านตัวตนมักเห็นจากความพยายามล็อกอินซ้ำ ๆ หรือการยกระดับสิทธิ์ผิดปกติ:

```kql
source == "identity" and (action == "login_failed" or event_id == "4672")
```

- **จุดสังเกต:** `event_id == "4672"` (ได้รับสิทธิ์ Admin) บนบัญชีผู้ใช้ทั่วไป หรือ `login_failed` ถี่ ๆ ตามด้วย `login_success` จาก ASN ใหม่

---

## 3. การคัดแยกเหตุการณ์ (Alert Triage: TP vs. FP)

| True Positive (ภัยคุกคามจริง) | False Positive (กิจกรรมปกติ) |
|---|---|
| `login_failed` จำนวนมากแล้วตามด้วย `login_success` จากต่างประเทศ | ผู้ใช้พิมพ์รหัสผิด 2 ครั้งผ่าน IP ของ Campus VPN เดิม |
| มีการให้สิทธิ์ `4672` นอกเวลาและไม่มีใบงานอนุมัติ | บัญชีบริการ CI/CD หมุนเวียนสิทธิ์ตามใบงาน **`CHG-XXXX`** |

---

## 4. หลักการตอบสนองและแหล่งอ้างอิง

- **Containment:** เพิกถอน session token ที่ใช้งานอยู่และล็อกบัญชีเป้าหมายชั่วคราว
- **Eradication:** เปลี่ยนรหัสผ่าน/คีย์ที่รั่วไหล และถอนสิทธิ์ที่ถูกเพิ่มโดยไม่ได้รับอนุญาต
- **Recovery:** เปิดบัญชีคืนหลังยืนยันตัวตนด้วย MFA และเฝ้าระวัง auth logs ต่อเนื่อง
- แหล่งอ้างอิงเพิ่มเติม: [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
