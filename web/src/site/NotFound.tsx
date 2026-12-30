import { Link } from "react-router";
import { useTitle } from "../lib/title";
import { buttonClass } from "../ui/Button";
import { Logo } from "../ui/Logo";

/** Any unknown address, signed in or not. "/" opens the app or the landing page. */
export function NotFound() {
  useTitle("Page not found");
  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col items-start justify-center gap-4 px-5">
      <Logo />
      <h1 className="text-3xl font-extrabold">Page not found</h1>
      <p className="text-muted">The link may be old or mistyped. Your saved jobs are safe.</p>
      <Link to="/" className={buttonClass("primary")}>
        Go to Offerbase
      </Link>
    </main>
  );
}
