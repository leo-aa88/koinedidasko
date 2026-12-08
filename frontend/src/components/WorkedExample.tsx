import { useState } from "react";

import type { WorkedView } from "../api/types";
import { Brick } from "./Brick";
import { Greek, RichText } from "./Greek";

/**
 * The LEGO worked example: the underlying pieces as bricks, the
 * transformations one step at a time, then the finished word.
 */
export function WorkedExample({
  worked,
  reveal = "stepwise",
}: {
  worked: WorkedView;
  /** "all" shows every step at once (used inside feedback). */
  reveal?: "stepwise" | "all";
}) {
  const blocks = worked.blocks ?? [];
  const steps = worked.steps ?? [];
  const refs = worked.refs ?? [];
  const [shown, setShown] = useState(reveal === "all" ? steps.length : 0);
  const done = shown >= steps.length;

  return (
    <div className="worked">
      {worked.wholeForm ? (
        <>
          <div className="brick-row" role="group" aria-label="The form as one whole piece">
            <Brick text={blocks[0]?.text ?? worked.surface} label={blocks[0]?.label ?? "whole form"} kind="whole" />
          </div>
          <p className="worked__whole-note">
            This form is learned as one whole word. It does not split into a stem and an ending.
          </p>
        </>
      ) : (
        <ol className="brick-row" aria-label="Pieces of the form, in order">
          {blocks.map((block, index) => (
            <li key={index} className="brick-row__item">
              <Brick text={block.text} label={block.label} role={block.role} kind={block.kind} />
            </li>
          ))}
        </ol>
      )}

      {steps.length > 0 ? (
        <div className="worked__assembly">
          <p className="worked__assembly-title">
            {worked.wholeForm ? "About this form" : "How the pieces come together"}
          </p>
          <ol className="worked__steps" aria-live="polite">
            {steps.slice(0, shown).map((step, index) => (
              <li key={index} className="worked__step">
                <p className="worked__change">
                  <span className="worked__io">
                    <RichText text={step.input} />
                  </span>
                  <span className="worked__arrow" aria-hidden="true">
                    →
                  </span>
                  <span className="sr-only"> becomes </span>
                  <span className="worked__io worked__io--out">
                    <RichText text={step.output} />
                  </span>
                </p>
                <p className="worked__explanation">
                  <RichText text={step.explanation} />
                </p>
              </li>
            ))}
          </ol>
          {!done ? (
            <div className="worked__controls">
              <button type="button" className="btn btn--secondary btn--small" onClick={() => setShown(shown + 1)}>
                {shown === 0 ? "Show first step" : "Next step"}
                <span className="btn__meta">
                  {" "}
                  ({shown + 1} of {steps.length})
                </span>
              </button>
              {steps.length - shown > 1 ? (
                <button type="button" className="btn btn--ghost btn--small" onClick={() => setShown(steps.length)}>
                  Show all
                </button>
              ) : null}
            </div>
          ) : null}
        </div>
      ) : null}

      {done ? (
        <div className="worked__result" aria-live="polite">
          <p className="worked__result-label">Finished form</p>
          <p className="worked__surface">
            <Greek>{worked.surface}</Greek>
          </p>
          <p className="worked__english">“{worked.english}”</p>
          <p className="worked__description">{worked.description}</p>
          {worked.citation && worked.citation !== worked.surface ? (
            <p className="worked__citation">
              Also written <Greek>{worked.citation}</Greek>
            </p>
          ) : null}
        </div>
      ) : null}

      {worked.note ? (
        <p className="worked__note">
          <RichText text={worked.note} />
        </p>
      ) : null}

      <p className="worked__attestation">
        {worked.attested ? (
          <span className="tag tag--attested">
            Attested in the New Testament{refs.length > 0 ? ` (${refs.join("; ")})` : ""}
          </span>
        ) : (
          <span className="tag tag--regular">Regular form, not itself in the New Testament</span>
        )}
      </p>
    </div>
  );
}
