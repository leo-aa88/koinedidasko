import { useEffect, useRef, type ReactNode } from "react";
import { NavLink, Outlet, useLocation } from "react-router";

import { useAuth, useMe } from "../auth/AuthContext";
import { Brand } from "../components/Brand";
import { BookIcon, FlameIcon, HomeIcon, PathIcon, ProgressIcon, ReviewIcon, SettingsIcon, StarIcon } from "../components/Icons";
import { SiteFooter } from "./SiteFooter";
import { useRouteFocus } from "./useRouteFocus";

const NAV: { to: string; label: string; testId: string; icon: ReactNode }[] = [
  { to: "/", label: "Home", testId: "nav-home", icon: <HomeIcon size={22} /> },
  { to: "/learn", label: "Learn", testId: "nav-learn", icon: <PathIcon size={22} /> },
  { to: "/review", label: "Review", testId: "nav-review", icon: <ReviewIcon size={22} /> },
  { to: "/progress", label: "Progress", testId: "nav-progress", icon: <ProgressIcon size={22} /> },
  { to: "/verbs", label: "Verbs", testId: "nav-verbs", icon: <BookIcon size={22} /> },
  { to: "/settings", label: "Settings", testId: "nav-settings", icon: <SettingsIcon size={22} /> },
];

/** Shell for signed-in learners: header with stats, main navigation, content. */
export function AppLayout({ children }: { children?: ReactNode }) {
  const me = useMe();
  const { refresh } = useAuth();
  const mainRef = useRef<HTMLElement>(null);
  const { pathname } = useLocation();
  const firstPath = useRef(pathname);
  useRouteFocus(mainRef);

  // XP, streak and the due count change as the learner works: ask again
  // whenever they move to another screen.
  useEffect(() => {
    if (firstPath.current === pathname) {
      return;
    }
    firstPath.current = "";
    void refresh();
  }, [pathname, refresh]);

  const due = me.stats.due;
  return (
    <div className="shell shell--app">
      <a className="skip-link" href="#main">
        Skip to main content
      </a>
      <header className="app-header">
        <div className="app-header__inner">
          <Brand to="/" label="Koine Didasko, home" />
          <nav className="main-nav" aria-label="Main">
            <ul className="main-nav__list">
              {NAV.map((item) => (
                <li key={item.to} className={item.to === "/" ? "main-nav__item--home" : undefined}>
                  <NavLink to={item.to} end={item.to === "/"} className="main-nav__link" data-testid={item.testId}>
                    {item.icon}
                    <span className="main-nav__label">{item.label}</span>
                    {item.to === "/review" && due > 0 ? (
                      <span className="main-nav__badge">
                        {due}
                        <span className="sr-only"> due for review</span>
                      </span>
                    ) : null}
                  </NavLink>
                </li>
              ))}
            </ul>
          </nav>
          <ul className="stats-chips" aria-label="Your totals">
            <li className="chip chip--xp">
              <StarIcon size={18} />
              <span data-testid="xp-total">{me.stats.xp}</span>
              <span className="chip__unit">XP</span>
            </li>
            <li className="chip chip--streak">
              <FlameIcon size={18} />
              <span data-testid="streak">{me.stats.streak}</span>
              <span className="chip__unit">
                <span className="sr-only">day streak</span>
                <span aria-hidden="true">{me.stats.streak === 1 ? "day" : "days"}</span>
              </span>
            </li>
          </ul>
        </div>
      </header>
      <main id="main" className="main" tabIndex={-1} ref={mainRef}>
        {children ?? <Outlet />}
      </main>
      <SiteFooter />
    </div>
  );
}
