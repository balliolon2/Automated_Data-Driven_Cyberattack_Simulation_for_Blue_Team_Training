import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import test from "node:test";
import { parseExamExplanation } from "../src/lib/examReview.ts";
import { formatCitationHostname, isSafeHttpUrl } from "../src/lib/questionCitation.ts";

test("isSafeHttpUrl accepts valid https URLs and rejects http or unsafe schemes", () => {
  assert.equal(isSafeHttpUrl("https://www.cisa.gov/secure-our-world/turn-mfa"), true);
  assert.equal(isSafeHttpUrl("https://owasp.org/Top10/"), true);
  assert.equal(isSafeHttpUrl("http://example.com/insecure"), false);
  assert.equal(isSafeHttpUrl("javascript:alert(1)"), false);
  assert.equal(isSafeHttpUrl("data:text/html,hi"), false);
  assert.equal(isSafeHttpUrl(""), false);
  assert.equal(isSafeHttpUrl(null), false);
});

test("formatCitationHostname strips www prefix and returns clean hostname", () => {
  assert.equal(
    formatCitationHostname("https://www.cisa.gov/secure-our-world/turn-mfa"),
    "cisa.gov",
  );
  assert.equal(
    formatCitationHostname("https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html"),
    "cheatsheetseries.owasp.org",
  );
  assert.equal(formatCitationHostname("https://www.ncsa.or.th/"), "ncsa.or.th");
  assert.equal(formatCitationHostname("not-a-url"), null);
  assert.equal(formatCitationHostname(undefined), null);
});

test("parseExamExplanation parses all 300 Beginner and Intermediate questions cleanly in EN and TH", () => {
  const repoRoot = path.resolve(import.meta.dirname, "..", "..");
  const levels = ["beginner", "intermediate"] as const;
  const domains = ["domain1", "domain2", "domain3", "domain4", "domain5"] as const;
  let totalChecked = 0;

  for (const level of levels) {
    for (const domain of domains) {
      const filePath = path.join(repoRoot, "examination", level, `${domain}.json`);
      const items = JSON.parse(fs.readFileSync(filePath, "utf-8"));
      for (const q of items) {
        const enParsed = parseExamExplanation(q.explanation, q.correct_answer);
        assert.equal(
          enParsed.structured,
          true,
          `EN Distractor Breakdown failed to parse for ${q.source_question_key}`,
        );
        assert.equal(
          enParsed.distractors.length,
          3,
          `EN expected 3 distractors for ${q.source_question_key}`,
        );

        const thParsed = parseExamExplanation(q.translations.th.explanation, q.correct_answer);
        assert.equal(
          thParsed.structured,
          true,
          `TH Distractor Breakdown failed to parse for ${q.source_question_key}`,
        );
        assert.equal(
          thParsed.distractors.length,
          3,
          `TH expected 3 distractors for ${q.source_question_key}`,
        );
        assert.equal(
          isSafeHttpUrl(q.source_url),
          true,
          `Invalid source_url for ${q.source_question_key}`,
        );
        totalChecked++;
      }
    }
  }
  assert.equal(totalChecked, 300);
});
