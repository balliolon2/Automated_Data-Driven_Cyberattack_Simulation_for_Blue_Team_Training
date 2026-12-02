import { Link } from "react-router-dom";
import { Activity, BarChart3, FileSpreadsheet, ShieldCheck, SlidersHorizontal, Users } from "lucide-react";
import { useI18n } from "../i18n/index.tsx";
import { cn } from "../lib/utils";

interface AdminPortalTabsProps {
  active: "specialists" | "learners" | "evaluations" | "statistics" | "nfr" | "training-config";
}

export default function AdminPortalTabs({ active }: AdminPortalTabsProps) {
  const { t } = useI18n();

  const tabs = [
    {
      key: "specialists" as const,
      to: "/admin/specialists",
      icon: ShieldCheck,
      label: t("admin.portalTabs.specialists"),
    },
    {
      key: "learners" as const,
      to: "/admin/learners",
      icon: Users,
      label: t("admin.portalTabs.learners"),
    },
    {
      key: "evaluations" as const,
      to: "/admin/evaluations",
      icon: FileSpreadsheet,
      label: t("admin.portalTabs.evaluations"),
    },
    {
      key: "statistics" as const,
      to: "/admin/evaluations/statistics",
      icon: BarChart3,
      label: t("admin.portalTabs.statistics"),
    },
    {
      key: "nfr" as const,
      to: "/admin/nfr",
      icon: Activity,
      label: t("admin.portalTabs.nfr"),
    },
    {
      key: "training-config" as const,
      to: "/admin/training-config",
      icon: SlidersHorizontal,
      label: t("admin.portalTabs.trainingConfig"),
    },
  ];

  return (
    <nav
      aria-label={t("admin.portalTabs.ariaLabel")}
      className="print:hidden flex flex-wrap items-center gap-2 border-b border-graphite-800 pb-4"
    >
      {tabs.map((tab) => {
        const Icon = tab.icon;
        const isActive = active === tab.key;
        return (
          <Link
            key={tab.key}
            to={tab.to}
            className={cn(
              "inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium border transition-colors whitespace-nowrap",
              isActive
                ? "bg-white text-black border-white font-semibold"
                : "bg-graphite-900 text-graphite-300 border-graphite-800 hover:text-white hover:border-graphite-700",
            )}
          >
            <Icon className="w-4 h-4 shrink-0" />
            <span>{tab.label}</span>
          </Link>
        );
      })}
    </nav>
  );
}
