"use client";

import {Moon, Sun} from "lucide-react";
import {useTheme} from "next-themes";
import {useTranslations} from "next-intl";
import {Button} from "./ui/button";

export function ThemeSwitch() {
  const {resolvedTheme, setTheme} = useTheme();
  const t = useTranslations("Common");
  const dark = resolvedTheme === "dark";
  return (
    <Button variant="ghost" size="icon" onClick={() => setTheme(dark ? "light" : "dark")} aria-label={dark ? t("lightMode") : t("darkMode")}>
      <Sun className="hidden size-5 dark:block" />
      <Moon className="size-5 dark:hidden" />
    </Button>
  );
}
