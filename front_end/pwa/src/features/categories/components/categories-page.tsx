"use client";

import {useState} from "react";
import {Pencil, Plus, Tags, Trash2} from "lucide-react";
import {useTranslations} from "next-intl";
import {LoadingScreen} from "@/components/loading-screen";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {GlassModal} from "@/components/ui/glass-modal";
import {ApiError} from "@/services/api-client";
import {useCategories, useDeleteCategory} from "../hooks/use-categories";
import type {Category} from "../types/category";
import {CategoryForm} from "./category-form";

export function CategoriesPage() {
  const t = useTranslations("Categories");
  const common = useTranslations("Common");
  const categories = useCategories();
  const remove = useDeleteCategory();
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Category>();
  const [deleting, setDeleting] = useState<Category>();
  const [deleteError, setDeleteError] = useState("");

  async function confirmDelete() {
    if (!deleting) return;
    setDeleteError("");
    try {
      await remove.mutateAsync(deleting.id);
      setDeleting(undefined);
    } catch (error) {
      setDeleteError(error instanceof ApiError ? error.message : t("deleteError"));
    }
  }

  return (
    <div>
      <div className="mb-8 flex flex-col items-start justify-between gap-5 sm:flex-row sm:items-end">
        <div className="max-w-2xl"><p className="mb-2 text-xs font-semibold uppercase tracking-[0.16em] text-[var(--primary)]">{t("eyebrow")}</p><h1 className="text-3xl font-bold tracking-tight sm:text-4xl">{t("title")}</h1><p className="mt-3 leading-7 text-[var(--muted-foreground)]">{t("subtitle")}</p></div>
        <GlassButton onClick={() => {setEditing(undefined); setFormOpen(true);}}><Plus className="size-4" />{t("add")}</GlassButton>
      </div>

      {categories.isPending && <LoadingScreen />}
      {categories.isError && <GlassCard className="p-8 text-center"><p>{t("loadError")}</p><GlassButton variant="secondary" className="mt-5" onClick={() => void categories.refetch()}>{t("retry")}</GlassButton></GlassCard>}
      {categories.data?.length === 0 && <GlassCard className="grid min-h-72 place-items-center p-8 text-center"><div><span className="mx-auto grid size-14 place-items-center rounded-2xl bg-[var(--primary-soft)] text-[var(--primary)]"><Tags className="size-6" /></span><h2 className="mt-5 text-xl font-bold">{t("emptyTitle")}</h2><p className="mt-2 text-[var(--muted-foreground)]">{t("emptyBody")}</p></div></GlassCard>}
      {categories.data && categories.data.length > 0 && <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">{categories.data.map((category) => <GlassCard key={category.id} className="flex items-center justify-between gap-3 p-4"><div className="flex min-w-0 items-center gap-3"><span className="grid size-10 shrink-0 place-items-center rounded-xl bg-[var(--primary-soft)] text-[var(--primary)]"><Tags className="size-4" /></span><p className="truncate font-semibold">{category.name}</p></div><div className="flex"><GlassButton variant="ghost" size="icon" aria-label={`${common("edit")} ${category.name}`} onClick={() => {setEditing(category); setFormOpen(true);}}><Pencil className="size-4" /></GlassButton><GlassButton variant="ghost" size="icon" className="hover:text-[var(--danger)]" aria-label={`${common("delete")} ${category.name}`} onClick={() => setDeleting(category)}><Trash2 className="size-4" /></GlassButton></div></GlassCard>)}</div>}

      <CategoryForm open={formOpen} category={editing} onOpenChange={setFormOpen} />
      <GlassModal open={Boolean(deleting)} onOpenChange={(open) => {if (!open) setDeleting(undefined);}} closeLabel={common("close")} title={t("deleteTitle", {name: deleting?.name ?? ""})} description={t("deleteBody")}>
        {deleteError && <p role="alert" className="mt-5 rounded-2xl bg-[var(--danger-soft)] px-4 py-3 text-sm text-[var(--danger)]">{deleteError}</p>}
        <div className="mt-7 flex gap-3"><GlassButton variant="secondary" className="flex-1" onClick={() => setDeleting(undefined)}>{common("cancel")}</GlassButton><GlassButton variant="danger" className="flex-1" disabled={remove.isPending} onClick={() => void confirmDelete()}>{remove.isPending ? t("deleting") : common("delete")}</GlassButton></div>
      </GlassModal>
    </div>
  );
}
