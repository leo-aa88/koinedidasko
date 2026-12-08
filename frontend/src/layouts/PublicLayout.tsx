import { useRef, type ReactNode } from "react";
import { Link, Outlet } from "react-router";

import { Brand } from "../components/Brand";
import { useRouteFocus } from "./useRouteFocus";

/** Shell for visitors: landing, the sign-in steps and public pages. */
export function PublicLayout({ children }: { children?: ReactNode }) {
  const mainRef = useRef<HTMLElement>(null);
  useRouteFocus(mainRef);
  return (
    <div className="shell shell--public">
      <a className="skip-link" href="#main">
        Skip to main content
      </a>
      <header className="site-header">
        <div className="site-header__inner">
          <Brand to="/" label="Koine Didasko, home" />
          <nav className="site-nav" aria-label="Site">
            <a className="site-nav__link site-nav__link--wide" href="/#how">
              How it works
            </a>
            <a className="site-nav__link site-nav__link--wide" href="/#curriculum">
              Curriculum
            </a>
            <a className="site-nav__link" href="/#start">
              Sign in
            </a>
            <a className="btn btn--accent btn--small site-nav__cta" href="/#start">
              Start learning
            </a>
          </nav>
        </div>
      </header>
      <main id="main" className="main main--public" tabIndex={-1} ref={mainRef}>
        {children ?? <Outlet />}
      </main>
      <footer className="footer">
        <Link to="/sources">Sources, licences and methods</Link>
      </footer>
    </div>
  );
}
