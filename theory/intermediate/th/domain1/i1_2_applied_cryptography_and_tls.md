# i1.2 การเข้ารหัสประยุกต์: Hashing, AES/RSA และ TLS/PKI

## 1. ทฤษฎีเชิงเทคนิค (Core Technical Theory)

การเลือกใช้อัลกอริทึมเข้ารหัสให้ถูกงานช่วยป้องกันทั้งข้อมูลรั่วไหลและการปลอมแปลง ([OWASP Cryptographic Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)):

- **Symmetric Encryption (AES-256-GCM):** ใช้คีย์ลับร่วมกัน 1 ตัวสำหรับการเข้ารหัสและยืนยันความถูกต้อง (AEAD) เหมาะกับการเข้ารหัสข้อมูลขนาดใหญ่ ดิสก์ และฟิลด์ในฐานข้อมูล
- **Asymmetric Cryptography (RSA / ECC) & PKI:** ใช้คู่กุญแจ Public/Private สำหรับแลกเปลี่ยนคีย์และสร้างลายเซ็นดิจิทัล โดยมี Certificate Authority (CA) ออกใบรับรอง X.509 เพื่อยืนยันตัวตนโดเมน
- **Hashing vs. Password Hashing:**
  - **SHA-256 / SHA-3:** คำนวณเร็ว ใช้ตรวจความถูกต้องของไฟล์หรือลายเซ็น webhook
  - **Argon2id / bcrypt:** ออกแบบให้คำนวณช้าและใส่ salt เพื่อเก็บรหัสผ่านผู้ใช้ ป้องกัน brute-force
- **Transport Layer Security (TLS 1.3)** ([OWASP TLS Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)): ป้องกันข้อมูลระหว่างส่งผ่านเครือข่ายด้วย Forward Secrecy และปิดการใช้งานโปรโตคอลเก่าที่อ่อนแอ (TLS 1.0/1.1)

## 2. การป้องกันและคัดแยกในทางปฏิบัติ (Practical Defense & Triage)

- ห้ามเก็บรหัสผ่านด้วย SHA-256 เปล่า ๆ หรือการเข้ารหัสที่ถอดกลับได้ ให้ใช้ `Argon2id` หรือ `bcrypt` เสมอ
- ใน SIEM/Proxy logs ให้เฝ้าระวังการบังคับลดเวอร์ชัน TLS (downgrade), ใบรับรองหมดอายุ หรือการติดตั้ง Root CA แปลกปลอมบนเครื่องผู้ใช้

## 3. แหล่งอ้างอิง (References)

- [OWASP Cryptographic Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)
- [OWASP Transport Layer Security (TLS) Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)
- [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
