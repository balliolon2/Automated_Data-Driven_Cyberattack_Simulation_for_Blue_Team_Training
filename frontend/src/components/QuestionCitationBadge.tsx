import { BookMarked, ExternalLink } from "lucide-react";
import { useI18n } from "../i18n/index.tsx";
import { formatCitationHostname, isSafeHttpUrl } from "../lib/questionCitation";

interface QuestionCitationBadgeProps {
  sourceRef?: string | null;
  sourceUrl?: string | null;
}

export default function QuestionCitationBadge({
  sourceRef,
  sourceUrl,
}: QuestionCitationBadgeProps) {
  const { t } = useI18n();
  const label = (sourceRef ?? "").trim();
  if (!label) return null;

  const hasSafeUrl = isSafeHttpUrl(sourceUrl);
  const hostname = formatCitationHostname(sourceUrl);

  return (
    <div className="flex flex-wrap items-center gap-2 rounded-md border border-graphite-800 bg-graphite-950/70 px-3 py-2 text-xs text-graphite-300">
      <span className="inline-flex items-center gap-1.5 font-mono font-semibold text-graphite-400 shrink-0">
        <BookMarked className="h-3.5 w-3.5 text-sky-400" />
        {t("examReview.sourceLabel")}
      </span>

      {hasSafeUrl ? (
        <a
          href={sourceUrl!.trim()}
          target="_blank"
          rel="noopener noreferrer"
          aria-label={t("examReview.openSourceAria", { source: label })}
          className="inline-flex flex-wrap items-center gap-1.5 text-sky-300 hover:text-sky-200 underline decoration-sky-500/40 underline-offset-2 transition-colors"
        >
          <span className="break-words">{label}</span>
          <ExternalLink className="h-3.5 w-3.5 shrink-0" />
          {hostname && (
            <span className="rounded border border-sky-500/30 bg-sky-500/10 px-1.5 py-0.5 font-mono text-xs text-sky-300 no-underline">
              {hostname}
            </span>
          )}
        </a>
      ) : (
        <span className="text-graphite-300 break-words">{label}</span>
      )}
    </div>
  );
}
