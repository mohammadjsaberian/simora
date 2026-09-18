"use client";

import {useTranslations} from "next-intl";

export function LoadingScreen() {
  const t = useTranslations("Common");
  return (
    <div className="grid min-h-[70dvh] place-items-center" role="status">
      <div className="flex flex-col items-center gap-4 text-[var(--muted-foreground)]">
        <span className="size-8 animate-spin rounded-full border-2 border-[var(--line)] border-t-[var(--primary)]" />
        <span className="text-sm">{t("loading")}</span>
      </div>
    </div>
  );
}
