import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { parseMarkdownBlocks, type ListBlock } from "../src/lib/markdownParser.ts";

test("parseMarkdownBlocks parses Issue #151 nested bullet lists into hierarchical ul trees", () => {
  const md = [
    "## 1. แนวคิดหลัก (Core Concepts)",
    "",
    "- **หลัก 3 ประการ CIA Triad** ([NIST Cybersecurity Basics](https://example.com)):",
    "  - **Confidentiality (ความลับ)**: เก็บข้อมูลส่วนตัวไม่ให้คนอื่นแอบอ่าน",
    "  - **Integrity (ความถูกต้อง)**: มั่นใจว่าไฟล์หรือข้อความไม่ถูกแก้ไข",
    "  - **Availability (ความพร้อมใช้งาน)**: เข้าถึงไฟล์ งาน หรือแอปที่ต้องใช้ได้",
    "- **รหัสผ่านที่แข็งแรง (Strong Passwords)**:",
    "  - ตั้งรหัสผ่านให้ยาว (12–16 ตัวอักษรขึ้นไป)",
    "  - ใช้ตัวจัดการรหัสผ่าน (Password Manager)",
  ].join("\n");

  const blocks = parseMarkdownBlocks(md);
  assert.equal(blocks.length, 2);
  assert.equal(blocks[0].type, "heading");
  assert.equal(blocks[1].type, "list");

  const rootList = blocks[1] as ListBlock;
  assert.equal(rootList.ordered, false);
  assert.equal(rootList.items.length, 2);

  assert.equal(rootList.items[0].children.length, 1);
  assert.equal(rootList.items[0].children[0].ordered, false);
  assert.equal(rootList.items[0].children[0].items.length, 3);
  assert.ok(rootList.items[0].children[0].items[0].text.startsWith("**Confidentiality"));

  assert.equal(rootList.items[1].children.length, 1);
  assert.equal(rootList.items[1].children[0].items.length, 2);
});

test("parseMarkdownBlocks supports multi-level nesting (depth 0 -> 1 -> 2) and dedent", () => {
  const md = [
    "- Level 0 A",
    "  - Level 1 A",
    "    - Level 2 A",
    "    - Level 2 B",
    "  - Level 1 B",
    "- Level 0 B",
  ].join("\n");

  const blocks = parseMarkdownBlocks(md);
  assert.equal(blocks.length, 1);
  const root = blocks[0] as ListBlock;
  assert.equal(root.items.length, 2);
  assert.equal(root.items[0].text, "Level 0 A");
  assert.equal(root.items[0].children[0].items.length, 2);
  assert.equal(root.items[0].children[0].items[0].children[0].items.length, 2);
  assert.equal(root.items[0].children[0].items[0].children[0].items[1].text, "Level 2 B");
  assert.equal(root.items[0].children[0].items[1].text, "Level 1 B");
  assert.equal(root.items[1].text, "Level 0 B");
});

test("parseMarkdownBlocks parses ordered lists and mixed ordered/unordered nesting", () => {
  const md = [
    "1. First step",
    "   - Sub-bullet A",
    "   - Sub-bullet B",
    "2. Second step",
    "   1. Nested ordered 1",
    "   2. Nested ordered 2",
  ].join("\n");

  const blocks = parseMarkdownBlocks(md);
  assert.equal(blocks.length, 1);
  const root = blocks[0] as ListBlock;
  assert.equal(root.ordered, true);
  assert.equal(root.start, 1);
  assert.equal(root.items.length, 2);

  assert.equal(root.items[0].children[0].ordered, false);
  assert.equal(root.items[0].children[0].items.length, 2);

  assert.equal(root.items[1].children[0].ordered, true);
  assert.equal(root.items[1].children[0].items.length, 2);
});

test("parseMarkdownBlocks groups consecutive blockquote lines and parses tables/code/hr", () => {
  const md = [
    "> Line 1",
    "> Line 2",
    "",
    "| **Col A** | `Col B` |",
    "| --- | --- |",
    "| val1 | val2 |",
    "",
    "```kql",
    "SecurityEvent | where EventID == 4625",
    "```",
    "",
    "---",
  ].join("\n");

  const blocks = parseMarkdownBlocks(md);
  assert.equal(blocks.length, 4);
  assert.deepEqual(blocks[0], { type: "blockquote", lines: ["Line 1", "Line 2"] });
  assert.deepEqual(blocks[1], {
    type: "table",
    headers: ["**Col A**", "`Col B`"],
    rows: [["val1", "val2"]],
  });
  assert.deepEqual(blocks[2], {
    type: "code",
    lang: "kql",
    content: "SecurityEvent | where EventID == 4625",
  });
  assert.deepEqual(blocks[3], { type: "hr" });
});

function collectMarkdownFiles(dir: string): string[] {
  const results: string[] = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const abs = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      results.push(...collectMarkdownFiles(abs));
    } else if (entry.name.endsWith(".md")) {
      results.push(abs);
    }
  }
  return results.sort();
}

function countNestedLists(list: ListBlock): number {
  let count = 0;
  for (const item of list.items) {
    count += item.children.length;
    for (const child of item.children) {
      count += countNestedLists(child);
    }
  }
  return count;
}

test("all theory/**/*.md files parse with zero unparsed list-marker paragraphs (Issue #151 corpus guard)", () => {
  const __dirname = path.dirname(fileURLToPath(import.meta.url));
  const repoRoot = path.resolve(__dirname, "..", "..");
  const theoryRoot = path.join(repoRoot, "theory");

  const mdFiles = collectMarkdownFiles(theoryRoot);
  assert.ok(mdFiles.length >= 120, `Expected >= 120 theory markdown files, found ${mdFiles.length}`);

  const leakedListParagraphs: string[] = [];
  let totalNestedLists = 0;

  for (const absPath of mdFiles) {
    const relPath = path.relative(repoRoot, absPath).replace(/\\/g, "/");
    const content = fs.readFileSync(absPath, "utf8");
    const blocks = parseMarkdownBlocks(content);

    for (const block of blocks) {
      if (block.type === "paragraph") {
        if (/^\s*(?:[-*]|\d+\.)\s+/.test(block.text)) {
          leakedListParagraphs.push(`${relPath}: "${block.text.slice(0, 80)}"`);
        }
      } else if (block.type === "list") {
        totalNestedLists += countNestedLists(block);
      }
    }
  }

  assert.ok(totalNestedLists > 50, `Expected > 50 nested lists across theory/, got ${totalNestedLists}`);
  assert.deepEqual(
    leakedListParagraphs,
    [],
    `Unparsed list items leaked as paragraphs:\n${leakedListParagraphs.join("\n")}`,
  );
});
