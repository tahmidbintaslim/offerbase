import { useEffect } from "react";
import { useLocation } from "react-router";

const HOME = "Offerbase: your whole job search in one place you own";
const TITLES: Record<string, string> = {
  "/pricing": "Pricing", "/faq": "FAQ", "/privacy": "Privacy", "/terms": "Terms of use", "/sign-in": "Sign in", "/sign-up": "Create account",
  "/": "Home", "/tracker": "Tracker", "/resume": "Resume", "/evidence": "Evidence", "/contacts": "Contacts", "/insights": "Insights", "/profile": "Profile", "/settings": "Settings",
};

/** Sets the browser tab title; undefined leaves it alone. */
export function useTitle(title?: string) {
  useEffect(() => {
    if (title) document.title = `${title} · Offerbase`;
  }, [title]);
}

/** Titles for the fixed routes. Pages with their own title (a job, not found) call useTitle themselves. */
export function RouteTitle() {
  const { pathname } = useLocation();
  useEffect(() => {
    if (pathname === "/welcome") document.title = HOME;
    else if (TITLES[pathname]) document.title = `${TITLES[pathname]} · Offerbase`;
  }, [pathname]);
  return null;
}
