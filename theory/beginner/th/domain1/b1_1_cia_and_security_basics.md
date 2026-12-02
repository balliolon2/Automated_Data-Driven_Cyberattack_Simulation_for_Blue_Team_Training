# b1.1 พื้นฐานความปลอดภัยและหลัก 3 ประการ (CIA Triad)

## 1. อธิบายแนวคิดหลัก (Concept Explained)

ความปลอดภัยทางไซเบอร์มีเป้าหมายเพื่อปกป้องข้อมูล 3 ด้าน ซึ่งเรียกว่า **CIA Triad** ([NIST Cybersecurity Basics](https://www.nist.gov/itl/smallbusinesscyber/cybersecurity-basics)):

- **Confidentiality (ความลับ):** มีเฉพาะคนที่ได้รับอนุญาตเท่านั้นที่ดูข้อมูลได้ เหมือนการใส่จดหมายในซองปิดผนึกแทนการเขียนบนโปสการ์ด
- **Integrity (ความถูกต้อง):** ข้อมูลไม่ถูกแอบแก้ไขระหว่างทาง เหมือนซีลกันเปิดบนขวดยา—ถ้ามีคนแกะจะรู้ได้ทันที
- **Availability (ความพร้อมใช้งาน):** อุปกรณ์และไฟล์พร้อมใช้งานเสมอเมื่อต้องการ หากเครื่องติดไวรัสเรียกค่าไถ่จนเปิดไฟล์งานส่งครูไม่ได้ แปลว่าด้านนี้เสียหาย

นอกจากนี้ยังมีหลัก **Least Privilege** คือให้สิทธิ์เท่าที่จำเป็น เช่น แอปไฟฉายไม่ควรขอสิทธิ์เข้าถึงรายชื่อผู้ติดต่อในเครื่อง

## 2. การนำไปใช้ในชีวิตจริง (Real-Life Practice)

- ตรวจสอบสิทธิ์ (Permissions) ของแอปในมือถือ ปิดสิทธิ์กล้อง ไมโครโฟน หรือรายชื่อผู้ติดต่อสำหรับแอปที่ไม่จำเป็น
- ตั้งรหัสล็อกหน้าจอหรือสแกนนิ้วเสมอ เพื่อไม่ให้คนอื่นแอบเปิดอ่านแชทเมื่อวางเครื่องทิ้งไว้ (Confidentiality)
- สำรองไฟล์งานสำคัญไว้บนคลาวด์หรือแฟลชไดรฟ์ เผื่อเครื่องเสียกระทันหัน (Availability)

## 3. แหล่งอ้างอิง (References)

- [NIST Small Business Cybersecurity Corner — Cybersecurity Basics](https://www.nist.gov/itl/smallbusinesscyber/cybersecurity-basics)
- [CISA Cyber Essentials](https://www.cisa.gov/resources-tools/resources/cyber-essentials)
