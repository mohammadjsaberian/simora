"use client";

import {Pencil, Trash2} from "lucide-react";
import {useFormatter, useTranslations} from "next-intl";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {isIrr, moneyFromApi} from "@/lib/money";
import type {Product} from "../types/product";

export function ProductCard({product, categoryName, currency, onEdit, onDelete}: {product: Product; categoryName: string; currency?: string; onEdit(): void; onDelete(): void}) {
  const t = useTranslations("Products");
  const common = useTranslations("Common");
  const moneyT = useTranslations("MoneyInput");
  const format = useFormatter();
  const number = (value: number) => {const amount = moneyFromApi(value, currency); if (amount === null) return "—"; return isIrr(currency) ? moneyT("amount", {value: format.number(amount, {maximumFractionDigits: 1})}) : format.number(amount, {maximumFractionDigits: 0});};

  return (
    <GlassCard className="group p-5 transition duration-300 hover:-translate-y-0.5 hover:shadow-[0_28px_80px_-45px_rgba(64,58,120,.55)]">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <span className="rounded-full bg-[var(--primary-soft)] px-3 py-1 text-xs font-semibold text-[var(--primary)]">{categoryName || t("uncategorized")}</span>
            <span className={product.status === "ACTIVE" ? "rounded-full bg-emerald-500/10 px-3 py-1 text-xs font-semibold text-emerald-600 dark:text-emerald-300" : "rounded-full bg-slate-500/10 px-3 py-1 text-xs font-semibold text-[var(--muted-foreground)]"}>
              {product.status === "ACTIVE" ? t("active") : t("inactive")}
            </span>
          </div>
          <h2 className="truncate text-lg font-bold tracking-tight">{product.name}</h2>
          {product.description && <p className="mt-2 line-clamp-2 text-sm leading-6 text-[var(--muted-foreground)]">{product.description}</p>}
        </div>
        <div className="flex shrink-0 gap-1">
          <GlassButton variant="ghost" size="icon" aria-label={`${common("edit")} ${product.name}`} onClick={onEdit}><Pencil className="size-4" /></GlassButton>
          <GlassButton variant="ghost" size="icon" className="hover:text-[var(--danger)]" aria-label={`${common("delete")} ${product.name}`} onClick={onDelete}><Trash2 className="size-4" /></GlassButton>
        </div>
      </div>

      <div className="mt-5 grid grid-cols-3 gap-2 border-t border-[var(--line)] pt-4">
        <Metric label={t("price")} value={number(product.unitPrice)} />
        <Metric label={t("cost")} value={number(product.unitCost)} />
        <Metric label={t("margin")} value={number(product.unitPrice - product.unitCost)} accent />
      </div>
    </GlassCard>
  );
}

function Metric({label, value, accent = false}: {label: string; value: string; accent?: boolean}) {
  return (
    <div className="min-w-0">
      <p className="text-[10px] text-[var(--muted-foreground)] sm:text-xs">{label}</p>
      <p className={accent ? "mt-1 truncate text-sm font-bold text-[var(--secondary)]" : "mt-1 truncate text-sm font-bold"}>{value}</p>
    </div>
  );
}
