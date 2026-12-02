# i1.1 หลักการความปลอดภัย โมเดลควบคุมสิทธิ์ และ Zero Trust

## 1. ทฤษฎีเชิงเทคนิค (Core Technical Theory)

ในการพัฒนาซอฟต์แวร์และระบบเครือข่าย **Authentication** (การพิสูจน์ตัวตน) ต้องแยกขาดจาก **Authorization** (การตรวจสิทธิ์การเข้าถึง) อย่างชัดเจน ([OWASP Authorization Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html))

- **Least Privilege & Default Deny:** ผู้ใช้, API service, และ container ควรเริ่มต้นด้วยสิทธิ์เป็นศูนย์ และได้รับเฉพาะสิทธิ์ที่จำเป็นต่อการทำงานเท่านั้น
- **โมเดลควบคุมสิทธิ์ (Access Control Models):**
  - **DAC (Discretionary):** เจ้าของไฟล์กำหนดสิทธิ์เอง (เช่น `chmod` บน Linux)
  - **RBAC (Role-Based):** ผูกสิทธิ์กับบทบาท (`learner`, `specialist`, `admin`) จัดการง่ายในระดับองค์กร
  - **ABAC (Attribute-Based):** ตัดสินสิทธิ์จากเงื่อนไขแบบไดนามิก (เวลา, ใบรับรองอุปกรณ์, IP ต้นทาง)
- **Zero Trust Architecture** ([NIST SP 800-207](https://csrc.nist.gov/pubs/sp/800/207/final)): ยกเลิกความเชื่อใจอัตโนมัติเพียงเพราะอยู่ในวง LAN หรือ VPN เดียวกัน ทุกคำขอต้องผ่านการตรวจ JWT claims และสถานะสิทธิ์ที่ฝั่งเซิร์ฟเวอร์เสมอ

## 2. การป้องกันและคัดแยกในทางปฏิบัติ (Practical Defense & Triage)

- ตรวจสิทธิ์ฝั่งเซิร์ฟเวอร์ทุก endpoint ห้ามอาศัยการซ่อนปุ่มบน Frontend เพียงอย่างเดียว (ป้องกัน IDOR และการยกระดับสิทธิ์)
- เฝ้าระวังยอด `403 Forbidden` ที่พุ่งสูงหรือการเปลี่ยน role ผิดปกติใน SIEM เพื่อจับสัญญาณการเจาะระบบตั้งแต่เนิ่น ๆ

## 3. แหล่งอ้างอิง (References)

- [NIST SP 800-207 — Zero Trust Architecture](https://csrc.nist.gov/pubs/sp/800/207/final)
- [OWASP Authorization Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html)
- [ISC2 CC Official Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)
