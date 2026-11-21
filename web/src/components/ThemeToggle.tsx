import { Monitor, Moon, Sun } from "lucide-react";
import { cn } from "../lib/cn";
import { useTheme, type ThemeChoice } from "../lib/theme";

const OPTIONS: [ThemeChoice, string, typeof Sun][] = [
  ["light", "Light theme", Sun],
  ["dark", "Dark theme", Moon],
  ["system", "Match device theme", Monitor],
];

export function ThemeToggle({ className }: { className?: string }) {
  const { choice, set } = useTheme();
  return (
    <div role="radiogroup" aria-label="Theme" className={cn("inline-flex rounded-xl border border-line bg-sunk p-0.5", className)}>
      {OPTIONS.map(([value, label, Icon]) => (
        <button
          key={value}
          type="button"
          role="radio"
          aria-checked={choice === value}
          aria-label={label}
          title={label}
          onClick={() => set(value)}
          className={cn("inline-flex size-8 items-center justify-center rounded-[10px] text-muted transition-colors", choice === value && "bg-surface text-ink shadow-sm")}
        >
          <Icon size={16} aria-hidden="true" />
        </button>
      ))}
    </div>
  );
}
