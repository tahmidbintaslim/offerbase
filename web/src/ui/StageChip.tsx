import type { Status } from "../api/client";
import { cn } from "../lib/cn";
import { STAGE, statusLabel } from "../lib/stages";

export function StageChip({ status, className }: { status: Status; className?: string }) {
  return (
    <span className={cn("inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-bold", STAGE[status].chip, className)}>
      <span className={cn("size-1.5 rounded-full", STAGE[status].dot)} aria-hidden="true" />
      {statusLabel(status)}
    </span>
  );
}
