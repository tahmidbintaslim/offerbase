import { Icon } from "./Icon";

/** Verified evidence wears the foil seal; unverified shows an empty dashed ring. */
export function Seal({ verified }: { verified: boolean }) {
  return verified ? (
    <span className="seal">
      <Icon name="evidence" size={18} />
      Verified
    </span>
  ) : (
    <span className="unsealed">Not verified</span>
  );
}
