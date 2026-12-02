# i4.1 การคัดแยก Log ใน SIEM การกรองด้วย KQL และการยืนยันแจ้งเตือน

## 1. ทฤษฎีเชิงเทคนิค (Core Technical Theory)

การคัดแยกเหตุการณ์ใน **SIEM** ที่มีประสิทธิภาพต้องอาศัย Log ที่มีโครงสร้างชัดเจนและการกรองอย่างเป็นระบบ ([OWASP Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html)):

- **หลักการเก็บ Log ที่ดี:** บันทึกทั้งการล็อกอินสำเร็จ/ล้มเหลว การเปลี่ยนสิทธิ์ การปฏิเสธ input ผิดปกติ และการเชื่อมต่อขาออก พร้อมเวลา UTC และ Correlation ID
- **รูปแบบการสืบค้นด้วย KQL:** กรองจาก `source`, `host`, `src_ip` หรือ `user` แล้วไล่ดูเหตุการณ์ *ก่อนหน้า* และ *ถัดจาก* แจ้งเตือนเพื่อเห็นภาพรวมทั้งห่วงโซ่
- **การเชื่อมโยงบริบท (TP vs. FP):** ความรุนแรงระดับ High/Warning อย่างเดียวยังไม่ยืนยันว่าเป็นการโจมตี ต้องตรวจหา Benign Context Log เช่น ใบงาน `CHG-`, IP เครื่องสแกนที่ได้รับอนุญาต หรือประกาศเดินทางของ HR ก่อนสั่งกักกันเครื่อง ([NIST SP 800-61 Rev. 3](https://csrc.nist.gov/pubs/sp/800/61/r3/final))

## 2. การป้องกันและคัดแยกในทางปฏิบัติ (Practical Defense & Triage)

- เขียน KQL เจาะจงตาม entity (`host == "api-prod-01"` หรือ `src_ip == "203.0.113.45"`) แทนการเลือกเฉพาะแถวที่ขึ้นระดับ High
- ส่ง Log ออกไปเก็บที่ SIEM กลางแบบแก้ไขย้อนหลังไม่ได้ เพื่อไม่ให้ผู้โจมตีลบหลักฐานบนเครื่องเป้าหมาย

## 3. แหล่งอ้างอิง (References)

- [OWASP Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html)
- [NIST SP 800-61 Rev. 3 — Incident Response Recommendations](https://csrc.nist.gov/pubs/sp/800/61/r3/final)
- [MITRE ATT&CK® Enterprise Matrix](https://attack.mitre.org/matrices/enterprise/)
