# i3.1 การแบ่งส่วนเครือข่าย ไฟร์วอลล์ DMZ และความรับผิดชอบร่วมบนคลาวด์

## 1. ทฤษฎีเชิงเทคนิค (Core Technical Theory)

**Defense in Depth** คือการวางชั้นป้องกันหลายชั้นระหว่างผู้โจมตีกับข้อมูลสำคัญ ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline); [NIST SP 800-207](https://csrc.nist.gov/pubs/sp/800/207/final)):

- **DMZ & Private Subnets:** วาง Reverse Proxy หรือ Web Server ที่ต้องออกอินเทอร์เน็ตไว้ในโซน DMZ และแยกฐานข้อมูลไว้ในวง Subnet ภายในที่ไม่มี Public IP
- **Firewalls & Micro-segmentation:** Stateful Firewall ตรวจสถานะการเชื่อมต่อและเปิดเฉพาะพอร์ตที่จำเป็นจริง ๆ (`443` เข้า Proxy, `5432` เฉพาะจาก App tier ไปยัง DB)
- **Cloud Shared Responsibility Model:** ไม่ว่าจะใช้ IaaS/PaaS/SaaS ผู้ให้บริการดูแลโครงสร้างพื้นฐานทางกายภาพ ส่วนองค์กรผู้ใช้ยังต้องรับผิดชอบ **การตั้งค่า IAM, กฎ Network Security Group, คีย์เข้ารหัส และการจำแนกชั้นข้อมูล** ([NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final))

## 2. การป้องกันและคัดแยกในทางปฏิบัติ (Practical Defense & Triage)

- ห้ามเปิดพอร์ตฐานข้อมูล (`5432`, `3306`, `27017`) หรือพอร์ตจัดการเครื่อง (`22`, `3389`) สู่ `0.0.0.0/0` โดยเด็ดขาด
- ตรวจสอบ event `firewall deny` หรือการแก้ Security Group กับใบงานเปลี่ยนแปลง (`CHG-`) ก่อนสรุปเป็นเหตุโจมตี

## 3. แหล่งอ้างอิง (References)

- [ISC2 CC Official Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)
- [NIST SP 800-207 — Zero Trust Architecture](https://csrc.nist.gov/pubs/sp/800/207/final)
- [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
