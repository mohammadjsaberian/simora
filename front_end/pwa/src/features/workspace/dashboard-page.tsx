"use client";

import {Bot, ChartNoAxesCombined, CircleDollarSign, PackagePlus, Sparkles, WalletCards} from "lucide-react";
import {useTranslations} from "next-intl";
import {GlassCard} from "@/components/ui/glass-card";
import {useBusinessProfile} from "@/features/business/hooks";
import {Link} from "@/i18n/navigation";

const placeholderActions = [
  {key: "addRevenue", icon: CircleDollarSign},
  {key: "addCost", icon: WalletCards},
  {key: "startSimulation", icon: ChartNoAxesCombined}
] as const;

export function DashboardPage() {
  const t = useTranslations("Dashboard");
  const setup = useTranslations("Setup");
  const profile = useBusinessProfile();
  const business = profile.data;

  return (
    <div>
      <div className="max-w-2xl">
        <p className="mb-2 flex items-center gap-2 text-xs font-semibold uppercase tracking-[0.16em] text-[var(--primary)]"><Sparkles className="size-3.5" />{t("eyebrow")}</p>
        <h1 className="text-3xl font-bold tracking-tight sm:text-4xl">{t("title", {name: business?.name ?? ""})}</h1>
        <p className="mt-3 leading-7 text-[var(--muted-foreground)]">{t("subtitle")}</p>
      </div>

      <section className="mt-9">
        <h2 className="mb-4 text-sm font-semibold text-[var(--muted-foreground)]">{t("overview")}</h2>
        <div className="grid gap-4 sm:grid-cols-3">
          <OverviewCard label={t("businessName")} value={business?.name ?? "—"} />
          <OverviewCard label={t("businessType")} value={business ? setup(`kind${business.kind}`) : "—"} />
          <OverviewCard label={t("quickStatus")} value={t("ready")} status />
        </div>
      </section>

      <section className="mt-10">
        <div className="mb-4 flex items-end justify-between gap-4"><div><h2 className="text-lg font-bold">{t("quickActions")}</h2><p className="mt-1 text-sm text-[var(--muted-foreground)]">{t("quickActionsSubtitle")}</p></div></div>
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <Link href="/products#new" className="group">
            <GlassCard className="h-full p-5 transition duration-300 group-hover:-translate-y-0.5 group-hover:border-[var(--primary)]">
              <span className="grid size-11 place-items-center rounded-2xl bg-[var(--primary-soft)] text-[var(--primary)]"><PackagePlus className="size-5" /></span>
              <h3 className="mt-5 font-bold">{t("addProduct")}</h3><p className="mt-2 text-sm leading-6 text-[var(--muted-foreground)]">{t("addProductDescription")}</p>
            </GlassCard>
          </Link>
          {placeholderActions.map(({key, icon: Icon}) => (
            <GlassCard key={key} className="p-5 opacity-60">
              <span className="grid size-11 place-items-center rounded-2xl bg-[var(--surface-strong)] text-[var(--muted-foreground)]"><Icon className="size-5" /></span>
              <div className="mt-5 flex items-center gap-2"><h3 className="font-bold">{t(key)}</h3><span className="rounded-full bg-[var(--surface-strong)] px-2 py-0.5 text-[9px] uppercase text-[var(--muted-foreground)]">{t("soon")}</span></div>
              <p className="mt-2 text-sm leading-6 text-[var(--muted-foreground)]">{t(`${key}Description`)}</p>
            </GlassCard>
          ))}
        </div>
      </section>

      <GlassCard className="mt-10 overflow-hidden p-6 sm:p-8">
        <div className="flex items-start gap-4"><span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-gradient-to-br from-[#7568f8]/20 to-[#36c5a5]/20 text-[var(--primary)]"><Bot className="size-5" /></span><div><h2 className="font-bold">{t("workspaceReady")}</h2><p className="mt-2 max-w-2xl text-sm leading-7 text-[var(--muted-foreground)]">{t("workspaceReadyBody")}</p></div></div>
      </GlassCard>
    </div>
  );
}

function OverviewCard({label, value, status = false}: {label: string; value: string; status?: boolean}) {
  return <GlassCard className="p-5"><p className="text-xs text-[var(--muted-foreground)]">{label}</p><div className="mt-3 flex items-center gap-2"><p className="truncate text-lg font-bold">{value}</p>{status && <span className="size-2 rounded-full bg-emerald-500 shadow-[0_0_0_4px_rgba(16,185,129,.12)]" />}</div></GlassCard>;
}
