"use client";

import {useEffect, type ReactNode} from "react";
import {
  Bot, Boxes, ChartNoAxesCombined, CircleDollarSign, Gauge, LogOut,
  Package2, Settings, Sparkles, Tags, WalletCards
} from "lucide-react";
import {useTranslations} from "next-intl";
import {useAuth} from "@/features/auth/auth-provider";
import {useBusinessProfile} from "@/features/business/hooks";
import {Link, usePathname, useRouter} from "@/i18n/navigation";
import {cn} from "@/lib/utils";
import {GlassButton} from "./ui/glass-button";
import {GlassCard} from "./ui/glass-card";
import {LocaleSwitch} from "./locale-switch";
import {ThemeSwitch} from "./theme-switch";
import {LoadingScreen} from "./loading-screen";

const sections = [
  {key: "overview", items: [{key: "dashboard", href: "/dashboard", icon: Gauge}]},
  {key: "business", items: [
    {key: "products", href: "/products", icon: Package2},
    {key: "categories", href: "/categories", icon: Tags}
  ]},
  {key: "finance", items: [
    {key: "revenue", icon: CircleDollarSign},
    {key: "costs", icon: WalletCards}
  ]},
  {key: "intelligence", items: [
    {key: "simulation", icon: ChartNoAxesCombined},
    {key: "assistant", icon: Bot}
  ]},
  {key: "settingsSection", items: [{key: "settings", icon: Settings}]}
] as const;

export function DashboardShell({children}: {children: ReactNode}) {
  const {authenticated, hydrated, logout} = useAuth();
  const profile = useBusinessProfile();
  const router = useRouter();
  const pathname = usePathname();
  const t = useTranslations("Navigation");
  const common = useTranslations("Common");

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
            {sections.map((section) => (
              <div key={section.key} className="mb-6">
                <p className="mb-2 px-3 text-[10px] font-bold uppercase tracking-[0.18em] text-[var(--muted-foreground)]">{t(section.key)}</p>
                <div className="space-y-1">
                  {section.items.map((item) => <NavItem key={item.key} item={item} active={"href" in item && pathname === item.href} label={t(item.key)} soon={t("soon")} />)}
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
        <MobileLink href="/products" icon={Package2} label={t("products")} active={pathname === "/products"} />
        <MobileLink href="/categories" icon={Tags} label={t("categories")} active={pathname === "/categories"} />
        <button type="button" disabled className="flex flex-col items-center gap-1 rounded-2xl px-2 py-2 text-[10px] text-[var(--muted-foreground)]"><Settings className="size-5" />{t("settings")}</button>
      </GlassCard>
    </div>
  );
}

function NavItem({item, active, label, soon}: {item: {readonly href?: string; readonly icon: typeof Boxes}; active: boolean; label: string; soon: string}) {
  const Icon = item.icon;
  const classes = cn("flex w-full items-center gap-3 rounded-2xl px-3 py-2.5 text-sm transition", active ? "bg-[var(--primary-soft)] font-semibold text-[var(--primary)]" : "text-[var(--muted-foreground)] hover:bg-[var(--surface-strong)] hover:text-[var(--foreground)]");
  if (item.href) return <Link href={item.href} className={classes}><Icon className="size-4" />{label}</Link>;
  return <button type="button" disabled className={cn(classes, "cursor-not-allowed opacity-55")}><Icon className="size-4" />{label}<span className="ms-auto text-[9px] uppercase">{soon}</span></button>;
}

function MobileLink({href, icon: Icon, label, active}: {href: "/dashboard" | "/products" | "/categories"; icon: typeof Boxes; label: string; active: boolean}) {
  return <Link href={href} className={cn("flex flex-col items-center gap-1 rounded-2xl px-2 py-2 text-[10px]", active ? "bg-[var(--primary-soft)] font-semibold text-[var(--primary)]" : "text-[var(--muted-foreground)]")}><Icon className="size-5" />{label}</Link>;
}
