import { useState } from "react";
import { Link } from "react-router";

import { unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import type { FilterOption, ReviewView, TargetView } from "../api/types";
import { useLoad } from "../api/useLoad";
import { useMe } from "../auth/AuthContext";
import { OptionText, RichText } from "../components/Greek";
import { ArrowRightIcon } from "../components/Icons";
import { EmptyState, ErrorState, Loading } from "../components/States";
import { formatDateTime } from "../lib/format";
import { usePageTitle } from "../lib/usePageTitle";
import { StartFailureNotice, useStartSession } from "../lib/useStartSession";

function FilterChips({
  legend,
  options,
  value,
  greek,
  onChange,
}: {
  legend: string;
  options: FilterOption[];
  value: string | null;
  greek: boolean;
  onChange: (value: string | null) => void;
}) {
  if (options.length === 0) {
    return null;
  }
  return (
    <div className="filter" role="group" aria-label={`Filter by ${legend.toLowerCase()}`}>
      <span className="filter__legend">{legend}</span>
      <div className="filter__chips">
        <button type="button" className="chip-btn" aria-pressed={value === null} onClick={() => onChange(null)}>
          All
        </button>
        {options.map((option) => (
          <button
            key={option.id}
            type="button"
            className="chip-btn"
            aria-pressed={value === option.id}
            onClick={() => onChange(value === option.id ? null : option.id)}
            data-testid="review-filter"
            data-filter={legend.toLowerCase()}
            data-filter-id={option.id}
          >
            <OptionText text={option.label} lang={greek ? "grc" : undefined} />
            <span className="chip-btn__count">
              {option.count}
              <span className="sr-only"> tracked</span>
            </span>
          </button>
        ))}
      </div>
    </div>
  );
}

function Stage({ stage }: { stage: number }) {
  const clamped = Math.min(Math.max(stage, 0), 5);
  return (
    <span className="stage">
      <span className="stage__dots" aria-hidden="true">
        {[1, 2, 3, 4, 5].map((step) => (
          <span key={step} className={step <= clamped ? "stage__dot stage__dot--on" : "stage__dot"} />
        ))}
      </span>
      <span className="stage__text">Stage {clamped} of 5</span>
    </span>
  );
}

function Target({ target, timeZone }: { target: TargetView; timeZone: string }) {
  return (
    <li className="target">
      <div className="target__main">
        <span className="target__label">
          <RichText text={target.label} />
        </span>
        <span className="target__badges">
          {target.due ? <span className="tag tag--due">due</span> : null}
          {target.weak ? <span className="tag tag--weak">weak</span> : null}
          {target.retained ? <span className="tag tag--retained">retained</span> : null}
        </span>
      </div>
      <div className="target__meta">
        <Stage stage={target.stage} />
        {target.due ? null : <span>next review {formatDateTime(target.dueAt, timeZone)}</span>}
      </div>
    </li>
  );
}

function ReviewBody({
  review,
  tense,
  verb,
  onTense,
  onVerb,
}: {
  review: ReviewView;
  tense: string | null;
  verb: string | null;
  onTense: (value: string | null) => void;
  onVerb: (value: string | null) => void;
}) {
  const me = useMe();
  const { start, busy, failure, endActiveAndRetry } = useStartSession();
  const targets = review.targets ?? [];
  const filtered = tense !== null || verb !== null;
  const filters = { tense: tense ?? undefined, verbId: verb ?? undefined };
  const nothingDue = review.due === 0 || failure?.kind === "nothing";
  const brandNew = review.tracked === 0 && !filtered;
  const active = review.activeSession;

  return (
    <>
      <dl className="stat-grid" aria-label="Your review totals">
        <div className="stat stat--card">
          <dt>Due now</dt>
          <dd className="stat__number">{review.due}</dd>
        </div>
        <div className="stat stat--card">
          <dt>Weak</dt>
          <dd className="stat__number">{review.weak}</dd>
        </div>
        <div className="stat stat--card">
          <dt>Retained</dt>
          <dd className="stat__number">{review.retained}</dd>
        </div>
        <div className="stat stat--card">
          <dt>Tracked</dt>
          <dd className="stat__number">{review.tracked}</dd>
        </div>
      </dl>

      {brandNew ? (
        <EmptyState title="Nothing to review yet">
          <p>
            Review brings back what you have practised, just before you would forget it. Finish your first lesson
            practice and the things you answered will appear here.
          </p>
          <Link className="btn btn--primary" to="/learn">
            Go to your path
          </Link>
        </EmptyState>
      ) : (
        <>
          <section className="card" aria-labelledby="review-start-title">
            <h2 id="review-start-title">Recommended review</h2>
            {active ? (
              <div className="notice notice--info">
                <div>
                  <p className="notice__title">You have an unfinished session.</p>
                  <Link className="btn btn--secondary btn--small" to={`/session/${active.id}`} data-testid="resume-session">
                    Resume it
                  </Link>
                </div>
              </div>
            ) : null}
            <div className="filters">
              <FilterChips legend="Tense" options={review.tenses ?? []} value={tense} greek={false} onChange={onTense} />
              <FilterChips legend="Verb" options={review.verbs ?? []} value={verb} greek onChange={onVerb} />
            </div>

            {review.due > 0 ? (
              <p>
                <strong>{review.due}</strong> {review.due === 1 ? "thing is" : "things are"} due
                {filtered ? " with this filter" : ""}. A review is about twelve questions, mostly on what is due or
                weak.
              </p>
            ) : (
              <p>
                Nothing is due{filtered ? " with this filter" : ""} right now.
                {review.nextDueAt ? ` The next review is due ${formatDateTime(review.nextDueAt, me.user.timezone)}.` : ""}
                {review.weak > 0
                  ? ` ${review.weak} ${review.weak === 1 ? "thing is" : "things are"} still weak, so a review now would work on ${review.weak === 1 ? "that" : "those"}.`
                  : ""}
              </p>
            )}

            <StartFailureNotice failure={failure} busy={busy} onEndActive={() => void endActiveAndRetry()} />

            <div className="button-row">
              <button
                type="button"
                className={review.due > 0 ? "btn btn--accent btn--large" : "btn btn--secondary"}
                disabled={busy}
                onClick={() => void start({ kind: "review", ...filters })}
                data-testid="start-review"
              >
                Start review <ArrowRightIcon />
              </button>
            </div>

            {nothingDue && review.canPractice ? (
              <div className="optional-practice">
                <h3>Optional practice</h3>
                <p>
                  Extra practice on what you have unlocked, whenever you like. It is not one of your scheduled
                  reviews.
                </p>
                <button
                  type="button"
                  className="btn btn--primary"
                  disabled={busy}
                  onClick={() => void start({ kind: "practice", ...filters })}
                  data-testid="start-practice-optional"
                >
                  Start optional practice
                </button>
              </div>
            ) : null}
          </section>

          <section aria-labelledby="targets-title">
            <h2 id="targets-title">Due and weak</h2>
            <p className="muted">
              Each stage is a longer gap before the next review. “Weak” means it needs repair; “retained” means you
              still knew it after a delay.
            </p>
            {targets.length === 0 ? (
              <EmptyState title={filtered ? "Nothing matches this filter" : "Nothing is due or weak"}>
                <p>{filtered ? "Try another tense or verb, or clear the filter." : "Everything you have practised is in good shape."}</p>
              </EmptyState>
            ) : (
              <ul className="targets">
                {targets.map((target) => (
                  <Target key={target.id} target={target} timeZone={me.user.timezone} />
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </>
  );
}

export function ReviewPage() {
  usePageTitle("Review");
  const client = useApiClient();
  const [tense, setTense] = useState<string | null>(null);
  const [verb, setVerb] = useState<string | null>(null);
  const review = useLoad(
    `review:${tense ?? ""}:${verb ?? ""}`,
    () =>
      unwrapData(
        client.GET("/api/v1/review", {
          params: { query: { tense: tense ?? undefined, verb: verb ?? undefined } },
        }),
      ),
    { keepPrevious: true },
  );

  return (
    <div className="review">
      <header className="page-head">
        <h1>Review</h1>
        <p>Short sessions that bring earlier material back just before it fades.</p>
      </header>
      {review.status === "loading" ? <Loading label="Loading your review" /> : null}
      {review.status === "error" ? <ErrorState error={review.error} onRetry={review.reload} /> : null}
      {review.status === "ready" ? (
        <div aria-busy={review.refreshing}>
          <ReviewBody review={review.data} tense={tense} verb={verb} onTense={setTense} onVerb={setVerb} />
        </div>
      ) : null}
    </div>
  );
}
