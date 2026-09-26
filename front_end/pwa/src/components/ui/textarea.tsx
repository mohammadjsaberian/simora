import * as React from "react";
import {cn} from "@/lib/utils";

export function Textarea({className, ...props}: React.TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return (
    <textarea
      className={cn(
        "min-h-24 w-full resize-none rounded-2xl border border-[var(--line)] bg-[var(--input)] px-4 py-3 text-base text-[var(--foreground)] outline-none transition placeholder:text-[var(--muted-foreground)]/70 focus:border-[var(--primary)] focus:ring-4 focus:ring-[var(--primary-soft)] disabled:opacity-50",
        className
      )}
      {...props}
    />
  );
}
