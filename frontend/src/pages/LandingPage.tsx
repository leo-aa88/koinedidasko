import { useState, type FormEvent } from "react";
import { Navigate, useNavigate } from "react-router";

import { describeError, fieldMessages, unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import { useAuth, type SignedOutNotice } from "../auth/AuthContext";
import { Brick } from "../components/Brick";
import { Greek } from "../components/Greek";
import { InlineAlert, Loading } from "../components/States";
import { rememberPendingEmail } from "../lib/pendingEmail";
import { usePageTitle } from "../lib/usePageTitle";

const NOTICES: Record<SignedOutNotice, string> = {
  expired: "Your session has ended. Sign in again to pick up where you left off.",
  "signed-out": "You are signed out.",
  deleted: "Your account and all of its data have been deleted.",
};

export function LandingPage() {
  usePageTitle("Learn Koine Greek verbs");
  const client = useApiClient();
  const navigate = useNavigate();
  const { state } = useAuth();
  const [email, setEmail] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  if (state.status === "loading") {
    return <Loading />;
  }
  if (state.status === "authenticated") {
    return <Navigate to="/learn" replace />;
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    const address = email.trim();
    if (address === "" || busy) {
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await unwrapData(client.POST("/api/v1/auth/link", { body: { email: address } }));
      rememberPendingEmail(address);
      await navigate("/auth/check-email", { state: { email: address } });
    } catch (failure) {
      const details = fieldMessages(failure);
      setError(details.length > 0 ? details.join(" ") : describeError(failure));
      setBusy(false);
    }
  }

  const notice = state.status === "anonymous" ? state.notice : undefined;
  return (
    <div className="landing">
      {notice ? <InlineAlert tone="info">{NOTICES[notice]}</InlineAlert> : null}
      <section className="landing__hero">
        <h1 className="landing__title">Read Greek verbs, one brick at a time</h1>
        <p className="landing__lead">
          Koine Didasko teaches the indicative verbs of New Testament Greek: what each piece of a verb means, how the
          pieces snap together, and how to recognise them in real verses.
        </p>
        <p>
          Short lessons introduce one verb or one new mechanism at a time, then bring earlier material back for review
          before it fades. There are no timers and no lives, only steady practice with explanations.
        </p>
        <figure className="landing__demo">
          <div className="brick-row" role="img" aria-label="lambda upsilon, the stem, plus omicron, the connecting vowel, plus mu epsilon nu, the personal ending">
            <span className="brick-row__item">
              <Brick text="λυ" label="stem" kind="stem" />
            </span>
            <span className="brick-row__item">
              <Brick text="ο" label="connecting vowel" kind="vowel" />
            </span>
            <span className="brick-row__item">
              <Brick text="μεν" label="personal ending" kind="ending" />
            </span>
          </div>
          <figcaption>
            <Greek className="landing__demo-word">λύομεν</Greek> “we are loosing”
          </figcaption>
        </figure>
      </section>

      <section className="card landing__signin" aria-labelledby="signin-title">
        <h2 id="signin-title">Sign in or start learning</h2>
        <p>No password needed. Enter your email address and we will send you a one-time sign-in link.</p>
        <form onSubmit={(event) => void submit(event)}>
          <label className="field">
            <span className="field__label">Email address</span>
            <input
              className="input"
              type="email"
              name="email"
              autoComplete="email"
              inputMode="email"
              autoCapitalize="none"
              spellCheck={false}
              required
              maxLength={254}
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              data-testid="email-input"
              aria-describedby={error ? "signin-error" : undefined}
            />
          </label>
          {error ? (
            <p className="inline-alert inline-alert--error" role="alert" id="signin-error">
              {error}
            </p>
          ) : null}
          <button type="submit" className="btn btn--primary btn--block" disabled={busy} data-testid="send-link">
            {busy ? "Sending…" : "Email me a sign-in link"}
          </button>
        </form>
        <p className="landing__fine">
          A new account is created the first time you confirm a link. Your email address is used only to sign you in
          and to keep your progress.
        </p>
      </section>
    </div>
  );
}
