import { useId } from "react";

/** A Greek-key (meander) border strip, drawn as an inline SVG pattern. */
export function Meander({ className }: { className?: string }) {
  const id = useId();
  return (
    <svg
      className={className ? `meander ${className}` : "meander"}
      height="14"
      width="100%"
      aria-hidden="true"
      focusable="false"
    >
      <defs>
        <pattern id={id} width="20" height="14" patternUnits="userSpaceOnUse">
          <path d="M0 13H17V3H7V9H12" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="square" />
          <path d="M0 1H20" fill="none" stroke="currentColor" strokeWidth="2" />
        </pattern>
      </defs>
      <rect width="100%" height="14" fill={`url(#${CSS.escape(id)})`} />
    </svg>
  );
}
