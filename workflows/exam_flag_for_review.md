# Workflow: Exam Flag for Review Loop (Issue #153)

## Objective
Make the **Flag for review** (`ทำเครื่องหมายไว้ทบทวน`) control in `ExamPage.tsx` (Pre-Test and Post-Test) interactive, refresh-safe, and visually reflected in the Question Navigator sidebar.

---

## 1. Loop Profile
- **Loop Name**: Exam Question Flagging & Review Loop
- **Trigger (event)**:
  - Learner clicks **Flag for review** on any question in `ExamPage.tsx`
  - Learner refreshes or resumes an active exam session (`GET /api/exams/session`)
- **Checkpoint**: **None during implementation (autonomous)** — emit a concise Verification Brief upon completion.

---

## 2. Root Cause
`ExamPage.tsx` rendered `<button><Flag /> {t("exam.flagForReview")}</button>` as a static placeholder with no `onClick` handler, no state tracking flagged `question_id`s, and no indicator on the Question Navigator sidebar.

---

## 3. Technical Specification

### 3.1 Session-Scoped Flag Persistence (`frontend/src/lib/examFlags.ts`)
- Pure, refresh-safe helpers backed by `localStorage` keyed by `exam_flagged_<session_id>` (zero DB schema or backend API changes):
  - `getExamFlagStorageKey(sessionId: string): string`
  - `loadFlaggedQuestions(sessionId: string, storage?: Pick<Storage, "getItem">): Set<string>` (tolerates missing/corrupt JSON gracefully)
  - `saveFlaggedQuestions(sessionId: string, flagged: ReadonlySet<string>, storage?: Pick<Storage, "setItem" | "removeItem">): void` (removes key when empty)
  - `toggleFlaggedQuestion(flagged: ReadonlySet<string>, questionId: string): Set<string>`

### 3.2 Interactive UI & Navigator Indicators (`frontend/src/pages/ExamPage.tsx`)
- **Action Button (Question Footer)**:
  - `type="button"`, `onClick={() => handleToggleFlag(currentQ.question_id)}`, `aria-pressed={isFlagged}`.
  - Unflagged state: `text-graphite-400 hover:text-white`, outline `<Flag />`, label `exam.flagForReview` (`"Flag for review"` / `"ทำเครื่องหมายไว้ทบทวน"`).
  - Flagged state: `text-amber-400 bg-amber-500/10 border border-amber-500/30 rounded-md`, filled `<Flag className="w-4 h-4 fill-current" />`, label `exam.flaggedForReview` (`"Flagged for review"` / `"ปักธงทบทวนแล้ว"`).
- **Question Navigator (Sidebar)**:
  - Flagged question tiles display an amber corner indicator dot (`bg-amber-400`) and amber ring/border accent (`border-amber-500/60`) regardless of answered/unanswered state, plus accessible `aria-label` / `title`.
  - When `flaggedCount > 0`, show a compact amber badge (`exam.flaggedCount`: `"Flagged ({{count}})"` / `"ปักธงไว้ ({{count}})"`) beside the answered count.
- **Session Lifecycle**:
  - Hydrate flagged set from `localStorage` when an active `session.session_id` loads; clear on logout/no-session or when switching to a new `session_id`.

### 3.3 Bilingual i18n & Unit Tests
- Add `exam.flaggedForReview` and `exam.flaggedCount` to `frontend/src/i18n/en.ts` and `th.ts` (verified by `i18n.test.ts` key-parity & static-key scanner).
- Add `frontend/tests/examFlags.test.ts` (registered in `frontend/package.json` `test` script) testing toggle, storage round-trip, empty cleanup, and corrupt JSON resilience.

---

## 4. Definition of Done
- `npm test`, `eslint` on touched files, and `npm run build` (`tsc -b && vite build`) in `frontend/` all pass with zero errors.
