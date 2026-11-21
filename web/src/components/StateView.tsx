import type { ReactNode } from "react";
import type { UseQueryResult } from "@tanstack/react-query";
import { Button } from "../ui/Button";

/** Renders the loading, error, empty and success states of a query consistently. */
export function StateView<T>({
  query,
  isEmpty,
  empty,
  children,
}: {
  query: UseQueryResult<T>;
  isEmpty?: (data: T) => boolean;
  empty?: ReactNode;
  children: (data: T) => ReactNode;
}) {
  if (query.isPending) return <p className="text-muted" aria-live="polite">Loading…</p>;
  if (query.isError)
    return (
      <div role="alert" className="card flex flex-wrap items-center gap-3 p-4 text-danger">
        <p>{query.error.message}</p>
        <Button onClick={() => query.refetch()}>Try again</Button>
      </div>
    );
  if (isEmpty?.(query.data)) return <div className="rounded-(--radius-card) border border-dashed border-line-strong bg-sunk p-8 text-center text-muted">{empty}</div>;
  return <>{children(query.data)}</>;
}
