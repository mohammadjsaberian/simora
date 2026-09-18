import type {FormHTMLAttributes, ReactNode} from "react";
import {cn} from "@/lib/utils";
import {Label} from "./label";

export function GlassForm({className, ...props}: FormHTMLAttributes<HTMLFormElement>) {
  return <form className={cn("space-y-5", className)} {...props} />;
}

export function GlassFormField({label, error, hint, children}: {label: string; error?: string; hint?: string; children: ReactNode}) {
  return (
    <div>
      <Label>{label}</Label>
      {children}
      {hint && !error && <p className="mt-2 text-xs leading-5 text-[var(--muted-foreground)]">{hint}</p>}
      {error && <p className="mt-2 text-xs text-[var(--danger)]">{error}</p>}
    </div>
  );
}
