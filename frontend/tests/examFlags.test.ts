import test from "node:test";
import assert from "node:assert/strict";
import {
  getExamFlagStorageKey,
  loadFlaggedQuestions,
  saveFlaggedQuestions,
  toggleFlaggedQuestion,
} from "../src/lib/examFlags.ts";

function createMemoryStorage() {
  const map = new Map<string, string>();
  return {
    getItem(key: string): string | null {
      return map.get(key) ?? null;
    },
    setItem(key: string, value: string): void {
      map.set(key, value);
    },
    removeItem(key: string): void {
      map.delete(key);
    },
  };
}

test("toggleFlaggedQuestion adds and removes question IDs immutably", () => {
  const initial = new Set<string>();
  const added = toggleFlaggedQuestion(initial, "q-1");
  assert.equal(initial.size, 0);
  assert.equal(added.has("q-1"), true);

  const second = toggleFlaggedQuestion(added, "q-2");
  assert.deepEqual([...second].sort(), ["q-1", "q-2"]);

  const removed = toggleFlaggedQuestion(second, "q-1");
  assert.deepEqual([...removed], ["q-2"]);
});

test("saveFlaggedQuestions and loadFlaggedQuestions persist per-session and clean up when empty", () => {
  const storage = createMemoryStorage();
  const sessionA = "session-a";
  const sessionB = "session-b";

  saveFlaggedQuestions(sessionA, new Set(["q-1", "q-5"]), storage);
  saveFlaggedQuestions(sessionB, new Set(["q-9"]), storage);

  assert.deepEqual([...loadFlaggedQuestions(sessionA, storage)].sort(), ["q-1", "q-5"]);
  assert.deepEqual([...loadFlaggedQuestions(sessionB, storage)], ["q-9"]);

  saveFlaggedQuestions(sessionA, new Set(), storage);
  assert.equal(storage.getItem(getExamFlagStorageKey(sessionA)), null);
  assert.equal(loadFlaggedQuestions(sessionA, storage).size, 0);
  assert.deepEqual([...loadFlaggedQuestions(sessionB, storage)], ["q-9"]);
});

test("loadFlaggedQuestions handles missing, non-array, or corrupt JSON gracefully", () => {
  const storage = createMemoryStorage();
  storage.setItem(getExamFlagStorageKey("bad-json"), "{not-valid-json");
  storage.setItem(getExamFlagStorageKey("non-array"), JSON.stringify({ q: 1 }));
  storage.setItem(getExamFlagStorageKey("mixed"), JSON.stringify(["q-1", 42, "", null, "q-2"]));

  assert.equal(loadFlaggedQuestions("", storage).size, 0);
  assert.equal(loadFlaggedQuestions("missing", storage).size, 0);
  assert.equal(loadFlaggedQuestions("bad-json", storage).size, 0);
  assert.equal(loadFlaggedQuestions("non-array", storage).size, 0);
  assert.deepEqual([...loadFlaggedQuestions("mixed", storage)].sort(), ["q-1", "q-2"]);
});
