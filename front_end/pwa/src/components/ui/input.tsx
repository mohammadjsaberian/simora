import * as React from "react";
import {cn} from "@/lib/utils";

export function Input({className, ...props}: React.InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      className={cn(
        "h-12 w-full rounded-2xl border border-[var(--line)] bg-[var(--input)] px-4 text-base text-[var(--foreground)] outline-none transition placeholder:text-[var(--muted-foreground)]/70 focus:border-[var(--primary)] focus:ring-4 focus:ring-[var(--primary-soft)] disabled:opacity-50",
        className
      )}
      {...props}
    />
  );
}
