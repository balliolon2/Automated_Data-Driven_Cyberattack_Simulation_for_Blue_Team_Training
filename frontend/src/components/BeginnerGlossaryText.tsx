import { useId, useState } from "react";
import { useI18n } from "../i18n";
import { tokenizeBeginnerGlossary } from "../lib/beginnerGlossary";

interface BeginnerGlossaryTextProps {
  text: string;
  enabled: boolean;
}

/** Renders narrative text with zero-spoiler EN/TH inline term tooltips for Beginner learners. */
export default function BeginnerGlossaryText({ text, enabled }: BeginnerGlossaryTextProps) {
  const { locale } = useI18n();
  const [openKey, setOpenKey] = useState<string | null>(null);
  const baseId = useId();

  if (!enabled) {
    return <>{text}</>;
  }

  const segments = tokenizeBeginnerGlossary(text, locale);
  if (segments.length === 0) {
    return <>{text}</>;
  }

  return (
    <>
      {segments.map((seg, idx) => {
        if (!seg.term) {
          return <span key={idx}>{seg.text}</span>;
        }
        const key = `${baseId}-${idx}`;
        const isOpen = openKey === key;

        return (
          <span
            key={key}
            className="relative inline-block"
            onMouseEnter={() => setOpenKey(key)}
            onMouseLeave={() => setOpenKey((prev) => (prev === key ? null : prev))}
          >
            <button
              type="button"
              aria-expanded={isOpen}
              aria-describedby={isOpen ? `${key}-tip` : undefined}
              onFocus={() => setOpenKey(key)}
              onBlur={() => setOpenKey((prev) => (prev === key ? null : prev))}
              onClick={() => setOpenKey((prev) => (prev === key ? null : key))}
              className="inline underline decoration-dotted decoration-emerald-400/70 underline-offset-4 text-emerald-200 hover:text-emerald-100 focus:outline-none focus:ring-1 focus:ring-emerald-400/60 rounded-sm cursor-help"
            >
              {seg.text}
            </button>
            {isOpen && (
              <span
                id={`${key}-tip`}
                role="tooltip"
                className="absolute left-0 bottom-full mb-2 z-30 w-64 sm:w-72 p-2.5 rounded-md bg-graphite-950 border border-emerald-500/40 shadow-xl text-xs text-graphite-100 leading-relaxed font-sans pointer-events-none"
              >
                <span className="block font-mono font-semibold text-emerald-300 mb-1">
                  {seg.term.label}
                </span>
                <span className="block">{seg.term.definition}</span>
              </span>
            )}
          </span>
        );
      })}
    </>
  );
}
