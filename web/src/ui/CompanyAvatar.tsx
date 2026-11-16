import { cn } from "../lib/cn";
import { avatarClass } from "../lib/stages";

/** Coloured initial for a company; we don't fetch third-party logos (privacy + CSP). */
export function CompanyAvatar({ name, size = "md" }: { name: string; size?: "md" | "lg" }) {
  return (
    <span aria-hidden="true" className={cn("inline-flex shrink-0 items-center justify-center rounded-xl font-extrabold", size === "lg" ? "size-12 text-xl" : "size-9 text-sm", avatarClass(name))}>
      {(name.trim()[0] ?? "?").toUpperCase()}
    </span>
  );
}
