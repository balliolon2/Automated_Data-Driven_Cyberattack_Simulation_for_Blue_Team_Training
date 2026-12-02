# โดเมน 3: สถาปัตยกรรมเครือข่าย คลาวด์ และการปกป้องข้อมูล (สรุป 3 นาที)

> **ระดับ Intermediate** | **สัดส่วนข้อสอบ:** 18% (`5 / 30` ข้อ) | **เวลาอ่าน:** ~3 นาที

การออกแบบสถาปัตยกรรมที่ปลอดภัยช่วยจำกัดความเสียหายเมื่อระบบถูกเจาะ ผ่านหลัก **Defense in Depth**, **การแบ่งส่วนเครือข่าย (Segmentation)**, **Cloud IAM** และความพร้อมในการกู้คืนข้อมูล

---

## 1. ทฤษฎีหลักและมาตรฐาน (Core Theory & Standards)

- **การแบ่งส่วนเครือข่ายและไฟร์วอลล์** ([ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline); [NIST SP 800-207](https://csrc.nist.gov/pubs/sp/800/207/final)):
  - แยกเซิร์ฟเวอร์ที่เปิดรับอินเทอร์เน็ตไว้ในโซน **DMZ** และเก็บฐานข้อมูลไว้ใน private subnet ที่เข้าถึงจากภายนอกโดยตรงไม่ได้
  - ใช้ **Stateful Firewall** และ **Zero Trust Micro-segmentation** เพื่อไม่ให้เครื่องเว็บที่ถูกเจาะวิ่งตรงไปยังฐานข้อมูลได้
- **ความรับผิดชอบร่วมบนคลาวด์ (Shared Responsibility):**
  - ผู้ให้บริการคลาวด์ดูแลอาคาร ศูนย์ข้อมูล และ Hypervisor; ผู้ใช้งานต้องดูแล **IAM policies, แพตช์ OS, สิทธิ์พื้นที่เก็บข้อมูล (Storage ACL), และข้อมูลแอปพลิเคชัน**
- **การปกป้องข้อมูลและความยืดหยุ่น (Resilience)** ([OWASP Cryptographic Storage](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)):
  - เข้ารหัสข้อมูลทั้ง **at rest** (AES-256) และ **in transit** (TLS 1.3) พร้อมกำหนดค่า **RPO** (ข้อมูลที่ยอมให้หายได้) และ **RTO** (เวลาหยุดชะงักสูงสุด)

---

## 2. สัญญาณ Log และ KQL พื้นฐาน (Log Telemetry & KQL Indicators)

การสแกนหรือพยายามข้ามเครือข่ายมักเห็นจาก firewall deny logs หรือการแก้สิทธิ์คลาวด์:

```kql
source == "firewall" and action == "deny" and dst_port in (5432, 3306, 22)
```

- **จุดสังเกต:** เครื่องเว็บภายในพยายามเชื่อมต่อไปพอร์ต DB (`5432`/`3306`) หรือ SSH (`22`) ข้ามโซน หรือมีการเปิดสิทธิ์คลาวด์บัคเก็ตเป็นสาธารณะ

---

## 3. การคัดแยกเหตุการณ์ (Alert Triage: TP vs. FP)

| True Positive (ภัยคุกคามจริง) | False Positive (กิจกรรมปกติ) |
|---|---|
| เครื่อง Web tier สแกนพอร์ต `5432` ในวง subnet ฐานข้อมูลผิดปกติ | งาน Deploy ที่รัน DB migration ตามใบงาน **`CHG-XXXX`** |
| มีการเปลี่ยนนโยบาย Cloud bucket เป็น public-read จาก IAM key แปลก | การซิงค์ Backup ตามรอบเวลาผ่าน private VPC endpoint ที่อนุมัติแล้ว |

---

## 4. หลักการตอบสนองและแหล่งอ้างอิง

- **Containment:** ปรับกฎ Firewall/Security Group เพื่อตัดการเชื่อมต่อที่ผิดปกติและเพิกถอนคีย์ที่รั่วไหล
- **Eradication:** ปิดพอร์ตหรือ public ACL ที่เปิดพลาด และลบเส้นทางเข้าถึงข้ามโซนที่ไม่ได้รับอนุญาต
- **Recovery:** ทดสอบกฎ Network Segmentation และกู้คืน Snapshot ให้ทันตามเป้า RTO/RPO
- แหล่งอ้างอิงเพิ่มเติม: [NIST SP 800-53 Rev. 5](https://csrc.nist.gov/pubs/sp/800/53/r5/final)
