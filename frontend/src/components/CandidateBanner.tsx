import { Link } from "react-router";

import { useReleaseStatus } from "../app/releaseStatus";

/** Shown on every page until the content has been reviewed and released. */
export function CandidateBanner() {
  const status = useReleaseStatus();
  if (status === undefined || status === "released") {
    return null;
  }
  return (
    <aside className="candidate-banner" data-testid="candidate-banner" aria-label="Content status">
      <p>
        Preview content — not yet reviewed by a Koine Greek specialist. <Link to="/sources">Review status</Link>
      </p>
    </aside>
  );
}
