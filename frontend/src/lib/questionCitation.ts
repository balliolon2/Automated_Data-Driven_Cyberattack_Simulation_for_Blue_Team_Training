function parseSafeHttpsUrl(raw?: string | null): URL | null {
  if (!raw) return null;
  const trimmed = raw.trim();
  if (!trimmed) return null;
  try {
    const parsed = new URL(trimmed);
    return parsed.protocol === "https:" ? parsed : null;
  } catch {
    return null;
  }
}

export function isSafeHttpUrl(raw?: string | null): boolean {
  return parseSafeHttpsUrl(raw) !== null;
}

export function formatCitationHostname(raw?: string | null): string | null {
  const parsed = parseSafeHttpsUrl(raw);
  if (!parsed) return null;
  return parsed.hostname.toLowerCase().replace(/^www\./, "") || null;
}
