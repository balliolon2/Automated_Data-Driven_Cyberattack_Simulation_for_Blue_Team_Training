# i4.2 วงจรการตอบสนองเหตุการณ์ (NIST SP 800-61) และหลักการกักกันภัย

## 1. ทฤษฎีเชิงเทคนิค (Core Technical Theory)

มาตรฐาน **NIST SP 800-61** กำหนดขั้นตอนรับมือเหตุการณ์ภัยคุกคามอย่างเป็นระบบโดยไม่กระทบธุรกิจเกินจำเป็น ([NIST SP 800-61 Rev. 3](https://csrc.nist.gov/pubs/sp/800/61/r3/final); [ISC2 CC Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)):

1. **Preparation:** เตรียม Playbook, ระบบ SIEM/EDR, รายชื่อผู้ประสานงาน และทดสอบ Backup ไว้ล่วงหน้า
2. **Detection & Analysis:** คัดแยกแจ้งเตือน เก็บหลักฐาน Log ประเมินขอบเขตเครื่อง/บัญชีที่กระทบ และจำแนก True Positive vs. False Positive
3. **Containment, Eradication & Recovery:**
   - **Containment** หยุดการลุกลาม (ตัดเครือข่ายเครื่องเป้าหมาย เพิกถอน token บล็อก C2)
   - **Eradication** กำจัดต้นตอ (ลบกลไกฝังตัว หมุนเวียนคีย์ แพตช์ช่องโหว่)
   - **Recovery** คืนค่าระบบที่ปลอดภัยและเฝ้าระวังต่อเนื่อง
4. **Post-Incident Activity:** สรุปบทเรียนและปรับจูนกฎตรวจจับให้แม่นยำขึ้น

## 2. การป้องกันและคัดแยกในทางปฏิบัติ (Practical Defense & Triage)

- ห้ามใช้มาตรการรุนแรง (เช่น ล้างเครื่อง Production หรือระงับทุกบัญชี) กับเหตุการณ์ False Positive—ต้องตรวจบริบทให้แน่ใจก่อน
- เก็บรักษา Log และหลักฐานให้ครบถ้วนก่อนทำการ re-image เครื่องที่ถูกโจมตี

## 3. แหล่งอ้างอิง (References)

- [NIST SP 800-61 Rev. 3 — Incident Response Recommendations](https://csrc.nist.gov/pubs/sp/800/61/r3/final)
- [ISC2 CC Official Exam Outline](https://www.isc2.org/certifications/cc/cc-certification-exam-outline)
- [NIST NICE Cybersecurity Workforce Framework](https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center)
