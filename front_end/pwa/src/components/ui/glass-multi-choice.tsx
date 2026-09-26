import {Check} from "lucide-react";
import {cn} from "@/lib/utils";

export interface MultiChoiceOption {
  value: string;
  label: string;
}

interface GlassMultiChoiceProps {
  options: MultiChoiceOption[];
  value: string[];
  onValueChange(value: string[]): void;
  ariaLabel?: string;
  maxSelections?: number;
}

interface GlassChoiceCardProps {
  label: string;
  selected: boolean;
  onClick(): void;
  description?: string;
  disabled?: boolean;
}

export function GlassChoiceCard({label, selected, onClick, description, disabled}: GlassChoiceCardProps) {
  return (
    <button
      type="button"
      aria-pressed={selected}
      disabled={disabled}
      onClick={onClick}
      className={cn(
        "flex min-h-16 w-full items-start gap-3 rounded-2xl border px-4 py-3 text-start font-semibold outline-none backdrop-blur-xl transition-all duration-200 focus-visible:ring-2 focus-visible:ring-[var(--ring)] active:scale-[0.99] disabled:cursor-not-allowed disabled:opacity-45",
        selected
          ? "border-[var(--primary)] bg-[var(--primary-soft)] text-[var(--primary)] shadow-[0_12px_32px_-24px_var(--primary)]"
          : "border-[var(--line)] bg-[var(--surface)] text-[var(--foreground)] hover:border-[var(--primary)] hover:bg-[var(--surface-strong)]"
      )}
    >
      <span
        aria-hidden="true"
        className={cn(
          "grid size-6 shrink-0 place-items-center rounded-lg border transition-colors",
          selected ? "border-[var(--primary)] bg-[var(--primary)] text-white" : "border-[var(--line)] bg-[var(--input)] text-transparent"
        )}
      >
        <Check className="size-4" strokeWidth={3} />
      </span>
      <span>
        <span className="block">{label}</span>
        {description && <span className={cn("mt-1 block text-sm font-normal leading-6", selected ? "text-[var(--primary)]" : "text-[var(--muted-foreground)]")}>{description}</span>}
      </span>
    </button>
  );
}

export function toggleMultiChoiceValue(value: string[], item: string) {
  return value.includes(item) ? value.filter((entry) => entry !== item) : [...value, item];
}

export function GlassMultiChoice({options, value, onValueChange, ariaLabel, maxSelections}: GlassMultiChoiceProps) {
  return (
    <div role="group" aria-label={ariaLabel} className="grid gap-3 sm:grid-cols-2">
      {options.map((option) => {
        const selected = value.includes(option.value);
        const atLimit = Boolean(maxSelections && value.length >= maxSelections);
        return (
          <GlassChoiceCard
            key={option.value}
            label={option.label}
            selected={selected}
            disabled={!selected && atLimit}
            onClick={() => onValueChange(toggleMultiChoiceValue(value, option.value))}
          />
        );
      })}
    </div>
  );
}
