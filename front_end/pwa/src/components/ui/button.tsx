import * as React from "react";
import {Slot} from "@radix-ui/react-slot";
import {cva, type VariantProps} from "class-variance-authority";
import {cn} from "@/lib/utils";

const buttonVariants = cva(
  "inline-flex min-h-11 items-center justify-center gap-2 rounded-2xl px-4 text-sm font-semibold transition-all duration-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--ring)] disabled:pointer-events-none disabled:opacity-50 active:scale-[0.98]",
  {
    variants: {
      variant: {
        default: "bg-[var(--primary)] text-white shadow-[0_10px_30px_-12px_var(--primary)] hover:brightness-105",
        secondary: "border border-[var(--line)] bg-[var(--surface)] text-[var(--foreground)] hover:bg-[var(--surface-strong)]",
        ghost: "text-[var(--muted-foreground)] hover:bg-[var(--surface)] hover:text-[var(--foreground)]",
        danger: "bg-[var(--danger-soft)] text-[var(--danger)] hover:brightness-95"
      },
      size: {
        default: "h-11",
        icon: "size-11 shrink-0 p-0",
        sm: "min-h-9 rounded-xl px-3"
      }
    },
    defaultVariants: {variant: "default", size: "default"}
  }
);

export interface ButtonProps
  extends React.ButtonHTMLAttributes<HTMLButtonElement>,
    VariantProps<typeof buttonVariants> {
  asChild?: boolean;
}

export function Button({className, variant, size, asChild = false, ...props}: ButtonProps) {
  const Component = asChild ? Slot : "button";
  return <Component className={cn(buttonVariants({variant, size}), className)} {...props} />;
}
