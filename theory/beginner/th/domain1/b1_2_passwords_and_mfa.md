# b1.2 รหัสผ่านที่แข็งแรง Passkeys และการยืนยันตัวตนหลายขั้นตอน (MFA)

## 1. อธิบายแนวคิดหลัก (Concept Explained)

รหัสผ่านสั้น ๆ ที่เดาง่ายอย่าง `123456` หรือวันเกิด ถูกโปรแกรมสุ่มเดาได้ภายในไม่กี่วินาที รหัสผ่านที่ดีควร **ยาว** (12 ตัวอักษรขึ้นไป), **เป็นกลุ่มคำที่จำง่ายแต่เดายาก** (Passphrase เช่น `Mango-Bicycle-River-72!`), และ **ไม่ซ้ำกันในแต่ละเว็บ** ([CISA: Use Strong Passwords](https://www.cisa.gov/secure-our-world/use-strong-passwords))

แต่บางครั้งเว็บไซต์อาจทำข้อมูลรหัสผ่านรั่วไหลได้ **MFA (Multi-Factor Authentication)** จึงช่วยป้องกันโดยบังคับให้ยืนยันตัวตนอย่างน้อย 2 อย่าง ([CISA: Turn On MFA](https://www.cisa.gov/secure-our-world/turn-mfa)):
- สิ่งที่ **รู้** (รหัสผ่าน)
- สิ่งที่ **มี** (แอป Authenticator, คีย์ฮาร์ดแวร์ หรือ SMS OTP)
- สิ่งที่ **เป็น** (ลายนิ้วมือ หรือสแกนใบหน้า)

ส่วน **Passkeys** เป็นวิธีใหม่ที่ปลอดภัยยิ่งขึ้น ใช้การสแกนนิ้ว/ใบหน้าบนเครื่องแทนรหัสผ่าน และไม่หลงกลเว็บปลอม

## 2. การนำไปใช้ในชีวิตจริง (Real-Life Practice)

- เปิดใช้งาน MFA ให้กับ **อีเมลหลัก**, **แอปธนาคาร**, และ **โซเชียลมีเดีย** เป็นอันดับแรก
- เลือกใช้ **แอป Authenticator** หรือ **Passkey** แทน SMS OTP เมื่อแอปนั้นรองรับ
- ห้ามกด "อนุมัติ" แจ้งเตือนล็อกอินเด็ดขาดหากคุณไม่ได้กำลังกดเข้าสู่ระบบด้วยตัวเองในขณะนั้น

## 3. แหล่งอ้างอิง (References)

- [CISA Secure Our World — Use Strong Passwords](https://www.cisa.gov/secure-our-world/use-strong-passwords)
- [CISA Secure Our World — Turn On Multifactor Authentication](https://www.cisa.gov/secure-our-world/turn-mfa)
