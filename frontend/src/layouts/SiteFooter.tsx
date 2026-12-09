import { Link } from "react-router";

import { REPOSITORY_URL } from "../lib/links";

/** The footer of every page: where the content comes from, the notices, the code. */
export function SiteFooter({ className = "" }: { className?: string }) {
  return (
    <footer className={`footer ${className}`.trim()}>
      <ul className="footer__links">
        <li>
          <Link to="/sources">Sources, licences and methods</Link>
        </li>
        <li>
          <Link to="/privacy">Privacy</Link>
        </li>
        <li>
          <Link to="/terms">Terms</Link>
        </li>
        <li>
          <a href={REPOSITORY_URL} rel="noopener noreferrer">
            Source code
          </a>
        </li>
      </ul>
    </footer>
  );
}
