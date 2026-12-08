import { createContext, useContext, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { Link, Outlet } from "react-router";

import { useMe } from "../auth/AuthContext";
import { Brand } from "../components/Brand";
import { FlameIcon, StarIcon } from "../components/Icons";
import { useRouteFocus } from "./useRouteFocus";

const ExitSlot = createContext<HTMLElement | null>(null);

/**
 * Shell for a lesson or a practice session: nothing but the wordmark, the
 * learner's totals and one way out, so the whole screen belongs to the task.
 */
export function FocusLayout() {
  const me = useMe();
  const mainRef = useRef<HTMLElement>(null);
  const [slot, setSlot] = useState<HTMLElement | null>(null);
  useRouteFocus(mainRef);
  return (
    <div className="shell shell--focus">
      <a className="skip-link" href="#main">
        Skip to main content
      </a>
      <header className="focus-header">
        <div className="focus-header__inner">
          <Brand to="/learn" label="Koine Didasko, your learning path" />
          <div className="focus-header__side">
            <ul className="focus-stats" aria-label="Your totals">
              <li>
                <StarIcon size={16} />
                <span data-testid="xp-total">{me.stats.xp}</span> XP
              </li>
              <li>
                <FlameIcon size={16} />
                <span data-testid="streak">{me.stats.streak}</span>
                <span className="sr-only"> day streak</span>
                <span aria-hidden="true"> {me.stats.streak === 1 ? "day" : "days"}</span>
              </li>
            </ul>
            <div className="focus-header__exit" ref={setSlot} />
          </div>
        </div>
      </header>
      <ExitSlot.Provider value={slot}>
        <main id="main" className="main main--focus" tabIndex={-1} ref={mainRef}>
          <Outlet />
        </main>
      </ExitSlot.Provider>
      <footer className="footer footer--focus">
        <Link to="/sources">Sources, licences and methods</Link>
      </footer>
    </div>
  );
}

/** The page's own way out ("Exit lesson"), shown at the right of the header. */
export function FocusExit({ children }: { children: ReactNode }) {
  const slot = useContext(ExitSlot);
  return slot ? createPortal(children, slot) : null;
}
