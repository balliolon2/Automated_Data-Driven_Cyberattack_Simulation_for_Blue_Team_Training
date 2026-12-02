# i2.1 ช่องโหว่เว็บแอปพลิเคชัน (OWASP Top 10: SQLi, XSS, CSRF, IDOR)

## 1. ทฤษฎีเชิงเทคนิค (Core Technical Theory)

เว็บแอปพลิเคชันมักเกิดช่องโหว่ที่จุดรับ input และการตรวจสอบสิทธิ์ ([OWASP Top 10:2021](https://owasp.org/Top10/)):

- **SQL Injection (SQLi):** เกิดจากการนำ input จากผู้ใช้มาต่อเป็นคำสั่ง SQL จนเปลี่ยนโครงสร้างคิวรีได้ (`' OR '1'='1`) การป้องกัน: ใช้ **Parameterized Queries / Prepared Statements** เสมอ ([OWASP SQLi Prevention](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html))
- **Cross-Site Scripting (XSS):** สคริปต์ JavaScript อันตรายที่ถูกฝังและรันบนเบราว์เซอร์ของผู้ใช้อื่น เพื่อขโมยคุกกี้หรือโทเคน การป้องกัน: **Output Encoding** ตามบริบท และ **Content-Security-Policy (CSP)** ([OWASP XSS Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html))
- **Cross-Site Request Forgery (CSRF):** หลอกให้เบราว์เซอร์ของผู้ใช้ที่ล็อกอินอยู่ส่งคำขอเปลี่ยนข้อมูลโดยไม่ตั้งใจ การป้องกัน: **SameSite cookies** และ **anti-CSRF tokens** ([OWASP CSRF Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html))
- **IDOR:** การเข้าถึงข้อมูลผู้อื่นโดยแก้ค่า ID ใน URL/API; ป้องกันด้วยการตรวจความเป็นเจ้าของฝั่งเซิร์ฟเวอร์ทุกครั้ง

## 2. การป้องกันและคัดแยกในทางปฏิบัติ (Practical Defense & Triage)

- ตรวจสอบพารามิเตอร์ HTTP, `Referer`/`Origin` headers และยอด HTTP `500` ผิดปกติใน WAF/API logs เพื่อแยกการเจาะระบบจริงออกจากคำขอที่ผิดพลาดทั่วไป

## 3. แหล่งอ้างอิง (References)

- [OWASP Top 10:2021](https://owasp.org/Top10/)
- [OWASP SQL Injection Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html)
- [OWASP Cross-Site Scripting Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html)
- [OWASP CSRF Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)
