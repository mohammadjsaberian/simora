import type {SelectHTMLAttributes} from "react";
import {cn} from "@/lib/utils";

export function GlassSelect({className, ...props}: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select
      className={cn(
        "h-12 w-full rounded-2xl border border-[var(--line)] bg-[var(--input)] px-4 text-base text-[var(--foreground)] outline-none transition focus:border-[var(--primary)] focus:ring-4 focus:ring-[var(--primary-soft)] disabled:opacity-50",
        className
      )}
      {...props}
    />
  );
}
