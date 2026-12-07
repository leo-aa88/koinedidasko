import type { RefObject } from "react";

import type { FeedbackView, ItemView } from "../../api/types";
import { Greek, RichText } from "../../components/Greek";
import { CheckIcon, CrossIcon, RepeatIcon, StarIcon } from "../../components/Icons";
import { TeachingTranslation } from "../../components/Passage";
import { WorkedExample } from "../../components/WorkedExample";

function verdict(feedback: FeedbackView): string {
  if (!feedback.correct) {
    return "Not quite";
  }
  return feedback.accentOnly ? "Correct — one note on the accents" : "Correct";
}

/**
 * What the server said about an answer. Right and wrong are told apart by
 * the wording and an icon as well as by colour.
 */
export function FeedbackPanel({
  item,
  feedback,
  panelRef,
}: {
  item: ItemView;
  feedback: FeedbackView;
  panelRef: RefObject<HTMLElement | null>;
}) {
  const fields = item.prompt.fields ?? [];
  const fieldResults = feedback.fields;
  return (
    <section
      ref={panelRef}
      className={`feedback feedback--${feedback.correct ? "ok" : "no"}`}
      data-testid="feedback"
      data-correct={feedback.correct ? "true" : "false"}
      aria-live="polite"
      aria-labelledby="feedback-title"
      tabIndex={-1}
    >
      <h3 id="feedback-title" className="feedback__verdict">
        <span className="feedback__icon" aria-hidden="true">
          {feedback.correct ? <CheckIcon size={22} /> : <CrossIcon size={22} />}
        </span>
        {verdict(feedback)}
      </h3>

      {feedback.accentOnly ? (
        <p>
          Your letters were right. With its accents and breathings the form is written{" "}
          <Greek className="feedback__accented">{feedback.correctAnswer}</Greek>.
        </p>
      ) : null}

      {feedback.diagnostic ? (
        <p className="feedback__diagnostic">
          <RichText text={feedback.diagnostic} />
        </p>
      ) : null}

      <p className="feedback__answer">
        <span className="feedback__label">{feedback.correct ? "Answer" : "Correct answer"}</span>
        <span className="feedback__answer-text">
          <RichText text={feedback.correctAnswer} />
        </span>
      </p>

      {fieldResults && fields.length > 0 ? (
        <ul className="field-results" aria-label="Your parsing, dimension by dimension">
          {fields.map((field) => {
            const result = fieldResults[field.name];
            if (result === undefined) {
              return null;
            }
            return (
              <li key={field.name} className={`field-result field-result--${result ? "ok" : "no"}`}>
                {result ? <CheckIcon size={16} /> : <CrossIcon size={16} />}
                <span>
                  {field.label}: {result ? "right" : "not right"}
                </span>
              </li>
            );
          })}
        </ul>
      ) : null}

      <p className="feedback__explanation">
        <RichText text={feedback.explanation} />
      </p>

      {feedback.translation ? (
        <TeachingTranslation text={feedback.translation} note={feedback.translationNote} />
      ) : null}

      {feedback.worked ? (
        <details className="feedback__worked">
          <summary>
            See how <Greek>{feedback.worked.surface}</Greek> is built
          </summary>
          <WorkedExample key={feedback.worked.formId} worked={feedback.worked} reveal="all" />
        </details>
      ) : null}

      <ul className="feedback__meta">
        {feedback.xpAwarded > 0 ? (
          <li className="feedback__xp">
            <StarIcon size={16} /> +{feedback.xpAwarded} XP
          </li>
        ) : null}
        {feedback.correct && !feedback.independent ? (
          <li>
            {item.remedial
              ? "A second look earns no XP and does not count as an independent success."
              : item.hintUsed
                ? "Answered with a hint, so it does not count as an independent success."
                : "This answer does not count as an independent success."}
          </li>
        ) : null}
        {feedback.retryLater ? (
          <li className="feedback__retry">
            <RepeatIcon size={16} /> You’ll get another go at this later in the session.
          </li>
        ) : null}
      </ul>
    </section>
  );
}
