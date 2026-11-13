import { NavLink, Outlet, useLocation } from "react-router";
import { useAuth } from "../auth/AuthProvider";
import { BrandMark } from "./BrandMark";
import { Icon, type IconName } from "./Icon";

const NAV: [string, string, IconName][] = [
  ["/", "Today", "today"],
  ["/jobs", "Jobs", "jobs"],
  ["/tracker", "Tracker", "tracker"],
  ["/evidence", "Evidence", "evidence"],
  ["/profile", "Profile", "profile"],
  ["/settings", "Settings", "settings"],
];

export function Layout() {
  const { user, signOut } = useAuth();
  const wide = useLocation().pathname === "/tracker"; // the board needs every column it can get
  return (
    <div className="shell">
      <a href="#main" className="skip">
        Skip to content
      </a>
      <header className="rail">
        <NavLink to="/" className="brand" aria-label="Offerbase home">
          <BrandMark />
          <span className="brand-name">Offerbase</span>
        </NavLink>
        <nav aria-label="Main">
          <ul>
            {NAV.map(([to, label, icon]) => (
              <li key={to}>
                <NavLink to={to} end={to === "/"}>
                  <Icon name={icon} />
                  {label}
                </NavLink>
              </li>
            ))}
          </ul>
        </nav>
        <div className="account">
          <span className="email" title={user?.email}>{user?.email}</span>
          <button type="button" onClick={() => signOut()}>
            <Icon name="logout" size={18} />
            Sign out
          </button>
        </div>
      </header>
      <main id="main" className={wide ? "page wide" : "page"} tabIndex={-1}>
        {import.meta.env.VITE_DEMO === "1" && (
          <p className="notice demo-note">Demo with sample data. Nothing you enter leaves this browser, and a reload resets it.</p>
        )}
        <Outlet />
      </main>
    </div>
  );
}
