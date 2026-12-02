# i3.2 การปกป้องข้อมูล การเข้ารหัสจัดเก็บ และความพร้อมกู้คืน (RPO/RTO)

## 1. ทฤษฎีเชิงเทคนิค (Core Technical Theory)

การปกป้องข้อมูลต้องเลือกมาตรการให้เหมาะกับ **สถานะของข้อมูล** (At Rest, In Transit, In Use) และเตรียมพร้อมรับเหตุขัดข้อง ([OWASP Cryptographic Storage](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)):

- **Data at Rest & Key Management:** เข้ารหัสฐานข้อมูลและไฟล์สำรองด้วย AES-256 เก็บคีย์ไว้ใน KMS/HSM แยกจากตัวข้อมูล และห้าม hardcode คีย์ในซอร์สโค้ด
- **Data Classification & DLP:** จัดชั้นความลับของข้อมูล (`Public`, `Internal`, `Confidential`, `Restricted`) เพื่อควบคุมสิทธิ์การเข้าถึงและป้องกันข้อมูลรั่วไหล (DLP)
- **ตัวชี้วัดการกู้คืน (RPO & RTO)** ([NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)):
  - **RPO (Recovery Point Objective):** ปริมาณข้อมูลที่ยอมให้สูญหายได้สูงสุด (เช่น 15 นาที → ต้องทำ snapshot ถี่)
  - **RTO (Recovery Time Objective):** ระยะเวลาหยุดชะงักสูงสุดที่ยอมรับได้ก่อนระบบกลับมาทำงาน

## 2. การป้องกันและคัดแยกในทางปฏิบัติ (Practical Defense & Triage)

- ใช้ Backup แบบแก้ไขไม่ได้ (Immutable) และแยกเครือข่าย เพื่อป้องกันแรนซัมแวร์ทำลายจุดกู้คืน
- ตั้งแจ้งเตือนเมื่อมีการ export ข้อมูลขนาดใหญ่ผิดปกติ หรือพบ secret/key หลุดในซอร์สโค้ด

## 3. แหล่งอ้างอิง (References)

- [OWASP Cryptographic Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)
- [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
