import { forwardRef, type ButtonHTMLAttributes } from "react";
import { cn } from "../lib/cn";

const VARIANT = {
  primary: "bg-brand text-on-brand hover:bg-brand-hover border-transparent",
  secondary: "bg-surface text-ink border-line-strong hover:bg-sunk",
  ghost: "bg-transparent text-ink border-transparent hover:bg-sunk",
  danger: "bg-transparent text-danger border-transparent hover:bg-rejected-soft",
};

export const buttonClass = (variant: keyof typeof VARIANT = "secondary", size: "md" | "sm" | "icon" = "md") =>
  cn(
    "inline-flex items-center justify-center gap-2 rounded-xl border font-semibold transition-colors duration-150 disabled:opacity-55 aria-disabled:opacity-55 aria-disabled:cursor-not-allowed no-underline",
    size === "md" && "min-h-10 px-4 py-2",
    size === "sm" && "min-h-8 px-3 py-1 text-sm",
    size === "icon" && "size-10",
    VARIANT[variant],
  );

type Props = ButtonHTMLAttributes<HTMLButtonElement> & { variant?: keyof typeof VARIANT; size?: "md" | "sm" | "icon" };

export const Button = forwardRef<HTMLButtonElement, Props>(function Button({ variant, size, className, type = "button", ...rest }, ref) {
  return <button ref={ref} type={type} className={cn(buttonClass(variant, size), className)} {...rest} />;
});
