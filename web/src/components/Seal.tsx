/** Verified evidence wears the foil seal (authored rosette + check); unverified shows an empty dashed ring. */
const ROSETTE = "M12.00 -0.10 L13.10 0.85 L14.01 1.90 L15.25 1.28 L16.63 0.82 L17.28 2.12 L17.72 3.44 L19.11 3.34 L20.56 3.44 L20.66 4.89 L20.56 6.28 L21.88 6.72 L23.18 7.37 L22.72 8.75 L22.10 9.99 L23.15 10.90 L24.10 12.00 L23.15 13.10 L22.10 14.01 L22.72 15.25 L23.18 16.63 L21.88 17.28 L20.56 17.72 L20.66 19.11 L20.56 20.56 L19.11 20.66 L17.72 20.56 L17.28 21.88 L16.63 23.18 L15.25 22.72 L14.01 22.10 L13.10 23.15 L12.00 24.10 L10.90 23.15 L9.99 22.10 L8.75 22.72 L7.37 23.18 L6.72 21.88 L6.28 20.56 L4.89 20.66 L3.44 20.56 L3.34 19.11 L3.44 17.72 L2.12 17.28 L0.82 16.63 L1.28 15.25 L1.90 14.01 L0.85 13.10 L-0.10 12.00 L0.85 10.90 L1.90 9.99 L1.28 8.75 L0.82 7.37 L2.12 6.72 L3.44 6.28 L3.34 4.89 L3.44 3.44 L4.89 3.34 L6.28 3.44 L6.72 2.12 L7.37 0.82 L8.75 1.28 L9.99 1.90 L10.90 0.85Z";

export function Seal({ verified }: { verified: boolean }) {
  return verified ? (
    <span className="seal">
      <svg width="28" height="28" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
        <path d={ROSETTE} fill="var(--foil)" />
        <circle cx="12" cy="12" r="8.2" fill="none" stroke="var(--foil-ink)" strokeWidth="0.8" />
        <path d="M8.2 12.3l2.6 2.6 5-5.4" fill="none" stroke="var(--foil-ink)" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
      Verified
    </span>
  ) : (
    <span className="unsealed">Not verified</span>
  );
}
