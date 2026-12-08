import { Link } from "react-router";

/** The wordmark: the two Greek initials, a hairline, and the name. */
export function Brand({ to, label }: { to: string; label: string }) {
  return (
    <Link to={to} className="brand" aria-label={label}>
      <span className="brand__mark" lang="grc" aria-hidden="true">
        κδ
      </span>
      <span className="brand__rule" aria-hidden="true" />
      <span className="brand__name" aria-hidden="true">
        KoineDidasko
      </span>
    </Link>
  );
}
