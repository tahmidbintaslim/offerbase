import { forwardRef, useId, type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes, type TextareaHTMLAttributes } from "react";
import { cn } from "../lib/cn";

/** hideLabel keeps the label for screen readers but hides it visually. */
type Common = { label: string; hint?: string; error?: string; hideLabel?: boolean };

function Wrap({ id, label, hint, error, hideLabel, children }: Common & { id: string; children: ReactNode }) {
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <label htmlFor={id} className={hideLabel ? "sr-only" : "label"}>
        {label}
      </label>
      {children}
      {hint && <small id={`${id}-hint`} className="text-xs text-muted">{hint}</small>}
      {error && <small id={`${id}-error`} className="text-xs text-danger">{error}</small>}
    </div>
  );
}

const described = (id: string, { hint, error }: Common) => [hint && `${id}-hint`, error && `${id}-error`].filter(Boolean).join(" ") || undefined;

/** Labelled input; hint and error are linked via aria-describedby. */
export function Field({ label, hint, error, hideLabel, className, ...rest }: Common & InputHTMLAttributes<HTMLInputElement>) {
  const id = useId();
  return (
    <Wrap id={id} label={label} hint={hint} error={error} hideLabel={hideLabel}>
      <input id={id} className={cn("input", className)} aria-invalid={!!error || undefined} aria-describedby={described(id, { label, hint, error })} {...rest} />
    </Wrap>
  );
}

export function TextArea({ label, hint, error, hideLabel, className, ...rest }: Common & TextareaHTMLAttributes<HTMLTextAreaElement>) {
  const id = useId();
  return (
    <Wrap id={id} label={label} hint={hint} error={error} hideLabel={hideLabel}>
      <textarea id={id} className={cn("input min-h-28 resize-y", className)} aria-invalid={!!error || undefined} aria-describedby={described(id, { label, hint, error })} {...rest} />
    </Wrap>
  );
}

export const Select = forwardRef<HTMLSelectElement, Common & SelectHTMLAttributes<HTMLSelectElement>>(function Select(
  { label, hint, error, hideLabel, className, ...rest },
  ref,
) {
  const id = useId();
  return (
    <Wrap id={id} label={label} hint={hint} error={error} hideLabel={hideLabel}>
      <select ref={ref} id={id} className={cn("input", className)} aria-describedby={described(id, { label, hint, error })} {...rest} />
    </Wrap>
  );
});
