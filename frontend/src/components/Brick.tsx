import type { ReactNode } from "react";

import { Greek } from "./Greek";

export const KNOWN_KINDS = new Set(["preverb", "augment", "reduplication", "stem", "tense", "vowel", "ending", "participle", "case", "whole"]);

/**
 * One LEGO-like piece of a verb form. The kind is shown three ways at once:
 * a colour, a fill pattern with its own border style, and the text label
 * underneath, so nothing depends on colour alone.
 */
export function Brick({
  text,
  label,
  role,
  kind,
  emphasis = false,
  children,
}: {
  text: string;
  label?: string;
  /** What the piece contributes to this form, e.g. "you (plural)". */
  role?: string;
  /** Morphological kind from the API; unknown or absent kinds are neutral. */
  kind?: string;
  /** The piece a question is asking about. */
  emphasis?: boolean;
  children?: ReactNode;
}) {
  const kindClass = kind && KNOWN_KINDS.has(kind) ? kind : "plain";
  return (
    <span className={`brick brick--${kindClass}${emphasis ? " brick--emphasis" : ""}`}>
      <span className="brick__body">
        <Greek>{text}</Greek>
      </span>
      {label ? <span className="brick__label">{label}</span> : null}
      {role ? <span className="brick__role">{role}</span> : null}
      {children}
    </span>
  );
}
