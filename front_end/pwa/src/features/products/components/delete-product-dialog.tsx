"use client";

import {useState} from "react";
import {useTranslations} from "next-intl";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassModal} from "@/components/ui/glass-modal";
import {useDeleteProduct} from "../hooks/use-products";
import type {Product} from "../types/product";

export function DeleteProductDialog({product, onOpenChange}: {product?: Product; onOpenChange(open: boolean): void}) {
  const t = useTranslations("Products");
  const common = useTranslations("Common");
  const mutation = useDeleteProduct();
  const [failed, setFailed] = useState(false);

  async function remove() {
    if (!product) return;
    setFailed(false);
    try {
      await mutation.mutateAsync(product.id);
      onOpenChange(false);
    } catch {
      setFailed(true);
    }
  }

  return (
    <GlassModal open={Boolean(product)} onOpenChange={onOpenChange} closeLabel={common("close")} title={t("deleteTitle", {name: product?.name ?? ""})} description={t("deleteBody")}>
        {failed && <p role="alert" className="mt-5 rounded-2xl bg-[var(--danger-soft)] px-4 py-3 text-sm text-[var(--danger)]">{t("deleteError")}</p>}
        <div className="mt-7 flex gap-3">
          <GlassButton variant="secondary" className="flex-1" onClick={() => onOpenChange(false)}>{common("cancel")}</GlassButton>
          <GlassButton variant="danger" className="flex-1" disabled={mutation.isPending} onClick={remove}>{mutation.isPending ? t("deleting") : common("delete")}</GlassButton>
        </div>
    </GlassModal>
  );
}
