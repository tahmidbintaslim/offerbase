import type { ReactNode } from "react";
import type { UseQueryResult } from "@tanstack/react-query";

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
  if (query.isPending) return <p className="muted" aria-live="polite">Loading…</p>;
  if (query.isError)
    return (
      <div role="alert" className="error">
        <p>{query.error.message}</p>
        <button type="button" onClick={() => query.refetch()}>
          Try again
        </button>
      </div>
    );
  if (isEmpty?.(query.data)) return <div className="empty">{empty}</div>;
  return <>{children(query.data)}</>;
}
