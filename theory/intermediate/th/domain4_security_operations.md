# โดเมน 4: การคัดแยก Log ใน SIEM และการตอบสนองเหตุการณ์ (สรุป 3 นาที)

> **ระดับ Intermediate** | **สัดส่วนข้อสอบ:** 28% (`8 / 30` ข้อ) | **เวลาอ่าน:** ~3 นาที

งานปฏิบัติการความปลอดภัย (SecOps) คือการรวบรวม Log มาวิเคราะห์ คัดแยกแจ้งเตือนจริงออกจากสัญญาณรบกวน และรับมือตามวงจร **NIST SP 800-61 Incident Response**

---

## 1. ทฤษฎีหลักและมาตรฐาน (Core Theory & Standards)

- **การบันทึก Log และการคัดแยกใน SIEM** ([OWASP Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html); [MITRE ATT&CK®](https://attack.mitre.org/matrices/enterprise/)):
  - รวม Log จาก Identity, Firewall, EDR และแอปพลิเคชันไว้ที่เดียว โดยตั้งเวลา UTC ให้ตรงกันและบันทึก User ID, Source IP และผลลัพธ์คำขอ
  - ห้ามบันทึกรหัสผ่าน, API keys หรือ Session tokens ลงใน Log โดยเด็ดขาด
- **วงจรการตอบสนองเหตุการณ์ (IR Lifecycle)** ([NIST SP 800-61 Rev. 3](https://csrc.nist.gov/pubs/sp/800/61/r3/final)):
  - **Preparation → Detection & Analysis → Containment, Eradication & Recovery → Post-Incident Activity**
- **การจัดการตัวตนและช่องโหว่** ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)):
  - ผสานการสแกนช่องโหว่ต่อเนื่องเข้ากับการแพตช์ตามลำดับความสำคัญและการทบทวนสิทธิ์ IAM

---

## 2. สัญญาณ Log และ KQL พื้นฐาน (Log Telemetry & KQL Indicators)

นักวิเคราะห์ SOC ใช้ KQL กรองเหตุการณ์จาก EDR และการเชื่อมต่อขาออกที่ผิดปกติ:

```kql
source == "edr" and (severity in ("high", "critical") or process_name in ("powershell.exe", "curl"))
```

- **จุดสังเกต:** การรัน PowerShell แบบเข้ารหัส (`-enc`), โปรเซสเว็บเรียก `curl`/`wget` ออกภายนอก, หรือการปิดบริการเก็บ Log

---

## 3. การคัดแยกเหตุการณ์ (Alert Triage: TP vs. FP)

| True Positive (ภัยคุกคามจริง) | False Positive (กิจกรรมปกติ) |
|---|---|
| โปรเซส `node` หรือ `apache` เรียก `/bin/sh` แล้วยิง `curl` ออก IP แปลก | สคริปต์ตรวจสุขภาพระบบ (Health check) ที่ตรงกับใบงาน **`CHG-XXXX`** |
| มีความพยายาม SSH ล้มเหลวหลายครั้งแล้วตามด้วย root shell ตอนตี 3 UTC | ผู้ดูแลระบบล็อกอินซ่อมบำรุงผ่าน Jump Host ที่ได้รับอนุญาตในรอบเวลา |

---

## 4. หลักการตอบสนองและแหล่งอ้างอิง

- **Containment:** แยกเครื่องที่ติดเชื้อออกจากเครือข่าย (Host isolation) และบล็อก IP/โดเมน C2
- **Eradication:** หยุดโปรเซสอันตราย ลบกลไกฝังตัว (cron/scheduled tasks) และแพตช์ช่องโหว่ต้นเหตุ
- **Recovery:** กู้คืนระบบจาก Snapshot ที่สะอาดและเฝ้าระวัง SIEM ต่อเนื่อง
- แหล่งอ้างอิงเพิ่มเติม: [NIST NICE Framework](https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center)
