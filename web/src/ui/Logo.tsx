/** Offerbase mark: a rounded coral tile with a rising check, plus the wordmark. */
export function Logo({ size = 32, wordmark = true }: { size?: number; wordmark?: boolean }) {
  return (
    <span className="inline-flex items-center gap-2.5 font-extrabold tracking-tight text-ink">
      <svg width={size} height={size} viewBox="0 0 32 32" aria-hidden="true" focusable="false">
        <rect width="32" height="32" rx="9" className="fill-brand" />
        <path d="M8.5 17.2l5 5L23.5 10.5" fill="none" className="stroke-on-brand" strokeWidth="3.4" strokeLinecap="round" strokeLinejoin="round" />
        <circle cx="24.5" cy="22.5" r="2.4" className="fill-sun" />
      </svg>
      {wordmark && <span className="text-lg">Offerbase</span>}
    </span>
  );
}
