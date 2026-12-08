import { useEffect, useRef, useState } from "react";
import { Link, useParams } from "react-router";

import { describeError, errorStatus, unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import type { GuidedView, LessonView, LexemeCard, StepView } from "../api/types";
import { useLoad } from "../api/useLoad";
import { Greek, RichText } from "../components/Greek";
import { ArrowLeftIcon, ArrowRightIcon, CheckIcon, CrossIcon, LockIcon } from "../components/Icons";
import { LexemeCardView } from "../components/LexemeCardView";
import { PiecesKey } from "../components/PiecesKey";
import { ErrorState, InlineAlert, Loading } from "../components/States";
import { WorkedExample } from "../components/WorkedExample";
import { FocusExit } from "../layouts/FocusLayout";
import { usePageTitle } from "../lib/usePageTitle";
import { StartFailureNotice, useStartSession } from "../lib/useStartSession";

const STEP_KIND: Record<StepView["kind"], string> = {
  lexeme: "New verb",
  explain: "Explanation",
  worked: "Worked example",
  guided: "Try it",
};

/** An unscored try-it question. The answer is in the payload by design. */
function GuidedQuestion({ guided, name }: { guided: GuidedView; name: string }) {
  const options = guided.options ?? [];
  const [picked, setPicked] = useState<number | null>(null);
  const correct = picked !== null && picked === guided.answer;
  return (
    <div className="guided">
      <p className="guided__note">A practice question. It is not scored, so feel free to experiment.</p>
      <fieldset className="choices">
        <legend className="guided__prompt">
          <RichText text={guided.prompt} />
        </legend>
        {options.map((option, index) => (
          <label key={index} className="choice" data-testid="guided-option">
            <input
              className="choice__input"
              type="radio"
              name={name}
              checked={picked === index}
              onChange={() => setPicked(index)}
            />
            <span className="choice__text">
              <RichText text={option} />
            </span>
          </label>
        ))}
      </fieldset>
      <div aria-live="polite">
        {picked !== null ? (
          <div className={`mini-feedback mini-feedback--${correct ? "ok" : "no"}`} data-testid="guided-feedback">
            <p className="mini-feedback__verdict">
              {correct ? <CheckIcon /> : <CrossIcon />}
              {correct ? "That’s right." : "Not quite. Have another look."}
            </p>
            {correct ? (
              <p>
                <RichText text={guided.why} />
              </p>
            ) : (
              <details>
                <summary>Show the explanation</summary>
                <p>
                  <RichText text={guided.why} />
                </p>
              </details>
            )}
          </div>
        ) : null}
      </div>
    </div>
  );
}

function StepContent({ step }: { step: StepView }) {
  const body = step.body ?? [];
  return (
    <>
      {body.map((paragraph, index) => (
        <p key={index} className="step__paragraph">
          <RichText text={paragraph} />
        </p>
      ))}
      {step.kind === "lexeme" && step.lexeme ? <LexemeCardView card={step.lexeme} headingLevel={3} /> : null}
      {step.kind === "worked" && step.worked ? <WorkedExample key={step.worked.formId} worked={step.worked} /> : null}
      {step.kind === "guided" && step.guided ? <GuidedQuestion guided={step.guided} name={step.id} /> : null}
    </>
  );
}

function PracticePanel({ lesson, onReread }: { lesson: LessonView; onReread: () => void }) {
  const { start, busy, failure, endActiveAndRetry } = useStartSession();
  const completed = lesson.status === "completed";
  return (
    <section className="practice-panel" aria-labelledby="practice-title">
      <h2 id="practice-title" tabIndex={-1} className="step__title">
        {completed ? "Lesson completed" : "Ready to practise"}
      </h2>
      {lesson.practiceReady ? (
        <>
          <p>
            {completed
              ? "You have passed this lesson. You can practise it again whenever you like, with fresh questions."
              : "You have seen every step. Now try it yourself."}
          </p>
          <ul className="plain-list">
            <li>
              About {lesson.practiceItems} questions, one at a time, with no timer.
            </li>
            <li>Every answer gets an explanation, and hints are always available.</li>
            {lesson.hasCapstone ? (
              <li>The last question asks you to parse a verb in a real New Testament verse.</li>
            ) : null}
            {completed ? null : <li>Passing the practice completes the lesson and opens the next one.</li>}
          </ul>
          <StartFailureNotice failure={failure} busy={busy} onEndActive={() => void endActiveAndRetry()} />
          <div className="button-row">
            {lesson.activeSessionId ? (
              <Link
                className="btn btn--accent btn--large"
                to={`/session/${lesson.activeSessionId}`}
                data-testid="resume-session"
              >
                Resume practice <ArrowRightIcon />
              </Link>
            ) : (
              <button
                type="button"
                className="btn btn--accent btn--large"
                disabled={busy}
                onClick={() => void start({ kind: "lesson", lessonId: lesson.id })}
                data-testid="start-practice"
              >
                {busy ? "Preparing…" : completed ? "Practise again" : "Start practice"} <ArrowRightIcon />
              </button>
            )}
            <button type="button" className="btn btn--ghost" onClick={onReread}>
              Reread the steps
            </button>
          </div>
        </>
      ) : (
        <>
          <p>Work through each step of the lesson first; then the practice opens.</p>
          <Link className="btn btn--ghost" to="/learn">
            Back to path
          </Link>
        </>
      )}
    </section>
  );
}

function LessonBody({ lesson, onLesson }: { lesson: LessonView; onLesson: (lesson: LessonView) => void }) {
  const client = useApiClient();
  const steps = lesson.steps ?? [];
  const firstUnseen = steps.findIndex((step) => !step.seen);
  const frontier = firstUnseen === -1 ? steps.length : firstUnseen;
  const [index, setIndex] = useState(frontier);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const shownIndex = useRef(index);

  // Moving between steps: bring the new step's heading into view and focus.
  useEffect(() => {
    if (shownIndex.current === index) {
      return;
    }
    shownIndex.current = index;
    const heading = contentRef.current?.querySelector<HTMLElement>("h2");
    heading?.focus({ preventScroll: true });
    window.scrollTo(0, 0);
  }, [index]);

  const step = index < steps.length ? steps[index] : undefined;

  async function next() {
    if (!step || busy) {
      return;
    }
    setError(null);
    if (!step.seen) {
      setBusy(true);
      try {
        const updated = await unwrapData(
          client.POST("/api/v1/lessons/{id}/steps/{stepId}/complete", {
            params: { path: { id: lesson.id, stepId: step.id } },
          }),
        );
        onLesson(updated);
      } catch (failure) {
        setError(describeError(failure));
        setBusy(false);
        return;
      }
      setBusy(false);
    }
    setIndex(index + 1);
  }

  const total = steps.length;
  const cards = steps.flatMap((item) => (item.lexeme ? [item.lexeme] : []));
  // The verse in the side panel belongs to the verb met most recently; on the
  // verb's own card the verse is already in the main column.
  const recent = [...steps.slice(0, Math.min(index, total - 1) + 1)].reverse().find((item) => item.lexeme)?.lexeme;
  const verse = step?.kind === "lexeme" ? undefined : (recent ?? cards[0]);
  // Kinds of piece shown anywhere in this lesson, so its key is never short.
  const introducing = steps.flatMap((item) =>
    [...(item.worked?.blocks ?? []), ...(item.lexeme?.worked?.blocks ?? [])].map((block) => block.kind),
  );

  return (
    <div className="lesson">
      <header className="strip">
        <div className="strip__where">
          <p className="strip__section">
            <strong>{lesson.sectionTitle}</strong>
            <span aria-hidden="true"> · </span>
            {lesson.subsectionTitle}
          </p>
          <h1 className="strip__title">
            <RichText text={lesson.title} />
          </h1>
        </div>
        <div className="strip__progress">
          <progress className="bar bar--accent" value={Math.min(index + (step ? 0 : 1), total)} max={Math.max(total, 1)} aria-label="Lesson steps read" />
          <p className="strip__count">{step ? `${index + 1} of ${total}` : "Practice"}</p>
        </div>
      </header>

      {lesson.activeSessionId && step ? (
        <div className="notice notice--info">
          <div>
            <p className="notice__title">You have unfinished practice for this lesson.</p>
            <Link className="btn btn--secondary btn--small" to={`/session/${lesson.activeSessionId}`} data-testid="resume-session">
              Resume practice
            </Link>
          </div>
        </div>
      ) : null}

      <div className="focus-grid">
        <div className="focus-grid__main" ref={contentRef}>
          {step ? (
            <section className="step" key={step.id} aria-labelledby="step-title">
              <p className="eyebrow kicker">
                Step {index + 1} of {total} · {STEP_KIND[step.kind]}
              </p>
              <h2 id="step-title" tabIndex={-1} className="step__title">
                <RichText text={step.title} />
              </h2>
              <StepContent step={step} />
              {error ? <InlineAlert>{error}</InlineAlert> : null}
              <div className="action-bar">
                <button
                  type="button"
                  className="btn btn--accent btn--large"
                  onClick={() => void next()}
                  disabled={busy}
                  data-testid="step-next"
                >
                  {busy ? "Saving…" : index === total - 1 ? "Finish the steps" : "Next"} <ArrowRightIcon />
                </button>
                <button
                  type="button"
                  className="link-btn"
                  onClick={() => setIndex(index - 1)}
                  disabled={index === 0 || busy}
                >
                  <ArrowLeftIcon size={18} /> Back
                </button>
              </div>
            </section>
          ) : (
            <PracticePanel lesson={lesson} onReread={() => setIndex(0)} />
          )}
        </div>

        <aside className="focus-grid__aside" aria-label="About this lesson">
          <section className="aside-block" aria-labelledby="lesson-about-title">
            <h2 id="lesson-about-title" className="aside-block__title">
              In this lesson
            </h2>
            <p>
              <RichText text={lesson.summary} />
            </p>
            {lesson.sharedNote ? (
              <p className="subsection__note">
                <RichText text={lesson.sharedNote} />
              </p>
            ) : null}
            {cards.length > 0 ? (
              <>
                <p className="kicker aside-block__kicker">New {cards.length === 1 ? "verb" : "verbs"}</p>
                <ul className="aside-verbs">
                  {cards.map((card) => (
                    <li key={card.id} className={step?.lexeme?.id === card.id ? "aside-verbs__row aside-verbs__row--current" : "aside-verbs__row"}>
                      <Greek className="aside-verbs__lemma">{card.lemma}</Greek>
                      <span className="aside-verbs__gloss">{card.firstPerson}</span>
                    </li>
                  ))}
                </ul>
              </>
            ) : null}
          </section>
          {verse ? <AsideVerse card={verse} /> : null}
          <PiecesKey introducing={introducing} />
        </aside>
      </div>
    </div>
  );
}

/** "In Scripture": the verse in which the lesson's verb was first met. */
function AsideVerse({ card }: { card: LexemeCard }) {
  const passage = card.passage;
  const tokens = passage.tokens ?? [];
  return (
    <section className="aside-block" aria-labelledby="aside-verse-title">
      <h2 id="aside-verse-title" className="aside-block__title aside-block__title--italic">
        In Scripture
      </h2>
      <p className="kicker aside-block__kicker">{passage.reference}</p>
      <p className="aside-verse__greek" lang="grc">
        {tokens.map((token, position) => (
          <span key={position}>
            {token.target ? <mark className="aside-verse__target">{token.surface}</mark> : token.surface}
            {token.after}
          </span>
        ))}
      </p>
      <p className="aside-verse__english">
        <RichText text={passage.translation} />
      </p>
    </section>
  );
}

function LessonScreen({ lessonId }: { lessonId: string }) {
  const client = useApiClient();
  const lesson = useLoad(`lesson:${lessonId}`, () =>
    unwrapData(client.GET("/api/v1/lessons/{id}", { params: { path: { id: lessonId } } })),
  );
  usePageTitle(lesson.status === "ready" ? lesson.data.title : "Lesson");

  if (lesson.status === "loading") {
    return (
      <>
        <h1>Lesson</h1>
        <Loading label="Opening the lesson" />
      </>
    );
  }
  if (lesson.status === "error") {
    const status = errorStatus(lesson.error);
    if (status === 403) {
      return (
        <div className="narrow">
          <h1>This lesson is locked</h1>
          <div className="notice notice--locked">
            <LockIcon />
            <p>
              <RichText text={describeError(lesson.error)} />
            </p>
          </div>
          <p>
            <Link className="btn btn--primary" to="/learn">
              Back to your path
            </Link>
          </p>
        </div>
      );
    }
    if (status === 404) {
      return (
        <div className="narrow">
          <h1>Lesson not found</h1>
          <p>There is no lesson at this address.</p>
          <p>
            <Link className="btn btn--primary" to="/learn">
              Back to your path
            </Link>
          </p>
        </div>
      );
    }
    return (
      <>
        <h1>Lesson</h1>
        <ErrorState error={lesson.error} onRetry={lesson.reload}>
          <Link className="btn btn--ghost" to="/learn">
            Back to your path
          </Link>
        </ErrorState>
      </>
    );
  }
  return <LessonBody lesson={lesson.data} onLesson={lesson.mutate} />;
}

export function LessonPage() {
  const { id = "" } = useParams();
  return (
    <>
      <FocusExit>
        <Link className="focus-exit" to="/learn">
          Exit lesson
        </Link>
      </FocusExit>
      <LessonScreen key={id} lessonId={id} />
    </>
  );
}
