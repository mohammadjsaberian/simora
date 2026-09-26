"use client";

import {useEffect, type ReactNode} from "react";
import {Boxes, ClipboardCheck, Gauge, LogOut, Package2, Settings, Sparkles} from "lucide-react";
import {useTranslations} from "next-intl";
import {useAuth} from "@/features/auth/auth-provider";
import {useBusinessProfile} from "@/features/business/hooks";
import {useSnapshot} from "@/features/business/state-hooks";
import {Link, usePathname, useRouter} from "@/i18n/navigation";
import {cn} from "@/lib/utils";
import {monthlyUpdateNeedsAction, panelNavigationSections} from "./dashboard-navigation";
import {GlassButton} from "./ui/glass-button";
import {GlassCard} from "./ui/glass-card";
import {LocaleSwitch} from "./locale-switch";
import {ThemeSwitch} from "./theme-switch";
import {LoadingScreen} from "./loading-screen";

export function DashboardShell({children}: {children: ReactNode}) {
  const {authenticated, hydrated, logout} = useAuth();
  const profile = useBusinessProfile();
  const snapshot = useSnapshot();
  const router = useRouter();
  const pathname = usePathname();
  const t = useTranslations("Navigation");
  const common = useTranslations("Common");
  const monthlyStatus = snapshot.data?.monthly.status;
  const monthlyBadge = monthlyUpdateNeedsAction(monthlyStatus) && monthlyStatus ? t(`monthlyStatus.${monthlyStatus}`) : undefined;

  useEffect(() => {
    if (hydrated && !authenticated) router.replace("/login");
  }, [authenticated, hydrated, router]);
  if (!hydrated || !authenticated) return <LoadingScreen />;

  return (
    <div className="mx-auto min-h-dvh w-full max-w-[1500px] md:grid md:grid-cols-[17rem_minmax(0,1fr)]">
      <aside className="hidden p-4 md:block">
        <GlassCard className="sticky top-4 flex h-[calc(100dvh-2rem)] flex-col p-4">
          <Link href="/dashboard" className="flex items-center gap-3 px-2 py-2">
            <span className="grid size-10 place-items-center rounded-2xl bg-gradient-to-br from-[#7568f8] to-[#36c5a5] text-white shadow-lg shadow-violet-500/15"><Sparkles className="size-4" /></span>
            <span><span className="block font-bold">{common("appName")}</span><span className="block max-w-36 truncate text-xs text-[var(--muted-foreground)]">{profile.data?.name ?? t("workspace")}</span></span>
          </Link>

          <nav className="mt-7 flex-1 overflow-y-auto">
            {panelNavigationSections.map((section) => (
              <div key={section.key} className="mb-6">
                <p className="mb-2 px-3 text-[10px] font-bold uppercase tracking-[0.18em] text-[var(--muted-foreground)]">{t(section.key)}</p>
                <div className="space-y-1">
                  {section.items.map((item) => <NavItem key={item.key} item={item} active={"href" in item && pathname === item.href} label={t(item.key)} soon={t("soon")} badge={item.key === "monthlyCheckin" ? monthlyBadge : undefined} />)}
                </div>
              </div>
            ))}
          </nav>

          <GlassButton variant="ghost" className="justify-start" onClick={() => {logout(); router.replace("/login");}}><LogOut className="size-4 rtl:rotate-180" />{t("signOut")}</GlassButton>
        </GlassCard>
      </aside>

      <div className="min-w-0 px-4 pb-28 pt-3 sm:px-6 md:px-8 md:pb-8 md:pt-4">
        <GlassCard className="sticky top-3 z-30 flex h-16 items-center justify-between px-3 md:top-4 md:px-4">
          <div className="flex items-center gap-2 md:hidden"><span className="grid size-9 place-items-center rounded-xl bg-gradient-to-br from-[#7568f8] to-[#36c5a5] text-sm font-bold text-white">S</span><span className="font-bold">{common("appName")}</span></div>
          <p className="hidden text-sm font-medium text-[var(--muted-foreground)] md:block">{t("workspace")}</p>
          <div className="flex items-center gap-0.5"><LocaleSwitch /><ThemeSwitch /><GlassButton variant="ghost" size="icon" className="md:hidden" aria-label={t("signOut")} onClick={() => {logout(); router.replace("/login");}}><LogOut className="size-5 rtl:rotate-180" /></GlassButton></div>
        </GlassCard>
        <main className="soft-enter py-8 sm:py-10">{children}</main>
      </div>

      <GlassCard className="fixed inset-x-3 bottom-3 z-40 grid grid-cols-4 p-1.5 md:hidden">
        <MobileLink href="/dashboard" icon={Gauge} label={t("dashboard")} active={pathname === "/dashboard"} />
        <MobileLink href="/monthly-checkin" icon={ClipboardCheck} label={t("monthlyCheckin")} active={pathname === "/monthly-checkin"} badge={Boolean(monthlyBadge)} />
        <MobileLink href="/products" icon={Package2} label={t("products")} active={pathname === "/products"} />
        <MobileLink href="/settings" icon={Settings} label={t("settings")} active={pathname === "/settings"} />
      </GlassCard>
    </div>
  );
}

function NavItem({item, active, label, soon, badge}: {item: {readonly href?: string; readonly icon: typeof Boxes}; active: boolean; label: string; soon: string; badge?: string}) {
  const Icon = item.icon;
  const classes = cn("flex w-full items-center gap-3 rounded-2xl px-3 py-2.5 text-sm transition", active ? "bg-[var(--primary-soft)] font-semibold text-[var(--primary)]" : "text-[var(--muted-foreground)] hover:bg-[var(--surface-strong)] hover:text-[var(--foreground)]");
  if (item.href) return <Link href={item.href} className={classes}><Icon className="size-4" />{label}{badge && <span className="ms-auto rounded-full bg-[var(--danger-soft)] px-2 py-0.5 text-[9px] font-bold text-[var(--danger)]">{badge}</span>}</Link>;
  return <button type="button" disabled className={cn(classes, "cursor-not-allowed opacity-55")}><Icon className="size-4" />{label}<span className="ms-auto text-[9px] uppercase">{soon}</span></button>;
}

function MobileLink({href, icon: Icon, label, active, badge = false}: {href: "/dashboard" | "/monthly-checkin" | "/products" | "/settings"; icon: typeof Boxes; label: string; active: boolean; badge?: boolean}) {
  return <Link href={href} className={cn("relative flex flex-col items-center gap-1 rounded-2xl px-2 py-2 text-[10px]", active ? "bg-[var(--primary-soft)] font-semibold text-[var(--primary)]" : "text-[var(--muted-foreground)]")}><Icon className="size-5" />{label}{badge && <span aria-hidden="true" className="absolute end-3 top-1.5 size-2 rounded-full bg-[var(--danger)]" />}</Link>;
}
