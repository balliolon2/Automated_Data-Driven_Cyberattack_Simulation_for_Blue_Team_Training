# i5.2 ธรรมาภิบาล นโยบายความปลอดภัย การปฏิบัติตามกฎเกณฑ์ และความเสี่ยงคู่ค้า

## 1. ทฤษฎีเชิงเทคนิค (Core Technical Theory)

**ธรรมาภิบาลความปลอดภัย (Security Governance)** เชื่อมโยงการปฏิบัติงานด้านเทคนิคเข้ากับเป้าหมายองค์กร ข้อกำหนดกฎหมาย และความรับผิดชอบของคู่ค้า ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline); [NIST NICE Framework](https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center)):

- **ลำดับชั้นของเอกสารนโยบาย:**
  - **Policies:** กฎเกณฑ์ระดับสูงที่ผู้บริหารอนุมัติ (เช่น นโยบายการใช้งานที่เหมาะสม, การคุ้มครองข้อมูล)
  - **Standards:** ข้อกำหนดเทคนิคที่วัดผลได้ (เช่น รหัสผ่านขั้นต่ำ 12 ตัว, เข้ารหัส AES-256)
  - **Guidelines & Procedures:** แนวทางแนะนำและขั้นตอนปฏิบัติงานทีละขั้น
- **การปฏิบัติตามกฎเกณฑ์ (Compliance):** มาตรฐานและกฎหมายอย่าง **PDPA**, **GDPR**, **ISO/IEC 27001**, และ **PCI-DSS** กำหนดให้เก็บข้อมูลเท่าที่จำเป็น มี Log ตรวจสอบได้ และแจ้งเหตุข้อมูลรั่วไหลตามเวลา
- **ความเสี่ยงจากบุคคลที่สาม (Third-Party Risk):** ไลบรารีภายนอก, Cloud API และผู้รับเหมาล้วนเป็นส่วนหนึ่งของ Attack Surface—ต้องจำกัดสิทธิ์ API เท่าที่จำเป็นและมี SLA แจ้งเหตุ

## 2. การป้องกันและคัดแยกในทางปฏิบัติ (Practical Defense & Triage)

- บังคับใช้นโยบายผ่าน CI/CD (สแกน secret, ตรวจไลบรารี, ป้องกันการ push ตรงเข้า `main`) แทนการตรวจด้วยมืออย่างเดียว
- ทบทวน OAuth/API tokens ของบุคคลที่สามเป็นประจำและเพิกถอนตัวที่ไม่ได้ใช้งาน

## 3. แหล่งอ้างอิง (References)

- [ISC2 CC Official Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)
- [NIST NICE Cybersecurity Workforce Framework](https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center)
- [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
