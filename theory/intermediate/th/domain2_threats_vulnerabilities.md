# โดเมน 2: ภัยคุกคาม ช่องโหว่ และการโจมตีเว็บแอปพลิเคชัน (สรุป 3 นาที)

> **ระดับ Intermediate** | **สัดส่วนข้อสอบ:** 22% (`7 / 30` ข้อ) | **เวลาอ่าน:** ~3 นาที

การเข้าใจวิธีที่ผู้โจมตีใช้เจาะช่องโหว่ซอฟต์แวร์และหลอกลวงผู้ใช้ ช่วยให้นิสิตสาย CS/CPE ออกแบบระบบให้ปลอดภัยและคัดแยกแจ้งเตือนภัยคุกคามได้อย่างแม่นยำ

---

## 1. ทฤษฎีหลักและมาตรฐาน (Core Theory & Standards)

- **กลุ่มผู้โจมตีและ MITRE ATT&CK** ([MITRE ATT&CK®](https://attack.mitre.org/matrices/enterprise/); [ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)):
  - ผู้โจมตีมีตั้งแต่บอตเน็ตอัตโนมัติ อาชญากรไซเบอร์ ภัยคุกคามจากคนใน (Insider) ไปจนถึงกลุ่ม APT
  - จุดเริ่มต้นการโจมตี (Initial Access) ที่พบบ่อยคือ **Phishing** และการเจาะแอปพลิเคชันที่เปิดสู่สาธารณะ ตามด้วยการขโมยรหัสผ่านและเคลื่อนที่ข้ามเครื่อง
- **ช่องโหว่เว็บ OWASP Top 10** ([OWASP Top 10:2021](https://owasp.org/Top10/)):
  - **Broken Access Control (A01) & IDOR:** ขาดการตรวจสิทธิ์ฝั่งเซิร์ฟเวอร์ ทำให้แก้ ID เช่น `/api/orders/102` เพื่อดูข้อมูลคนอื่นได้
  - **Injection / SQLi (A03):** นำ input จากผู้ใช้ไปต่อสตริง SQL โดยตรง; ป้องกันด้วย Parameterized Queries ([OWASP SQLi Prevention](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html))
  - **XSS & CSRF:** การฝังสคริปต์อันตรายในเบราว์เซอร์หรือปลอมคำขอเปลี่ยนสถานะ; ป้องกันด้วย Output Encoding, CSP และ CSRF Tokens

---

## 2. สัญญาณ Log และ KQL พื้นฐาน (Log Telemetry & KQL Indicators)

การโจมตีเว็บและ brute-force มักทิ้งร่องรอยชัดเจนใน WAF/HTTP logs:

```kql
source == "waf" and (status_code == 500 or message contains "SQL" or message contains "<script>")
```

- **จุดสังเกต:** Payload ประเภท `UNION SELECT` / `' OR 1=1` ที่ได้ HTTP `200`/`500` หรือยอด `401` พุ่งสูงต่อ `/api/login`

---

## 3. การคัดแยกเหตุการณ์ (Alert Triage: TP vs. FP)

| True Positive (ภัยคุกคามจริง) | False Positive (กิจกรรมปกติ) |
|---|---|
| พบ SQLi payload จาก IP ภายนอกซ้ำ ๆ ตามด้วย HTTP `200` และข้อมูลรั่ว | เครื่องสแกนช่องโหว่ของทีมงานทดสอบระบบตามใบงาน **`CHG-XXXX`** |
| อีเมลฟิชชิงแนบลิงก์ดักรหัสผ่านที่มีพนักงานหลายคนกดลิงก์จริง | อีเมลจำลองฝึกซ้อมฟิชชิงที่ทีม Security ส่งทดสอบภายในองค์กร |

---

## 4. หลักการตอบสนองและแหล่งอ้างอิง

- **Containment:** บล็อก IP ผู้โจมตีที่ WAF/Edge และเพิกถอน session ที่เสี่ยง
- **Eradication:** แก้โค้ดจุดที่เสี่ยงด้วย Parameterized Queries และล้างข้อมูลที่ถูกฝังสคริปต์
- **Recovery:** Deploy โค้ดที่แก้แล้ว รัน automated security tests และติดตาม WAF logs
- แหล่งอ้างอิงเพิ่มเติม: [OWASP XSS Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html)
