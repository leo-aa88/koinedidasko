import { useState } from "react";
import { Link, useParams } from "react-router";

import { describeError, errorStatus, unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import type { SessionView } from "../api/types";
import { useLoad } from "../api/useLoad";
import { useAuth } from "../auth/AuthContext";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { RichText } from "../components/Greek";
import { InfoIcon } from "../components/Icons";
import { ErrorState, InlineAlert, Loading } from "../components/States";
import { usePageTitle } from "../lib/usePageTitle";
import { ItemPlayer } from "./session/ItemPlayer";
import { SummaryPanel } from "./session/SummaryPanel";

const KIND_LABEL: Record<SessionView["kind"], string> = {
  lesson: "Lesson practice",
  review: "Review",
  practice: "Optional practice",
};

function SessionPlayer({ sessionId }: { sessionId: string }) {
  const client = useApiClient();
  const { refresh } = useAuth();
  const load = useLoad(
    `session:${sessionId}`,
    () => unwrapData(client.GET("/api/v1/sessions/{id}", { params: { path: { id: sessionId } } })),
    { keepPrevious: true },
  );
  const [movedNotice, setMovedNotice] = useState(false);
  const [advanced, setAdvanced] = useState(false);
  const [endOpen, setEndOpen] = useState(false);
  const [ending, setEnding] = useState(false);
  const [endError, setEndError] = useState<string | null>(null);

  const session = load.status === "ready" ? load.data : undefined;
  usePageTitle(session ? KIND_LABEL[session.kind] : "Session");

  if (load.status === "loading") {
    return (
      <>
        <h1>Session</h1>
        <Loading label="Opening your session" />
      </>
    );
  }
  if (load.status === "error") {
    const missing = errorStatus(load.error) === 404;
    return (
      <div className="narrow">
        <h1>{missing ? "Session not found" : "Session"}</h1>
        {missing ? (
          <>
            <p>There is no session at this address, or it belongs to another account.</p>
            <Link className="btn btn--primary" to="/learn">
              Back to your path
            </Link>
          </>
        ) : (
          <ErrorState error={load.error} onRetry={load.reload}>
            <Link className="btn btn--ghost" to="/learn">
              Back to your path
            </Link>
          </ErrorState>
        )}
      </div>
    );
  }

  const current = load.data;
  const item = current.item;
  const active = current.status === "active";

  function handleSession(next: SessionView) {
    if (next.item?.id !== item?.id || next.status !== "active") {
      setAdvanced(true);
    }
    setMovedNotice(false);
    load.mutate(next);
    // XP and streak in the header follow the answer.
    void refresh();
  }

  function handleConflict() {
    // Another tab or device moved the session on: show the server's state.
    setMovedNotice(true);
    setAdvanced(true);
    load.reload();
  }

  async function endSession() {
    setEnding(true);
    setEndError(null);
    try {
      const next = await unwrapData(
        client.POST("/api/v1/sessions/{id}/abandon", { params: { path: { id: current.id } } }),
      );
      setEndOpen(false);
      handleSession(next);
    } catch (failure) {
      if (errorStatus(failure) === 409) {
        setEndOpen(false);
        handleConflict();
      } else {
        setEndError(describeError(failure));
      }
    } finally {
      setEnding(false);
    }
  }

  const answered = current.position + (item?.feedback ? 1 : 0);
  const total = Math.max(current.total, 1);
  return (
    <div className="session">
      <header className="session__head">
        <div className="session__titles">
          <p className="eyebrow">{KIND_LABEL[current.kind]}</p>
          <h1 className="session__title">
            {current.lessonTitle ? <RichText text={current.lessonTitle} /> : KIND_LABEL[current.kind]}
          </h1>
        </div>
        {active ? (
          <button
            type="button"
            className="btn btn--ghost btn--small"
            onClick={() => {
              setEndError(null);
              setEndOpen(true);
            }}
            data-testid="end-session"
          >
            End session
          </button>
        ) : null}
      </header>

      {active ? (
        <div className="session__progress">
          <progress className="bar bar--accent" value={Math.min(answered, total)} max={total} aria-label="Session progress" />
          <p className="session__count" aria-live="polite">
            Question {Math.min(current.position + 1, total)} of {current.total}
          </p>
        </div>
      ) : null}

      {movedNotice ? (
        <InlineAlert tone="info">
          This session was continued in another tab or on another device. You are now seeing where it stands.
        </InlineAlert>
      ) : null}

      {active && current.stale ? (
        <div className="notice notice--info" role="note">
          <InfoIcon />
          <div>
            <p className="notice__title">The course content was updated after this session was prepared.</p>
            <p>You can finish it as it is, or end it and start a fresh one. Your answers so far are kept either way.</p>
            <button type="button" className="btn btn--secondary btn--small" onClick={() => setEndOpen(true)}>
              End this session
            </button>
          </div>
        </div>
      ) : null}

      {active && item ? (
        <ItemPlayer
          key={item.id}
          sessionId={current.id}
          item={item}
          focusOnMount={advanced}
          onSession={handleSession}
          onConflict={handleConflict}
        />
      ) : null}

      {active && !item ? (
        <ErrorState message="The next question could not be loaded." onRetry={load.reload} />
      ) : null}

      {current.status === "completed" && current.summary ? (
        <SummaryPanel session={current} summary={current.summary} />
      ) : null}

      {current.status === "completed" && !current.summary ? (
        <div className="state state--empty">
          <p className="state__title">This session is finished.</p>
          <Link className="btn btn--primary" to="/learn">
            Back to path
          </Link>
        </div>
      ) : null}

      {current.status === "abandoned" ? (
        <div className="state state--empty" data-testid="session-ended">
          <p className="state__title">This session was ended.</p>
          <p>The answers you gave were kept.</p>
          <div className="button-row">
            {current.lessonId ? (
              <Link className="btn btn--secondary" to={`/learn/lesson/${current.lessonId}`}>
                Back to the lesson
              </Link>
            ) : (
              <Link className="btn btn--secondary" to="/review">
                Back to review
              </Link>
            )}
            <Link className="btn btn--primary" to="/learn">
              Back to path
            </Link>
          </div>
        </div>
      ) : null}

      <ConfirmDialog
        open={endOpen}
        title="End this session?"
        confirmLabel={ending ? "Ending…" : "End session"}
        cancelLabel="Keep going"
        confirmTestId="end-session-confirm"
        busy={ending}
        onConfirm={() => void endSession()}
        onCancel={() => setEndOpen(false)}
      >
        <p>
          The answers you have given are kept. The session will not count as a completed
          {current.kind === "lesson" ? " lesson practice" : " session"}, and you can start a new one at any time.
        </p>
        {endError ? <InlineAlert>{endError}</InlineAlert> : null}
      </ConfirmDialog>
    </div>
  );
}

export function SessionPage() {
  const { id = "" } = useParams();
  return <SessionPlayer key={id} sessionId={id} />;
}
