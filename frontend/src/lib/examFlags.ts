export function getExamFlagStorageKey(sessionId: string): string {
  return `exam_flagged_${sessionId}`;
}

export function loadFlaggedQuestions(
  sessionId: string,
  storage: Pick<Storage, "getItem"> | undefined = typeof window !== "undefined"
    ? window.localStorage
    : undefined,
): Set<string> {
  if (!sessionId || !storage) return new Set();
  try {
    const raw = storage.getItem(getExamFlagStorageKey(sessionId));
    if (!raw) return new Set();
    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed)) return new Set();
    return new Set(
      parsed.filter((item): item is string => typeof item === "string" && item.length > 0),
    );
  } catch {
    return new Set();
  }
}

export function saveFlaggedQuestions(
  sessionId: string,
  flagged: ReadonlySet<string>,
  storage: Pick<Storage, "setItem" | "removeItem"> | undefined = typeof window !== "undefined"
    ? window.localStorage
    : undefined,
): void {
  if (!sessionId || !storage) return;
  const key = getExamFlagStorageKey(sessionId);
  try {
    if (flagged.size === 0) {
      storage.removeItem(key);
    } else {
      storage.setItem(key, JSON.stringify(Array.from(flagged)));
    }
  } catch {
    // Ignore storage quota or private-mode errors
  }
}

export function toggleFlaggedQuestion(
  flagged: ReadonlySet<string>,
  questionId: string,
): Set<string> {
  const next = new Set(flagged);
  if (next.has(questionId)) {
    next.delete(questionId);
  } else {
    next.add(questionId);
  }
  return next;
}
