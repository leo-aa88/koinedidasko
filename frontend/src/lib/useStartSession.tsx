import { useCallback, useRef, useState } from "react";
import { Link, useNavigate } from "react-router";

import { describeError, errorStatus, unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import type { ActiveSession, StartSessionBody } from "../api/types";

export type StartFailure =
  /** 409: another session is unfinished. `active` is it, when it could be found. */
  | { kind: "conflict"; message: string; active?: ActiveSession }
  /** 422: nothing to build a session from (for a review: nothing is due). */
  | { kind: "nothing"; message: string }
  /** 403: the material is locked. */
  | { kind: "locked"; message: string }
  | { kind: "error"; message: string };

/**
 * POST /sessions and go to the player. The server allows one unfinished
 * session per learner; when another one is in the way it answers 409, and
 * the learner is offered to resume it or end it.
 */
export function useStartSession() {
  const client = useApiClient();
  const navigate = useNavigate();
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<StartFailure | null>(null);
  const lastBody = useRef<StartSessionBody | null>(null);

  const start = useCallback(
    async (body: StartSessionBody) => {
      lastBody.current = body;
      setBusy(true);
      setFailure(null);
      try {
        const session = await unwrapData(client.POST("/api/v1/sessions", { body }));
        await navigate(`/session/${session.id}`);
      } catch (error) {
        const status = errorStatus(error);
        const message = describeError(error);
        if (status === 409) {
          let active: ActiveSession | undefined;
          try {
            active = (await unwrapData(client.GET("/api/v1/curriculum"))).activeSession;
          } catch {
            // The message alone still tells the learner what is in the way.
          }
          setFailure({ kind: "conflict", message, active });
        } else if (status === 422) {
          setFailure({ kind: "nothing", message });
        } else if (status === 403) {
          setFailure({ kind: "locked", message });
        } else {
          setFailure({ kind: "error", message });
        }
      } finally {
        setBusy(false);
      }
    },
    [client, navigate],
  );

  /** End the session that is in the way, then start the one that was asked for. */
  const endActiveAndRetry = useCallback(async () => {
    if (failure?.kind !== "conflict" || !failure.active) {
      return;
    }
    setBusy(true);
    try {
      await unwrapData(
        client.POST("/api/v1/sessions/{id}/abandon", { params: { path: { id: failure.active.id } } }),
      );
    } catch (error) {
      // Already finished or ended elsewhere is fine; anything else is reported.
      if (errorStatus(error) !== 409) {
        setFailure({ kind: "error", message: describeError(error) });
        setBusy(false);
        return;
      }
    }
    if (lastBody.current) {
      await start(lastBody.current);
    } else {
      setBusy(false);
    }
  }, [client, failure, start]);

  return { start, busy, failure, endActiveAndRetry, clearFailure: () => setFailure(null) };
}

const KIND_LABEL: Record<string, string> = {
  lesson: "lesson practice",
  review: "review",
  practice: "optional practice",
};

/** Explains why a session could not be started, with the ways forward. */
export function StartFailureNotice({
  failure,
  busy,
  onEndActive,
}: {
  failure: StartFailure | null;
  busy: boolean;
  onEndActive: () => void;
}) {
  if (!failure) {
    return null;
  }
  if (failure.kind !== "conflict") {
    return (
      <p className={`inline-alert inline-alert--${failure.kind === "nothing" ? "info" : "error"}`} role="alert">
        {failure.message}
      </p>
    );
  }
  return (
    <div className="notice notice--warn" role="alert">
      <div>
        <p className="notice__title">{failure.message}</p>
        {failure.active ? (
          <>
            <p>
              The unfinished session is a {KIND_LABEL[failure.active.kind] ?? failure.active.kind} session. Ending it
              keeps the answers you already gave.
            </p>
            <div className="button-row">
              <Link className="btn btn--primary btn--small" to={`/session/${failure.active.id}`}>
                Resume it
              </Link>
              <button type="button" className="btn btn--secondary btn--small" onClick={onEndActive} disabled={busy}>
                End it and start this one
              </button>
            </div>
          </>
        ) : null}
      </div>
    </div>
  );
}
