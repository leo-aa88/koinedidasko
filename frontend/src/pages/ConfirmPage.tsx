import { useState, useSyncExternalStore } from "react";
import { Link, Navigate } from "react-router";

import { describeError, errorStatus, unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import { useAuth } from "../auth/AuthContext";
import { clearConfirmToken, peekConfirmToken, subscribeConfirmToken } from "../auth/confirmToken";
import { InlineAlert, Loading } from "../components/States";
import { forgetPendingEmail } from "../lib/pendingEmail";
import { usePageTitle } from "../lib/usePageTitle";

type Phase = "idle" | "working" | "invalid" | "done";

/**
 * Landing page of the emailed link. Opening it consumes nothing: the token
 * has already been moved from the URL fragment into memory (see
 * auth/confirmToken), and only the Continue button posts it. Link scanners
 * that merely fetch the page therefore never use up the link.
 */
export function ConfirmPage() {
  usePageTitle("Finish signing in");
  const client = useApiClient();
  const { state, refresh } = useAuth();
  const token = useSyncExternalStore(subscribeConfirmToken, peekConfirmToken);
  const [phase, setPhase] = useState<Phase>("idle");
  const [error, setError] = useState<string | null>(null);

  async function confirm() {
    if (!token || phase === "working") {
      return;
    }
    setPhase("working");
    setError(null);
    try {
      await unwrapData(client.POST("/api/v1/auth/confirm", { body: { token } }));
      await refresh();
      setPhase("done");
      clearConfirmToken();
      forgetPendingEmail();
    } catch (failure) {
      const status = errorStatus(failure);
      if (status !== undefined && status >= 400 && status < 500 && status !== 429) {
        // Wrong, expired or used: the server does not say which, and neither do we.
        clearConfirmToken();
        setPhase("invalid");
      } else {
        setError(describeError(failure));
        setPhase("idle");
      }
    }
  }

  if (phase === "done") {
    return <Navigate to="/learn" replace />;
  }
  if (phase === "working") {
    return (
      <div className="narrow">
        <h1>Finish signing in</h1>
        <Loading label="Signing you in" />
      </div>
    );
  }
  if (token && phase === "idle") {
    return (
      <div className="narrow">
        <h1>Finish signing in</h1>
        <p>Press Continue to sign in on this device. The link works once.</p>
        {error ? <InlineAlert>{error}</InlineAlert> : null}
        <button type="button" className="btn btn--primary" onClick={() => void confirm()} data-testid="confirm-continue">
          Continue
        </button>
      </div>
    );
  }
  if (phase === "idle" && state.status === "loading") {
    return <Loading />;
  }
  if (phase === "idle" && state.status === "authenticated") {
    // No token to use and already signed in (for example after a reload).
    return <Navigate to="/learn" replace />;
  }
  return (
    <div className="narrow">
      <h1>This link can’t be used</h1>
      <p>This link is invalid, expired or already used. Sign-in links last 15 minutes and work once.</p>
      <p>
        <Link className="btn btn--primary" to="/">
          Request a new link
        </Link>
      </p>
    </div>
  );
}
