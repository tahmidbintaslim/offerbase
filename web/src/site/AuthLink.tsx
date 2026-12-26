// Sign-in/sign-up links. The static demo (VITE_APP_URL set) sends people to the real app instead.
import type { ReactNode } from "react";
import { Link } from "react-router";

const APP_URL = import.meta.env.VITE_APP_URL as string | undefined;

export function AuthLink({ to, className, children }: { to: "/sign-in" | "/sign-up"; className?: string; children: ReactNode }) {
  return APP_URL ? (
    <a href={APP_URL.replace(/\/$/, "") + to} className={className}>
      {children}
    </a>
  ) : (
    // Full page load: Clarity, loaded on the public page, must not carry over into the signed-in app.
    <Link to={to} reloadDocument className={className}>
      {children}
    </Link>
  );
}
