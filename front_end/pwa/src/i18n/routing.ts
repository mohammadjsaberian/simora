import {defineRouting} from "next-intl/routing";

export const routing = defineRouting({
  locales: ["en-US", "fa-IR"],
  defaultLocale: "fa-IR",
  localePrefix: "always"
});

export type AppLocale = (typeof routing.locales)[number];
