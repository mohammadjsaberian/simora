"use client";

import {Languages} from "lucide-react";
import {useLocale, useTranslations} from "next-intl";
import {usePathname, useRouter} from "@/i18n/navigation";
import {Button} from "./ui/button";

export function LocaleSwitch() {
  const locale = useLocale();
  const t = useTranslations("Common");
  const pathname = usePathname();
  const router = useRouter();
  const nextLocale = locale === "fa-IR" ? "en-US" : "fa-IR";

  return (
    <Button variant="ghost" className="px-3" onClick={() => router.replace(pathname, {locale: nextLocale})} aria-label={t("switchLanguage")}>
      <Languages className="size-4" />
      <span className="text-xs">{t("switchLanguage")}</span>
    </Button>
  );
}
