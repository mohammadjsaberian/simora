"use client";

import {useEffect, useState} from "react";
import {useTranslations} from "next-intl";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassForm, GlassFormField} from "@/components/ui/glass-form";
import {GlassInput} from "@/components/ui/glass-input";
import {GlassModal} from "@/components/ui/glass-modal";
import {ApiError} from "@/services/api-client";
import {useCreateCategory, useUpdateCategory} from "../hooks/use-categories";
import type {Category} from "../types/category";

export function CategoryForm({open, category, onOpenChange}: {open: boolean; category?: Category; onOpenChange(open: boolean): void}) {
  const t = useTranslations("Categories");
  const common = useTranslations("Common");
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const create = useCreateCategory();
  const update = useUpdateCategory();
  const pending = create.isPending || update.isPending;

  useEffect(() => {
    queueMicrotask(() => setName(category?.name ?? ""));
  }, [category, open]);

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    const normalized = name.trim();
    if (!normalized || normalized.length > 100) return setError(t("nameError"));
    setError("");
    try {
      if (category) await update.mutateAsync({id: category.id, name: normalized});
      else await create.mutateAsync(normalized);
      onOpenChange(false);
    } catch (cause) {
      setError(cause instanceof ApiError ? cause.message : t("saveError"));
    }
  }

  return (
    <GlassModal open={open} onOpenChange={onOpenChange} closeLabel={common("close")} title={category ? t("editTitle") : t("createTitle")} description={t("formSubtitle")}>
      <GlassForm className="mt-7" onSubmit={submit}>
        <GlassFormField label={t("name")} error={error || undefined}>
          <GlassInput autoFocus value={name} onChange={(event) => setName(event.target.value)} placeholder={t("namePlaceholder")} />
        </GlassFormField>
        <div className="flex gap-3 pt-2"><GlassButton type="button" variant="secondary" className="flex-1" onClick={() => onOpenChange(false)}>{common("cancel")}</GlassButton><GlassButton type="submit" className="flex-1" disabled={pending}>{pending ? common("saving") : common("save")}</GlassButton></div>
      </GlassForm>
    </GlassModal>
  );
}
