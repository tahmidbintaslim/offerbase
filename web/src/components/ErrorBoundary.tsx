// Last-resort screen: a render crash shows this instead of a blank page.
import { Component, type ReactNode } from "react";
import { reportError } from "../lib/monitoring";

export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  componentDidCatch(error: unknown) {
    console.error("Offerbase crashed", error);
    reportError(error); // hosted site only: the stack trace, without page data (see lib/monitoring.ts)
  }
  render() {
    if (!this.state.failed) return this.props.children;
    return (
      <main className="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-3 px-5">
        <h1 className="text-2xl font-extrabold">Something went wrong</h1>
        <p className="text-muted">This page hit an error. Your saved data is safe. Reloading usually fixes it.</p>
        <div className="flex gap-2">
          <button type="button" className="min-h-10 rounded-xl bg-brand px-4 font-semibold text-on-brand" onClick={() => location.reload()}>
            Reload
          </button>
          <a href="/" className="inline-flex min-h-10 items-center rounded-xl border border-line-strong px-4 font-semibold no-underline">
            Go home
          </a>
        </div>
      </main>
    );
  }
}
