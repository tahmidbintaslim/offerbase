import { NavLink, Outlet } from "react-router";
import { useAuth } from "../auth/AuthProvider";

const NAV = [
  ["/jobs", "Jobs"],
  ["/tracker", "Tracker"],
  ["/evidence", "Evidence"],
  ["/profile", "Profile"],
  ["/settings", "Settings"],
] as const;

export function Layout() {
  const { user, signOut } = useAuth();
  return (
    <>
      <a href="#main" className="skip">
        Skip to content
      </a>
      <header className="topbar">
        <strong className="brand">Offerbase</strong>
        <nav aria-label="Main">
          {NAV.map(([to, label]) => (
            <NavLink key={to} to={to}>
              {label}
            </NavLink>
          ))}
        </nav>
        <span className="muted user">{user?.email}</span>
        <button type="button" onClick={() => signOut()}>
          Sign out
        </button>
      </header>
      <main id="main" className="page">
        <Outlet />
      </main>
    </>
  );
}
