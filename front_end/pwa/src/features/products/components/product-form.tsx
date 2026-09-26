"use client";

import {useEffect, useMemo, useState} from "react";
import {zodResolver} from "@hookform/resolvers/zod";
import {Calculator} from "lucide-react";
import {useFormatter, useTranslations} from "next-intl";
import {Controller, useForm, useWatch} from "react-hook-form";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {GlassForm, GlassFormField} from "@/components/ui/glass-form";
import {GlassInput} from "@/components/ui/glass-input";
import {MoneyInput} from "@/components/ui/money-input";
import {GlassModal} from "@/components/ui/glass-modal";
import {GlassSelect} from "@/components/ui/glass-select";
import {Textarea} from "@/components/ui/textarea";
import {useCategories} from "@/features/categories/hooks/use-categories";
import {isIrr, moneyFromApi, moneyToApi, normalizeMoneyText} from "@/lib/money";
import {ApiError} from "@/services/api-client";
import {useCreateProduct, useUpdateProduct} from "../hooks/use-products";
import {createProductSchema, type ProductFormValues} from "../schemas/product-schema";
import type {Product, ProductInput} from "../types/product";

const emptyValues: ProductFormValues = {
  name: "", description: "", categoryId: 0, unitPrice: 0, unitCost: 0, status: "ACTIVE"
};

export function ProductForm({open, onOpenChange, product, currency}: {open: boolean; onOpenChange(open: boolean): void; product?: Product; currency?: string}) {
  const t = useTranslations("Products");
  const common = useTranslations("Common");
  const moneyT = useTranslations("MoneyInput");
  const format = useFormatter();
  const categories = useCategories();
  const [submitError, setSubmitError] = useState("");
  const createMutation = useCreateProduct();
  const updateMutation = useUpdateProduct();
  const schema = useMemo(() => createProductSchema({
    nameRequired: t("nameRequired"), nameTooLong: t("nameTooLong"),
    categoryRequired: t("categoryRequired"), amountInvalid: t("amountInvalid")
  }, currency), [currency, t]);

  const {register, handleSubmit, reset, control, formState: {errors, isSubmitting}} = useForm<ProductFormValues>({
    resolver: zodResolver(schema),
    defaultValues: emptyValues
  });
  const [unitPrice = 0, unitCost = 0] = useWatch({control, name: ["unitPrice", "unitCost"]});
  const margin = unitPrice - unitCost;

  useEffect(() => {
    reset(product ? {
      name: product.name, description: product.description ?? "", categoryId: product.categoryId,
      unitPrice: moneyFromApi(product.unitPrice, currency) ?? 0, unitCost: moneyFromApi(product.unitCost, currency) ?? 0, status: product.status
    } : {...emptyValues, categoryId: categories.data?.[0]?.id ?? 0});
  }, [categories.data, currency, product, open, reset]);

  function handleOpenChange(nextOpen: boolean) {
    if (nextOpen) setSubmitError("");
    onOpenChange(nextOpen);
  }

  const onSubmit = handleSubmit(async (values) => {
    setSubmitError("");
    const unitPrice = moneyToApi(values.unitPrice, currency);
    const unitCost = moneyToApi(values.unitCost, currency);
    if (unitPrice === null || unitCost === null) {setSubmitError(t("amountInvalid")); return;}
    const input: ProductInput = {...values, unitPrice, unitCost, description: values.description || null};
    try {
      if (product) await updateMutation.mutateAsync({id: product.id, input});
      else await createMutation.mutateAsync(input);
      onOpenChange(false);
    } catch (error) {
      setSubmitError(error instanceof ApiError ? error.message : t("mutationError"));
    }
  });

  return (
    <GlassModal
      open={open}
      onOpenChange={handleOpenChange}
      closeLabel={common("close")}
      title={product ? t("editTitle") : t("createTitle")}
      description={product ? t("editSubtitle") : t("createSubtitle")}
    >
      <GlassForm className="mt-7" onSubmit={onSubmit} noValidate>
        <div>
          <p className="mb-4 text-xs font-bold uppercase tracking-[0.14em] text-[var(--primary)]">{t("basicInformation")}</p>
          <div className="space-y-5">
            <GlassFormField label={t("name")} error={errors.name?.message}>
              <GlassInput autoFocus placeholder={t("namePlaceholder")} aria-invalid={Boolean(errors.name)} {...register("name")} />
            </GlassFormField>
            <GlassFormField label={t("category")} error={errors.categoryId?.message}>
              <GlassSelect disabled={!categories.data?.length} {...register("categoryId", {valueAsNumber: true})}>
                <option value={0}>{categories.data?.length ? t("selectCategory") : t("noCategories")}</option>
                {categories.data?.map((category) => <option key={category.id} value={category.id}>{category.name}</option>)}
              </GlassSelect>
            </GlassFormField>
            <GlassFormField label={t("description")}>
              <Textarea placeholder={t("descriptionPlaceholder")} {...register("description")} />
            </GlassFormField>
          </div>
        </div>

        <div className="border-t border-[var(--line)] pt-6">
          <p className="mb-4 text-xs font-bold uppercase tracking-[0.14em] text-[var(--primary)]">{t("pricing")}</p>
          <div className="grid gap-3 sm:grid-cols-2">
            <GlassFormField label={t("sellingPrice")} error={errors.unitPrice?.message}>
              <Controller control={control} name="unitPrice" render={({field}) => <MoneyInput currency={currency} min="0" step="1" value={Number.isNaN(field.value) ? "" : field.value} onValueChange={(value) => field.onChange(value === "" ? Number.NaN : Number(normalizeMoneyText(value)))} aria-invalid={Boolean(errors.unitPrice)} />} />
            </GlassFormField>
            <GlassFormField label={t("productionCost")} error={errors.unitCost?.message}>
              <Controller control={control} name="unitCost" render={({field}) => <MoneyInput currency={currency} min="0" step="1" value={Number.isNaN(field.value) ? "" : field.value} onValueChange={(value) => field.onChange(value === "" ? Number.NaN : Number(normalizeMoneyText(value)))} aria-invalid={Boolean(errors.unitCost)} />} />
            </GlassFormField>
          </div>
          {!isIrr(currency) && <p className="mt-2 text-xs leading-5 text-[var(--muted-foreground)]">{t("minorUnitHint")}</p>}
          <GlassCard className="mt-4 flex items-center justify-between p-4">
            <div className="flex items-center gap-3"><span className="grid size-10 place-items-center rounded-xl bg-[var(--primary-soft)] text-[var(--primary)]"><Calculator className="size-4" /></span><div><p className="text-xs text-[var(--muted-foreground)]">{t("grossMargin")}</p><p className="mt-1 font-bold text-[var(--secondary)]">{isIrr(currency) ? moneyT("amount", {value: format.number(margin, {maximumFractionDigits: 1})}) : format.number(margin, {maximumFractionDigits: 0})}</p></div></div>
            <span className="text-xs text-[var(--muted-foreground)]">{t("calculatedLive")}</span>
          </GlassCard>
        </div>

        <GlassFormField label={t("status")}>
          <GlassSelect {...register("status")}><option value="ACTIVE">{t("active")}</option><option value="INACTIVE">{t("inactive")}</option></GlassSelect>
        </GlassFormField>
        {submitError && <p role="alert" className="rounded-2xl bg-[var(--danger-soft)] px-4 py-3 text-sm text-[var(--danger)]">{submitError}</p>}
        <div className="flex gap-3 pt-2">
          <GlassButton type="button" variant="secondary" className="flex-1" onClick={() => onOpenChange(false)}>{common("cancel")}</GlassButton>
          <GlassButton type="submit" className="flex-1" disabled={isSubmitting || !categories.data?.length}>{isSubmitting ? common("saving") : common("save")}</GlassButton>
        </div>
      </GlassForm>
    </GlassModal>
  );
}
