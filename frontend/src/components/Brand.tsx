import { Link } from "react-router";

import logo from "../assets/brand/logo.png";
import mark from "../assets/brand/mark.png";

/**
 * The logo, linked to the start page. Wide headers show the full logo; the
 * narrow headers of a phone show the mark alone (the stylesheets decide).
 * Both images are decorative here: the link carries the accessible name.
 */
export function Brand({ to, label }: { to: string; label: string }) {
  return (
    <Link to={to} className="brand" aria-label={label}>
      <img className="brand__logo" src={logo} alt="" width={496} height={144} />
      <img className="brand__mark" src={mark} alt="" width={110} height={144} />
    </Link>
  );
}
