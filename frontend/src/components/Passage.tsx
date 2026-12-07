import { Fragment, type ReactNode } from "react";

import { RichText } from "./Greek";

type Token = { surface: string; after: string; gloss?: string; target?: boolean };

/**
 * A New Testament passage, token by token, exactly as the server sent it.
 * The target token is a <mark> with an underline and border (not colour
 * alone) and a screen-reader label.
 */
export function Passage({
  reference,
  tokens,
  isExcerpt,
  credits,
  targetLabel,
  children,
}: {
  reference: string;
  tokens: Token[] | null;
  isExcerpt: boolean;
  credits: string;
  /** How the highlighted token is announced, e.g. "word to parse". */
  targetLabel: string;
  /** Translation or other material shown between the Greek and the credits. */
  children?: ReactNode;
}) {
  const list = tokens ?? [];
  const hasGlosses = list.some((token) => token.gloss);
  return (
    <figure className="passage">
      <figcaption className="passage__ref">
        <span>{reference}</span>
        {isExcerpt ? <span className="tag tag--plain">excerpt, not the whole verse</span> : null}
      </figcaption>
      <p className={hasGlosses ? "passage__text passage__text--glossed" : "passage__text"} lang="grc">
        {list.map((token, index) => (
          <Fragment key={index}>
            <span className="token">
              {token.target ? (
                <mark className="token__target">
                  <span className="sr-only" lang="en">
                    {targetLabel}:{" "}
                  </span>
                  {token.surface}
                </mark>
              ) : (
                token.surface
              )}
              {token.gloss ? (
                <span className="token__gloss" lang="en">
                  {token.gloss}
                </span>
              ) : null}
            </span>
            {token.after}
          </Fragment>
        ))}
      </p>
      {children}
      <p className="passage__credits">
        <RichText text={credits} />
      </p>
    </figure>
  );
}

export function TeachingTranslation({ text, note }: { text: string; note?: string }) {
  return (
    <div className="translation">
      <p className="translation__label">Teaching translation</p>
      <p className="translation__text">
        <RichText text={text} />
      </p>
      {note ? (
        <p className="translation__note">
          <RichText text={note} />
        </p>
      ) : null}
    </div>
  );
}
