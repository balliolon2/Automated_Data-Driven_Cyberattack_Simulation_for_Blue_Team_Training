import test from "node:test";
import assert from "node:assert/strict";
import { BEGINNER_INLINE_GLOSSARY, tokenizeBeginnerGlossary } from "../src/lib/beginnerGlossary.ts";

test("BEGINNER_INLINE_GLOSSARY provides 12+ zero-spoiler EN and TH definitions", () => {
  assert.ok(BEGINNER_INLINE_GLOSSARY.length >= 12);
  for (const item of BEGINNER_INLINE_GLOSSARY) {
    assert.ok(item.label.trim().length > 0);
    assert.ok(item.en.trim().length > 10);
    assert.ok(/[\u0E00-\u0E7F]/.test(item.th), `Expected Thai definition for ${item.id}`);
  }
});

test("tokenizeBeginnerGlossary matches terms on word boundaries in EN and TH", () => {
  const enSegs = tokenizeBeginnerGlossary(
    "Check the SIEM alert for a Phishing link without MFA on public Wi-Fi.",
    "en",
  );
  const matched = enSegs.filter((s) => s.term).map((s) => s.term!.id);
  assert.deepEqual(matched, ["siem", "phishing", "mfa", "wi_fi"]);

  const thSegs = tokenizeBeginnerGlossary(
    "ระบบพบการล็อกอินโดยไม่มี MFA และมีความเสี่ยง PDPA บนเครื่อง",
    "th",
  );
  const thTerms = thSegs.filter((s) => s.term);
  assert.equal(thTerms.length, 2);
  assert.ok(/[\u0E00-\u0E7F]/.test(thTerms[0].term!.definition));
  assert.ok(/[\u0E00-\u0E7F]/.test(thTerms[1].term!.definition));
});

test("tokenizeBeginnerGlossary does not match partial substrings inside identifiers", () => {
  const segs = tokenizeBeginnerGlossary("Checking ship_manifest and zip_code on LAB-PC04.", "en");
  assert.equal(segs.filter((s) => s.term).length, 0);
});
