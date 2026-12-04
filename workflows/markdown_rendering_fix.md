# Workflow: Markdown Nested Lists & Block Rendering Fix (Issue #151)

## Objective
Fix Markdown rendering in `MarkdownView.tsx` (used across `LearnTheoryPage`, `ThreadDetailPage`, `ThreadEditorPage`, and `CommentSection`) so indented nested lists render as proper hierarchical `<ul>` / `<ol>` trees instead of falling through to raw `- ...` paragraphs, while also closing three minor formatting gaps (`***bold italic***`, inline formatting inside `<th>`, and consecutive `> ` blockquote grouping).

---

## 1. Loop Profile
- **Loop Name**: Markdown Rendering & Theory Corpus Integrity Loop
- **Trigger (event)**:
  - Learner reads Domain Overviews or Sub-topic lessons on `/learn` (`LearnTheoryPage.tsx`)
  - Users view or preview Analysis Threads / Comments (`ThreadDetailPage.tsx`, `ThreadEditorPage.tsx`, `CommentSection.tsx`)
  - CI runs `npm test` (`frontend/tests/markdownParser.test.ts`)
- **Checkpoint**: **None during implementation (autonomous)** — emit a concise Verification Brief upon completion.

---

## 2. Root Cause
- `MarkdownView.tsx` matched list items using `^[-*]\s+` and `^\d+\.\s+` (zero leading whitespace), causing **496 nested bullet items** and **12 nested ordered items** across the 126 files in `theory/` to fall through to `<p>` tags showing literal `- ...` text.
- Top-level `<li>` items were rendered as bare children inside `<div>` rather than wrapped in semantic `<ul>` or `<ol>` containers, breaking ordered list numbering and nested bullet marker progression.

---

## 3. Technical Specification

### 3.1 Pure Zero-Dependency Parser (`frontend/src/lib/markdownParser.ts`)
Extract a pure, framework-agnostic block & list parser with zero new npm dependencies:
- **Blocks**:
  - `code`: fenced ```` ```lang ... ``` ```` blocks
  - `table`: pipe-delimited `| ... |` tables (header + data rows, skipping separator row)
  - `hr`: `---` horizontal rules
  - `heading`: `#` through `####`
  - `blockquote`: consecutive `> ` lines grouped into a single blockquote block (`lines: string[]`)
  - `list`: hierarchical `ListBlock` (`ordered: boolean`, `items: ListItemNode[]`) where each `ListItemNode` contains `text: string` and `children: ListBlock[]`
  - `paragraph`: standard non-empty text lines
- **Indentation & Nesting Algorithm**:
  - Normalize leading tabs to 2 spaces (`indentWidth`).
  - Maintain a stack of open `(indent, listBlock)` frames:
    - Indentation greater than current frame pushes a nested `ListBlock` attached to the last `ListItemNode.children` of the current list.
    - Indentation less than current frame pops frames until matching or reaching root.
    - Same indentation with different list type (`ul` vs `ol`) starts a sibling list at the same level.
  - Supports 2-space indents, 3-space indents under numbered items (`1. ` → `   - `), and deeper nesting (`>= 4` spaces).

### 3.2 `MarkdownView.tsx` Rendering & Styling
- Preserve Graphite Dark Mode palette and `rem`-only semantic typography (`>= 12px` floor, `text-base` prose, `text-log` code/table cells) compliant with `frontend/tests/typography.test.ts`.
- **Semantic Nested Lists**:
  - Unordered lists (`<ul>`): progressive markers by depth:
    - Depth `0`: `list-disc` (`•`)
    - Depth `1`: `list-[circle]` (`◦`)
    - Depth `>= 2`: `list-[square]` (`▪`)
  - Ordered lists (`<ol>`): `list-decimal` with proper browser counter progression (`1. 2. 3.`).
  - Clean indentation (`pl-6`) and balanced vertical spacing (`space-y-1.5` top-level, `mt-1.5 space-y-1` nested).
- **Additional Polish**:
  - Support `***bold italic***` inline formatting before `**bold**` and `*italic*`.
  - Apply `renderInline(...)` to table header cells (`<th>`).
  - Render grouped consecutive `> ` lines inside one `<blockquote>` with line breaks.

### 3.3 Automated Tests & 126-File Corpus Guard (`frontend/tests/markdownParser.test.ts`)
- Register `tests/markdownParser.test.ts` in `frontend/package.json` `test` script (runs in `npm test` and CI).
- Unit tests covering:
  - Nested unordered lists (2-space, 3-space, multi-level depth 0 → 1 → 2)
  - Ordered lists and mixed ordered/unordered nesting (e.g., `1. ` with `   - ` children)
  - Consecutive blockquote grouping
  - Code blocks, tables (including inline formatting in headers), headings, and horizontal rules
- **Real Corpus Guard**: Parse all **126 Markdown files** under `theory/**/*.md` and assert that **zero** paragraph blocks start with an unparsed list marker (`^[-*]\s+` or `^\d+\.\s+`).

---

## 4. Definition of Done
- `npm test` in `frontend/` passes 100% (including `markdownParser.test.ts`, `typography.test.ts`, `i18n.test.ts`).
- `npm run build` (`tsc -b && vite build`) in `frontend/` passes with zero errors.
