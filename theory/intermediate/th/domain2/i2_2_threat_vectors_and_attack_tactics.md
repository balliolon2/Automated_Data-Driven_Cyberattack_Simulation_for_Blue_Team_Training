# i2.2 ช่องทางภัยคุกคาม การโจมตีรหัสผ่าน และยุทธวิธี ATT&CK

## 1. ทฤษฎีเชิงเทคนิค (Core Technical Theory)

**MITRE ATT&CK® Enterprise Matrix** จัดหมวดหมู่พฤติกรรมผู้โจมตีเป็น Tactic (เป้าหมาย) และ Technique (วิธีการ) ([MITRE ATT&CK®](https://attack.mitre.org/matrices/enterprise/)):

- **Initial Access & Execution:** การส่งฟิชชิง การรันสคริปต์อันตราย หรือการเจาะบริการที่เปิดออกอินเทอร์เน็ตและไม่ได้แพตช์
- **Credential Access:**
  - **Brute Force / Password Spraying:** ลองรหัสผ่านยอดนิยมกับหลายบัญชีพร้อมกันเพื่อเลี่ยงการล็อกบัญชีรายตัว ([OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html))
  - **Credential Stuffing:** นำคู่ชื่อผู้ใช้และรหัสผ่านที่รั่วไหลจากเว็บอื่นมาลองล็อกอินอัตโนมัติ
- **Session Hijacking:** ขโมย Session Cookie หรือ JWT เมื่อคุกกี้ขาด flag `HttpOnly`, `Secure` หรือมีอายุยาวเกินไป ([OWASP Session Management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html))

## 2. การป้องกันและคัดแยกในทางปฏิบัติ (Practical Defense & Triage)

- ใช้ Rate Limiting, การหน่วงเวลาล็อกอิน, และ MFA เพื่อหยุด Password Spraying และ Credential Stuffing
- เชื่อมโยง log `login_failed` จาก IP เดียวไปยังหลายบัญชี (Spraying) เทียบกับผู้ใช้คนเดียวพิมพ์รหัสผิด

## 3. แหล่งอ้างอิง (References)

- [MITRE ATT&CK® Enterprise Matrix](https://attack.mitre.org/matrices/enterprise/)
- [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [OWASP Session Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)
