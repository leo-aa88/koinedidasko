import { useEffect, useRef } from "react";
import { Link } from "react-router";

import type { SessionView, SummaryView } from "../../api/types";
import { RichText } from "../../components/Greek";
import { ArrowRightIcon, CheckIcon, FlameIcon, InfoIcon, StarIcon } from "../../components/Icons";
import { percent, plural } from "../../lib/format";
import { StartFailureNotice, useStartSession } from "../../lib/useStartSession";

/** A lesson session's result, by accuracy without help. The server decides the band. */
const OUTCOME: Record<string, string> = {
  excellent: "Excellent",
  passed: "Passed",
  needs_practice: "Needs practice",
  needs_reinforcement: "Needs reinforcement",
};

function heading(session: SessionView, summary: SummaryView): string {
  if (summary.checkpoint) {
    return OUTCOME[summary.checkpoint.outcome] ?? (summary.checkpoint.passed ? "Passed" : "Needs practice");
  }
  return session.kind === "review" ? "Review complete" : "Practice complete";
}

/** End of a session: score, XP, checkpoint result and where to go next. */
export function SummaryPanel({ session, summary }: { session: SessionView; summary: SummaryView }) {
  const { start, busy, failure, endActiveAndRetry } = useStartSession();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const checkpoint = summary.checkpoint;
  const passed = checkpoint ? (checkpoint.passed ? "true" : "false") : "na";
  const recommendations = checkpoint?.recommendations ?? [];
  const achievements = summary.newAchievements ?? [];
  const gaps = checkpoint?.gaps ?? [];
  const lessonId = session.lessonId;

  useEffect(() => {
    headingRef.current?.focus({ preventScroll: true });
    window.scrollTo(0, 0);
  }, []);

  return (
    <section className="summary" data-testid="summary" data-passed={passed} aria-labelledby="summary-title">
      <h2 id="summary-title" className="summary__title" tabIndex={-1} ref={headingRef}>
        {checkpoint?.passed ? <CheckIcon size={26} /> : null}
        {heading(session, summary)}
      </h2>

      <dl className="summary__stats">
        <div className="stat">
          <dt>Correct without help</dt>
          <dd>
            <span className="stat__number">
              {summary.independentCorrect} of {summary.scored}
            </span>
            {summary.scored > 0 ? <span className="stat__aside"> ({percent(summary.score)})</span> : null}
          </dd>
        </div>
        <div className="stat">
          <dt>XP earned</dt>
          <dd>
            <StarIcon size={18} /> <span className="stat__number">+{summary.xpEarned}</span>
          </dd>
        </div>
        <div className="stat">
          <dt>Streak</dt>
          <dd>
            <FlameIcon size={18} /> <span className="stat__number">{plural(summary.streak, "day")}</span>
            {summary.streakCredited ? <span className="stat__aside"> · today counts</span> : null}
          </dd>
        </div>
      </dl>

      {checkpoint ? (
        <div className={`notice ${checkpoint.passed ? "notice--success" : "notice--warn"}`}>
          {checkpoint.passed ? <CheckIcon /> : <InfoIcon />}
          <div>
            <p className="notice__title">
              {percent(checkpoint.score)} right without help.{" "}
              {checkpoint.passed
                ? "The lesson is complete."
                : summary.lessonCompleted
                  ? "This lesson stays completed."
                  : `${percent(checkpoint.requiredScore)} or more opens the next lesson.`}
            </p>
            {summary.accuracyBonus > 0 ? <p>Your accuracy earned {summary.accuracyBonus} bonus XP.</p> : null}
            {gaps.length > 0 ? (
              <>
                <p className="notice__subtitle">Coming back in your review</p>
                <p>
                  {checkpoint.passed
                    ? "These did not get a right answer without help this time. They do not hold you back; review will bring them round again."
                    : "These did not get a right answer without help this time. Review will bring them round again."}
                </p>
                <ul className="plain-list" data-testid="summary-gaps">
                  {gaps.map((gap, index) => (
                    <li key={index}>
                      <RichText text={gap} />
                    </li>
                  ))}
                </ul>
              </>
            ) : null}
            {recommendations.length > 0 ? (
              <>
                <p className="notice__subtitle">What to do next</p>
                <ul className="plain-list">
                  {recommendations.map((recommendation, index) => (
                    <li key={index}>
                      <RichText text={recommendation} />
                    </li>
                  ))}
                </ul>
              </>
            ) : null}
          </div>
        </div>
      ) : null}

      {summary.lessonCompleted && !checkpoint ? (
        <p className="inline-alert inline-alert--success">Lesson completed.</p>
      ) : null}

      {achievements.length > 0 ? (
        <div className="notice notice--success">
          <StarIcon />
          <div>
            <p className="notice__title">New {achievements.length === 1 ? "achievement" : "achievements"}</p>
            <ul className="plain-list">
              {achievements.map((achievement) => (
                <li key={achievement}>{achievement}</li>
              ))}
            </ul>
          </div>
        </div>
      ) : null}

      <StartFailureNotice failure={failure} busy={busy} onEndActive={() => void endActiveAndRetry()} />

      <div className="button-row button-row--stack">
        {summary.nextLessonId ? (
          <Link className="btn btn--accent btn--large" to={`/learn/lesson/${summary.nextLessonId}`} data-testid="summary-next">
            Next lesson <ArrowRightIcon />
          </Link>
        ) : null}
        {checkpoint && !checkpoint.passed && lessonId ? (
          <button
            type="button"
            className="btn btn--primary btn--large"
            disabled={busy}
            onClick={() => void start({ kind: "lesson", lessonId })}
            data-testid="summary-retry"
          >
            {busy ? "Preparing…" : "Try again with fresh questions"}
          </button>
        ) : null}
        {checkpoint && !checkpoint.passed && lessonId ? (
          <Link className="btn btn--secondary" to={`/learn/lesson/${lessonId}`}>
            Reread the lesson
          </Link>
        ) : null}
        {session.kind !== "lesson" ? (
          <Link className="btn btn--secondary" to="/review">
            Back to review
          </Link>
        ) : null}
        <Link className="btn btn--ghost" to="/learn" data-testid="summary-path">
          Back to path
        </Link>
      </div>
    </section>
  );
}
