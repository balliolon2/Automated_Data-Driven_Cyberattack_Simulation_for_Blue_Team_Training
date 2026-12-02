import { normalizeLocale } from "../i18n/format.ts";
import type { Locale } from "../i18n/types.ts";

export interface InlineGlossaryTerm {
  id: string;
  label: string;
  en: string;
  th: string;
}

export const BEGINNER_INLINE_GLOSSARY: InlineGlossaryTerm[] = [
  {
    id: "phishing",
    label: "Phishing",
    en: "A trick email, SMS, or fake login page designed to steal your password or get you to run malware.",
    th: "อีเมล ข้อความ หรือหน้าเว็บล็อกอินปลอมที่หลอกให้คุณกรอกรหัสผ่านหรือเปิดไฟล์อันตราย",
  },
  {
    id: "mfa",
    label: "MFA",
    en: "Multi-Factor Authentication: an extra verification step (like an app code) beyond just your password.",
    th: "การยืนยันตัวตนหลายขั้นตอน (เช่น รหัสจากแอป) เพิ่มความปลอดภัยนอกเหนือจากรหัสผ่าน",
  },
  {
    id: "2fa",
    label: "2FA",
    en: "Two-Factor Authentication: requiring two proofs of identity (e.g., password + phone code) to sign in.",
    th: "การยืนยันตัวตนสองชั้น เช่น รหัสผ่านคู่กับรหัสจากโทรศัพท์",
  },
  {
    id: "siem",
    label: "SIEM",
    en: "A central dashboard that collects security logs from computers, networks, and logins into one timeline.",
    th: "ระบบรวบรวมบันทึกเหตุการณ์ความปลอดภัย (Log) จากทุกอุปกรณ์มาไว้ในหน้าจอเดียว",
  },
  {
    id: "malware",
    label: "Malware",
    en: "Harmful software (like viruses or trojans) built to steal data, spy, or damage a device.",
    th: "ซอฟต์แวร์อันตราย (เช่น ไวรัสหรือโทรจัน) ที่สร้างขึ้นเพื่อขโมยข้อมูลหรือทำลายระบบ",
  },
  {
    id: "trojan",
    label: "Trojan",
    en: "Malware disguised as a useful or free program (such as a fake PDF tool or game installer).",
    th: "มัลแวร์ที่ปลอมตัวเป็นโปรแกรมทั่วไปหรือโปรแกรมแจกฟรีเพื่อหลอกให้ติดตั้ง",
  },
  {
    id: "ransomware",
    label: "Ransomware",
    en: "Malware that locks or encrypts your files and demands payment to unlock them.",
    th: "มัลแวร์เรียกค่าไถ่ที่เข้ารหัสไฟล์บนเครื่องแล้วขู่เรียกเงินเพื่อแลกกับการปลดล็อก",
  },
  {
    id: "firewall",
    label: "Firewall",
    en: "A network security barrier that blocks unauthorized connections and allows only safe traffic.",
    th: "กำแพงป้องกันเครือข่ายที่คอยบล็อกการเชื่อมต่อที่ไม่ได้รับอนุญาต",
  },
  {
    id: "vpn",
    label: "VPN",
    en: "Virtual Private Network: creates an encrypted tunnel so others on public Wi-Fi cannot snoop on your traffic.",
    th: "เครือข่ายส่วนตัวเสมือนที่เข้ารหัสข้อมูล ช่วยป้องกันการดักฟังเมื่อใช้ Wi-Fi สาธารณะ",
  },
  {
    id: "https",
    label: "HTTPS",
    en: "Encrypted web connection (padlock icon) that protects passwords and data between your browser and a site.",
    th: "การเชื่อมต่อเว็บไซต์แบบเข้ารหัส ช่วยปกป้องรหัสผ่านและข้อมูลระหว่างเบราว์เซอร์กับเว็บ",
  },
  {
    id: "pdpa",
    label: "PDPA",
    en: "Thailand's Personal Data Protection Act: rules requiring organizations to keep personal data private and secure.",
    th: "พ.ร.บ. คุ้มครองข้อมูลส่วนบุคคล กฎหมายที่กำหนดให้ต้องเก็บรักษาข้อมูลส่วนบุคคลอย่างปลอดภัย",
  },
  {
    id: "brute_force",
    label: "Brute Force",
    en: "Trying hundreds or thousands of passwords automatically until one works.",
    th: "การสุ่มเดารหัสผ่านจำนวนมากซ้ำๆ โดยอัตโนมัติจนกว่าจะเข้าสู่ระบบได้",
  },
  {
    id: "ip",
    label: "IP",
    en: "Internet Protocol address: a numeric label (like 203.0.113.45) identifying a device or network location.",
    th: "หมายเลขที่อยู่ประจำอุปกรณ์หรือเครือข่ายบนอินเทอร์เน็ต (เช่น 203.0.113.45)",
  },
  {
    id: "url",
    label: "URL",
    en: "A website link/address; always check the real domain name before typing any password.",
    th: "ที่อยู่ลิงก์เว็บไซต์ ควรตรวจสอบชื่อโดเมนจริงก่อนกรอกรหัสผ่านเสมอ",
  },
  {
    id: "hash",
    label: "Hash",
    en: "A unique digital fingerprint (checksum) used to verify whether a file is genuine or tampered with.",
    th: "ลายนิ้วมือดิจิทัลเฉพาะของไฟล์ ใช้ตรวจสอบว่าไฟล์เป็นของแท้หรือถูกแก้ไขหรือไม่",
  },
  {
    id: "wi_fi",
    label: "Wi-Fi",
    en: "Wireless network connection; open public Wi-Fi without encryption can expose unencrypted traffic.",
    th: "เครือข่ายไร้สาย โดย Wi-Fi สาธารณะที่ไม่มีการเข้ารหัสอาจเสี่ยงต่อการถูกดักฟังข้อมูล",
  },
];

const TERM_BY_LOWER = new Map<string, InlineGlossaryTerm>(
  BEGINNER_INLINE_GLOSSARY.map((entry) => [entry.label.toLowerCase(), entry]),
);

const ESCAPED_PATTERNS = BEGINNER_INLINE_GLOSSARY.map((t) =>
  t.label.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"),
).sort((a, b) => b.length - a.length);

const TERM_REGEX = new RegExp(`(?<![A-Za-z0-9_])(${ESCAPED_PATTERNS.join("|")})(?![A-Za-z0-9_])`, "gi");

export interface GlossarySegment {
  text: string;
  term?: {
    id: string;
    label: string;
    definition: string;
  };
}

/** Splits narrative prose into plain segments and zero-spoiler inline glossary term matches. */
export function tokenizeBeginnerGlossary(text: string, locale: Locale): GlossarySegment[] {
  if (!text) return [];
  const lang = normalizeLocale(locale);
  const segments: GlossarySegment[] = [];
  let lastIdx = 0;

  for (const match of text.matchAll(TERM_REGEX)) {
    const matchedText = match[0];
    const start = match.index ?? 0;
    const entry = TERM_BY_LOWER.get(matchedText.toLowerCase());
    if (!entry) continue;

    if (start > lastIdx) {
      segments.push({ text: text.slice(lastIdx, start) });
    }
    segments.push({
      text: matchedText,
      term: {
        id: entry.id,
        label: entry.label,
        definition: lang === "th" ? entry.th : entry.en,
      },
    });
    lastIdx = start + matchedText.length;
  }

  if (lastIdx < text.length) {
    segments.push({ text: text.slice(lastIdx) });
  }
  return segments;
}
