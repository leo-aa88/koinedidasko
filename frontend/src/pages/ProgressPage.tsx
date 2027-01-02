import { unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import type { ProgressView, SectionProgress } from "../api/types";
import { useLoad } from "../api/useLoad";
import { useMe } from "../auth/AuthContext";
import { CheckIcon, FlameIcon, StarIcon } from "../components/Icons";
import { EmptyState, ErrorState, Loading } from "../components/States";
import { formatDate, plural } from "../lib/format";
import { usePageTitle } from "../lib/usePageTitle";

function SectionRow({ section }: { section: SectionProgress }) {
  return (
    <li className="section-progress">
      <h3 className="section-progress__title">{section.title}</h3>
      <div className="section-progress__groups">
        <div className="section-progress__group">
          <p className="section-progress__group-title">Covered</p>
          <dl className="mini-stats mini-stats--stack">
            <div>
              <dt>Lessons completed</dt>
              <dd>
                {section.lessonsCompleted} of {section.lessonsTotal}
              </dd>
            </div>
            {section.verbsTotal > 0 ? (
              <div>
                <dt>Verbs introduced</dt>
                <dd>
                  {section.verbsIntroduced} of {section.verbsTotal}
                </dd>
              </div>
            ) : null}
          </dl>
          <progress
            className="bar"
            value={section.lessonsCompleted}
            max={Math.max(section.lessonsTotal, 1)}
            aria-label={`${section.title}: lessons completed`}
          />
        </div>
        <div className="section-progress__group section-progress__group--memory">
          <p className="section-progress__group-title">Remembered after a delay</p>
          <dl className="mini-stats mini-stats--stack">
            <div>
              <dt>Retained</dt>
              <dd>
                {section.retained} of {section.tracked} tracked
              </dd>
            </div>
            <div>
              <dt>Weak</dt>
              <dd>{section.weak}</dd>
            </div>
          </dl>
          <progress
            className="bar bar--memory"
            value={section.retained}
            max={Math.max(section.tracked, 1)}
            aria-label={`${section.title}: retained after a delay`}
          />
        </div>
      </div>
    </li>
  );
}

function ProgressBody({ progress }: { progress: ProgressView }) {
  const me = useMe();
  const sections = progress.sections ?? [];
  const achievements = progress.achievements ?? [];
  const goalMet = progress.sessionsToday >= progress.dailyGoal;
  return (
    <>
      <section aria-labelledby="progress-course">
        <h2 id="progress-course">Course</h2>
        <div className="stat-grid stat-grid--two">
          <div className="stat stat--card">
            <p className="stat__label">Verbs introduced</p>
            <p className="stat__number">
              {progress.verbsIntroduced} <span className="stat__aside">of {progress.verbsTotal}</span>
            </p>
            <progress
              className="bar bar--accent"
              value={progress.verbsIntroduced}
              max={Math.max(progress.verbsTotal, 1)}
              aria-label="Verbs introduced"
            />
          </div>
          <div className="stat stat--card">
            <p className="stat__label">Lessons completed</p>
            <p className="stat__number">
              {progress.lessonsCompleted} <span className="stat__aside">of {progress.lessonsTotal}</span>
            </p>
            <progress
              className="bar"
              value={progress.lessonsCompleted}
              max={Math.max(progress.lessonsTotal, 1)}
              aria-label="Lessons completed"
            />
          </div>
        </div>
      </section>

      <section aria-labelledby="progress-habit">
        <h2 id="progress-habit">Effort</h2>
        <dl className="stat-grid">
          <div className="stat stat--card">
            <dt>
              <StarIcon size={16} /> XP
            </dt>
            <dd className="stat__number">{progress.xp}</dd>
          </div>
          <div className="stat stat--card">
            <dt>
              <FlameIcon size={16} /> Streak
            </dt>
            <dd className="stat__number">{plural(progress.streak, "day")}</dd>
          </div>
          <div className="stat stat--card">
            <dt>Longest streak</dt>
            <dd className="stat__number">{plural(progress.longestStreak, "day")}</dd>
          </div>
          <div className="stat stat--card">
            <dt>Today</dt>
            <dd>
              <span className="stat__number">
                {progress.sessionsToday} <span className="stat__aside">of {progress.dailyGoal}</span>
              </span>
              <span className="stat__aside">
                {" "}
                {progress.dailyGoal === 1 ? "session" : "sessions"}
                {goalMet ? (
                  <span className="goal-met">
                    <CheckIcon size={14} /> goal met
                  </span>
                ) : null}
              </span>
            </dd>
          </div>
        </dl>
      </section>

      <section aria-labelledby="progress-memory">
        <h2 id="progress-memory">Memory</h2>
        <p className="callout">
          XP reflects effort: it grows whenever you practise. “Retained” reflects memory: it counts only what you still
          answered correctly after a delay.
        </p>
        <dl className="stat-grid">
          <div className="stat stat--card stat--memory">
            <dt>Retained</dt>
            <dd className="stat__number">{progress.retained}</dd>
          </div>
          <div className="stat stat--card">
            <dt>Weak</dt>
            <dd className="stat__number">{progress.weak}</dd>
          </div>
          <div className="stat stat--card">
            <dt>Due now</dt>
            <dd className="stat__number">{progress.due}</dd>
          </div>
          <div className="stat stat--card">
            <dt>Tracked</dt>
            <dd className="stat__number">{progress.tracked}</dd>
          </div>
        </dl>
      </section>

      <section aria-labelledby="progress-sections">
        <h2 id="progress-sections">By section</h2>
        {sections.length === 0 ? (
          <EmptyState title="No sections yet">
            <p>Section progress appears here once lessons are published.</p>
          </EmptyState>
        ) : (
          <ul className="section-progress-list">
            {sections.map((section) => (
              <SectionRow key={section.id} section={section} />
            ))}
          </ul>
        )}
      </section>

      <section aria-labelledby="progress-achievements">
        <h2 id="progress-achievements">Achievements</h2>
        {achievements.length === 0 ? (
          <EmptyState title="No achievements yet">
            <p>Pass your first lesson to earn one.</p>
          </EmptyState>
        ) : (
          <ul className="achievements">
            {achievements.map((achievement) => (
              <li key={achievement.id} className="achievement">
                <StarIcon />
                <span className="achievement__title">{achievement.title}</span>
                <span className="muted">{formatDate(achievement.earnedAt, me.user.timezone)}</span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </>
  );
}

export function ProgressPage() {
  usePageTitle("Progress");
  const client = useApiClient();
  const progress = useLoad("progress", () => unwrapData(client.GET("/api/v1/progress")));
  return (
    <div className="progress-page">
      <header className="page-head">
        <h1>Progress</h1>
        <p>What you have covered, how much effort you have put in, and what has stuck.</p>
      </header>
      {progress.status === "loading" ? <Loading label="Loading your progress" /> : null}
      {progress.status === "error" ? <ErrorState error={progress.error} onRetry={progress.reload} /> : null}
      {progress.status === "ready" ? <ProgressBody progress={progress.data} /> : null}
    </div>
  );
}
