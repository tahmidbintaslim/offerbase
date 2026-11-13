/** Offerbase mark: a foil seal with an O monogram, drawn as SVG so it stays crisp and CSP-safe. */
export function BrandMark({ size = 36 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 48 48" aria-hidden="true" focusable="false">
      <circle cx="24" cy="24" r="22" fill="none" stroke="currentColor" strokeWidth="2" />
      <circle cx="24" cy="24" r="18" fill="none" stroke="currentColor" strokeWidth="1" strokeDasharray="1.5 2.5" />
      <ellipse cx="24" cy="24" rx="8.5" ry="10.5" fill="none" stroke="currentColor" strokeWidth="3.2" />
      <path d="M24 7.5v3M24 37.5v3M7.5 24h3M37.5 24h3" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
    </svg>
  );
}
