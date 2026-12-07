import { useEffect, useState } from "react";
import { Link, useLocation } from "react-router";

import { describeError, unwrapData } from "../api/call";
import { apiPath, useApiClient } from "../api/client";
import { InlineAlert } from "../components/States";
import { recallPendingEmail } from "../lib/pendingEmail";
import { usePageTitle } from "../lib/usePageTitle";

function emailFromState(state: unknown): string | null {
  if (state !== null && typeof state === "object" && "email" in state) {
    const email = (state as { email?: unknown }).email;
    return typeof email === "string" ? email : null;
  }
  return null;
}

/**
 * Local development only: the backend's fake mail sink exposes the newest
 * link for an address. The route is not part of the API schema and answers
 * 404 in production, in which case nothing is shown.
 */
async function fetchDevLink(email: string): Promise<string | null> {
  try {
    const baseUrl = import.meta.env.VITE_API_URL ?? "";
    const response = await fetch(baseUrl + apiPath(`/dev/mailbox?email=${encodeURIComponent(email)}`), {
      credentials: "same-origin",
    });
    if (!response.ok) {
      return null;
    }
    const body: unknown = await response.json();
    const link = (body as { data?: { link?: unknown } } | null)?.data?.link;
    return typeof link === "string" && /^https?:\/\//.test(link) ? link : null;
  } catch {
    return null;
  }
}

export function CheckEmailPage() {
  usePageTitle("Check your email");
  const client = useApiClient();
  const location = useLocation();
  const [email] = useState(() => emailFromState(location.state) ?? recallPendingEmail());
  const [devLink, setDevLink] = useState<string | null>(null);
  const [requests, setRequests] = useState(0);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<{ tone: "info" | "error"; text: string } | null>(null);

  useEffect(() => {
    if (!email) {
      return;
    }
    let active = true;
    void fetchDevLink(email).then((link) => {
      if (active) {
        setDevLink(link);
      }
    });
    return () => {
      active = false;
    };
  }, [email, requests]);

  async function resend() {
    if (!email || busy) {
      return;
    }
    setBusy(true);
    setMessage(null);
    try {
      await unwrapData(client.POST("/api/v1/auth/link", { body: { email } }));
      setMessage({ tone: "info", text: "A new link was requested. Use the newest one." });
      setRequests((count) => count + 1);
    } catch (failure) {
      setMessage({ tone: "error", text: describeError(failure) });
    } finally {
      setBusy(false);
    }
  }

  if (!email) {
    return (
      <div className="narrow">
        <h1>Check your email</h1>
        <p>To get a sign-in link, enter your email address on the sign-in page.</p>
        <p>
          <Link className="btn btn--primary" to="/">
            Go to sign in
          </Link>
        </p>
      </div>
    );
  }

  return (
    <div className="narrow">
      <h1>Check your email</h1>
      <p>
        If <strong className="break-anywhere">{email}</strong> can receive mail, a sign-in link is on its way.
      </p>
      <ul className="plain-list">
        <li>Use the newest link. If you ask for another one, earlier links may stop working.</li>
        <li>The link expires in 15 minutes and works once.</li>
        <li>You can open it on this device or on another one.</li>
      </ul>

      {devLink ? (
        <section className="devbox" aria-labelledby="devbox-title">
          <h2 id="devbox-title" className="devbox__title">
            Development mailbox
          </h2>
          <p>Local development only — no email was sent. This is the link the email would contain.</p>
          <a className="btn btn--secondary" href={devLink} data-testid="dev-mail-link">
            Open the sign-in link
          </a>
        </section>
      ) : null}

      {message ? <InlineAlert tone={message.tone}>{message.text}</InlineAlert> : null}
      <div className="button-row">
        <button type="button" className="btn btn--secondary" onClick={() => void resend()} disabled={busy}>
          {busy ? "Requesting…" : "Send a new link"}
        </button>
        <Link className="btn btn--ghost" to="/">
          Use a different email
        </Link>
      </div>
      <p className="muted">Nothing after a few minutes? Check your spam folder, then ask for a new link.</p>
    </div>
  );
}
