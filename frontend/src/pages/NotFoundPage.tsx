import { Link } from "react-router";

import { useAuth } from "../auth/AuthContext";
import { usePageTitle } from "../lib/usePageTitle";

export function NotFoundPage() {
  usePageTitle("Page not found");
  const { state } = useAuth();
  const home = state.status === "authenticated" ? "/learn" : "/";
  return (
    <div className="narrow">
      <h1>Page not found</h1>
      <p>There is nothing at this address. It may have been mistyped, or the page may have moved.</p>
      <p>
        <Link className="btn btn--primary" to={home}>
          {state.status === "authenticated" ? "Back to your path" : "Go to the start page"}
        </Link>
      </p>
    </div>
  );
}
