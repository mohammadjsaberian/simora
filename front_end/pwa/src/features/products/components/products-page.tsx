"use client";

import {useEffect, useMemo, useState} from "react";
import {PackageOpen, Plus, RefreshCw} from "lucide-react";
import {useTranslations} from "next-intl";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {LoadingScreen} from "@/components/loading-screen";
import {useBusinessProfile} from "@/features/business/hooks";
import {useCategories} from "@/features/categories/hooks/use-categories";
import {usePlatform} from "@/platform/platform-provider";
import {useProducts} from "../hooks/use-products";
import type {Product} from "../types/product";
import {DeleteProductDialog} from "./delete-product-dialog";
import {ProductCard} from "./product-card";
import {ProductForm} from "./product-form";

export function ProductsPage() {
  const t = useTranslations("Products");
  const {data: products, isPending, isError, refetch} = useProducts();
  const categories = useCategories();
  const profile = useBusinessProfile();
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Product>();
  const [deleting, setDeleting] = useState<Product>();
  const platform = usePlatform();
  const categoryNames = useMemo(() => new Map(categories.data?.map((category) => [category.id, category.name]) ?? []), [categories.data]);

  useEffect(() => {
    if (window.location.hash !== "#new") return;
    queueMicrotask(() => {
      setEditing(undefined);
      setFormOpen(true);
      history.replaceState(null, "", window.location.pathname);
    });
  }, []);

  function create() {
    platform.haptic("light");
    setEditing(undefined);
    setFormOpen(true);
  }

  return (
    <div>
      <div className="mb-8 flex flex-col items-start justify-between gap-5 sm:flex-row sm:items-end">
        <div className="max-w-2xl">
          <p className="mb-2 text-xs font-semibold uppercase tracking-[0.16em] text-[var(--primary)]">{t("eyebrow")}</p>
          <h1 className="text-3xl font-bold tracking-tight sm:text-4xl">{t("title")}</h1>
          <p className="mt-3 max-w-xl leading-7 text-[var(--muted-foreground)]">{t("subtitle")}</p>
        </div>
        <GlassButton onClick={create}><Plus className="size-4" />{t("add")}</GlassButton>
      </div>

      {isPending && <LoadingScreen />}

      {isError && (
        <GlassCard className="grid min-h-64 place-items-center p-8 text-center">
          <div>
            <p className="font-semibold">{t("loadError")}</p>
            <GlassButton variant="secondary" className="mt-5" onClick={() => void refetch()}><RefreshCw className="size-4" />{t("retry")}</GlassButton>
          </div>
        </GlassCard>
      )}

      {products?.length === 0 && (
        <GlassCard className="grid min-h-80 place-items-center p-8 text-center">
          <div className="max-w-sm">
            <span className="mx-auto grid size-14 place-items-center rounded-2xl bg-[var(--primary-soft)] text-[var(--primary)]"><PackageOpen className="size-6" /></span>
            <h2 className="mt-5 text-xl font-bold">{t("emptyTitle")}</h2>
            <p className="mt-2 leading-7 text-[var(--muted-foreground)]">{t("emptyBody")}</p>
            <GlassButton className="mt-6" onClick={create}><Plus className="size-4" />{t("emptyAction")}</GlassButton>
          </div>
        </GlassCard>
      )}

      {products && products.length > 0 && (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {products.map((product) => (
            <ProductCard
              key={product.id}
              product={product}
              currency={profile.data?.currency}
              categoryName={categoryNames.get(product.categoryId) ?? t("uncategorized")}
              onEdit={() => { setEditing(product); setFormOpen(true); }}
              onDelete={() => setDeleting(product)}
            />
          ))}
        </div>
      )}

      <ProductForm open={formOpen} onOpenChange={setFormOpen} product={editing} currency={profile.data?.currency} />
      <DeleteProductDialog product={deleting} onOpenChange={(open) => { if (!open) setDeleting(undefined); }} />
    </div>
  );
}
