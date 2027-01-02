import { Link } from "react-router";

import { unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import type { CurriculumView, LessonSummary, SectionView } from "../api/types";
import { useLoad } from "../api/useLoad";
import { useMe } from "../auth/AuthContext";
import { Greek, RichText } from "../components/Greek";
import { ArrowRightIcon, CheckIcon, CircleIcon, HalfCircleIcon, LockIcon } from "../components/Icons";
import { EmptyState, ErrorState, Loading } from "../components/States";
import { percent } from "../lib/format";
import { usePageTitle } from "../lib/usePageTitle";

const STATUS_LABEL: Record<LessonSummary["status"], string> = {
  locked: "Locked",
  available: "Ready",
  in_progress: "In progress",
  completed: "Completed",
};

function StatusIcon({ status }: { status: LessonSummary["status"] }) {
  switch (status) {
    case "completed":
      return <CheckIcon size={18} />;
    case "in_progress":
      return <HalfCircleIcon size={18} />;
    case "locked":
      return <LockIcon size={18} />;
    default:
      return <CircleIcon size={18} />;
  }
}

const KIND_TAG: Record<string, string> = {
  capstone: "New Testament capstone",
  challenge: "Section challenge",
};

function LessonNode({ lesson }: { lesson: LessonSummary }) {
  const newVerbs = lesson.newVerbs ?? [];
  const body = (
    <>
      <span className="lesson-node__marker" aria-hidden="true">
        <StatusIcon status={lesson.status} />
      </span>
      <span className="lesson-node__body">
        <span className="lesson-node__top">
          <span className="lesson-node__title">
            <RichText text={lesson.title} />
          </span>
          <span className={`status status--${lesson.status}`}>{STATUS_LABEL[lesson.status]}</span>
        </span>
        <span className="lesson-node__summary">
          <RichText text={lesson.summary} />
        </span>
        <span className="lesson-node__meta">
          {KIND_TAG[lesson.kind] ? <span className="tag tag--plain">{KIND_TAG[lesson.kind]}</span> : null}
          {newVerbs.length > 0 ? (
            <span className="lesson-node__verbs">
              New {newVerbs.length === 1 ? "verb" : "verbs"}:{" "}
              {newVerbs.map((verb, index) => (
                <span key={verb}>
                  {index > 0 ? ", " : ""}
                  <Greek>{verb}</Greek>
                </span>
              ))}
            </span>
          ) : null}
          {lesson.bestScore > 0 ? <span>Best score {percent(lesson.bestScore)}</span> : null}
        </span>
        {lesson.status === "locked" && lesson.lockedReason ? (
          <span className="lesson-node__locked">
            <RichText text={lesson.lockedReason} />
          </span>
        ) : null}
      </span>
    </>
  );
  const common = {
    className: `lesson-node lesson-node--${lesson.status}`,
    "data-testid": "lesson-link",
    "data-lesson-id": lesson.id,
    "data-status": lesson.status,
  };
  return (
    <li className="path__item">
      {lesson.status === "locked" ? (
        <div {...common}>{body}</div>
      ) : (
        <Link {...common} to={`/learn/lesson/${lesson.id}`}>
          {body}
        </Link>
      )}
    </li>
  );
}

function Section({ section }: { section: SectionView }) {
  const subsections = section.subsections ?? [];
  const headingId = `section-${section.id}`;
  return (
    <section className={`path-section path-section--${section.status}`} aria-labelledby={headingId}>
      <header className="path-section__head">
        <p className="path-section__eyebrow">
          Section {section.order}
          {section.draft ? <span className="status status--locked">Draft</span> : null}
          {section.status === "locked" ? (
            <span className="status status--locked">
              <LockIcon size={14} /> Locked
            </span>
          ) : null}
          {section.status === "completed" ? (
            <span className="status status--completed">
              <CheckIcon size={14} /> Completed
            </span>
          ) : null}
        </p>
        <h2 id={headingId} className="path-section__title">
          {section.title}
        </h2>
        <p className="path-section__summary">
          <RichText text={section.summary} />
        </p>
        <dl className="mini-stats">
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
      </header>
      {subsections.map((subsection) => (
        <div key={subsection.id} className="subsection">
          <h3 className="subsection__title">{subsection.title}</h3>
          {subsection.sharedNote ? (
            <p className="subsection__note">
              <RichText text={subsection.sharedNote} />
            </p>
          ) : null}
          <ol className="path">
            {(subsection.lessons ?? []).map((lesson) => (
              <LessonNode key={lesson.id} lesson={lesson} />
            ))}
          </ol>
        </div>
      ))}
    </section>
  );
}

function findLesson(curriculum: CurriculumView, id: string | undefined): LessonSummary | undefined {
  if (!id) {
    return undefined;
  }
  for (const section of curriculum.sections ?? []) {
    for (const subsection of section.subsections ?? []) {
      for (const lesson of subsection.lessons ?? []) {
        if (lesson.id === id) {
          return lesson;
        }
      }
    }
  }
  return undefined;
}

const SESSION_KIND: Record<string, string> = {
  lesson: "lesson practice",
  review: "review session",
  practice: "optional practice session",
};

function NextUp({ curriculum }: { curriculum: CurriculumView }) {
  const active = curriculum.activeSession;
  if (active) {
    const lesson = findLesson(curriculum, active.lessonId);
    return (
      <section className="next-up" aria-labelledby="next-up-title">
        <div>
          <h2 id="next-up-title" className="next-up__title">
            You have an unfinished {SESSION_KIND[active.kind] ?? "session"}
          </h2>
          {lesson ? (
            <p className="next-up__detail">
              <RichText text={lesson.title} />
            </p>
          ) : null}
        </div>
        <Link className="btn btn--accent btn--large" to={`/session/${active.id}`} data-testid="resume-session">
          Resume <ArrowRightIcon />
        </Link>
      </section>
    );
  }
  const next = findLesson(curriculum, curriculum.nextLessonId);
  if (curriculum.nextLessonId) {
    const started = next?.status === "in_progress";
    return (
      <section className="next-up" aria-labelledby="next-up-title">
        <div>
          <h2 id="next-up-title" className="next-up__title">
            {started ? "Pick up where you left off" : curriculum.verbsIntroduced === 0 ? "Start here" : "Next lesson"}
          </h2>
          {next ? (
            <p className="next-up__detail">
              <RichText text={next.title} />
            </p>
          ) : null}
        </div>
        <Link
          className="btn btn--accent btn--large"
          to={`/learn/lesson/${curriculum.nextLessonId}`}
          data-testid="continue-learning"
        >
          {started ? "Resume" : curriculum.verbsIntroduced === 0 ? "Start" : "Continue"} <ArrowRightIcon />
        </Link>
      </section>
    );
  }
  return (
    <section className="next-up" aria-labelledby="next-up-title">
      <div>
        <h2 id="next-up-title" className="next-up__title">
          You have finished every lesson published so far
        </h2>
        <p className="next-up__detail">Keep what you learned fresh with a review.</p>
      </div>
      <Link className="btn btn--accent btn--large" to="/review">
        Go to review <ArrowRightIcon />
      </Link>
    </section>
  );
}

export function LearnPage() {
  usePageTitle("Your path");
  const client = useApiClient();
  const me = useMe();
  const curriculum = useLoad("curriculum", () => unwrapData(client.GET("/api/v1/curriculum")));

  if (curriculum.status === "loading") {
    return (
      <>
        <h1>Your path</h1>
        <Loading label="Loading your path" />
      </>
    );
  }
  if (curriculum.status === "error") {
    return (
      <>
        <h1>Your path</h1>
        <ErrorState error={curriculum.error} onRetry={curriculum.reload} />
      </>
    );
  }
  const data = curriculum.data;
  const sections = data.sections ?? [];
  return (
    <div className="learn">
      <header className="page-head">
        <h1>Your path</h1>
        <div className="verbs-meter">
          <p className="verbs-meter__text">
            <strong>
              {data.verbsIntroduced} of {data.verbsTotal}
            </strong>{" "}
            verbs introduced
          </p>
          <progress
            className="bar bar--accent"
            value={data.verbsIntroduced}
            max={Math.max(data.verbsTotal, 1)}
            aria-label="Verbs introduced"
          />
        </div>
      </header>
      <NextUp curriculum={data} />
      {me.user.timezoneConfirmed ? null : (
        <p className="inline-alert inline-alert--info">
          Your streak counts days in your time zone. <Link to="/settings">Confirm your time zone</Link> so the right
          days are counted.
        </p>
      )}
      {sections.length === 0 ? (
        <EmptyState title="No lessons yet">
          <p>No sections have been published yet. Please check back soon.</p>
        </EmptyState>
      ) : (
        sections.map((section) => <Section key={section.id} section={section} />)
      )}
    </div>
  );
}
