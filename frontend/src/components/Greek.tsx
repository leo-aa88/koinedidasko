import { Fragment, type ReactNode } from "react";

import { splitGreekRuns } from "../lib/greekText";

/** A run of Greek text. Every Greek string in the UI goes through this. */
export function Greek({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <span lang="grc" className={className ? `greek ${className}` : "greek"}>
      {children}
    </span>
  );
}

/**
 * English prose that may quote Greek words (lesson summaries, explanations,
 * feedback). The Greek runs are wrapped so they get lang="grc" and the
 * polytonic typeface; everything else is rendered as plain text.
 */
export function RichText({ text }: { text: string }) {
  return (
    <>
      {splitGreekRuns(text).map((run, index) =>
        run.greek ? <Greek key={index}>{run.text}</Greek> : <Fragment key={index}>{run.text}</Fragment>,
      )}
    </>
  );
}

/** Text from the API that is Greek when `lang` says so, mixed prose otherwise. */
export function OptionText({ text, lang }: { text: string; lang?: string }) {
  return lang === "grc" ? <Greek>{text}</Greek> : <RichText text={text} />;
}
