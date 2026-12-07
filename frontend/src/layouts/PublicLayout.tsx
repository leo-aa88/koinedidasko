import { useRef, type ReactNode } from "react";
import { Link, Outlet } from "react-router";

import { CandidateBanner } from "../components/CandidateBanner";
import { Meander } from "../components/Meander";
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
      <CandidateBanner />
      <header className="public-header">
        <div className="public-header__inner">
          <Link to="/" className="brand" aria-label="Koine Didasko, home">
            <span className="brand__mark" lang="grc" aria-hidden="true">
              κδ
            </span>
            <span className="brand__name">Koine Didasko</span>
          </Link>
          <nav aria-label="Site">
            <Link to="/sources" className="public-header__link">
              Sources
            </Link>
          </nav>
        </div>
        <Meander className="public-header__meander" />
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
