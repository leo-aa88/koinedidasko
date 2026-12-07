import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router";

import { describeError, errorStatus, fieldMessages, unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import { useAuth, useMe } from "../auth/AuthContext";
import { InfoIcon } from "../components/Icons";
import { InlineAlert } from "../components/States";
import { usePageTitle } from "../lib/usePageTitle";

type Status = { tone: "success" | "error"; text: string } | null;

function detectTimeZone(): string | null {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || null;
  } catch {
    return null;
  }
}

/** Every IANA zone the browser knows, or null when it cannot list them. */
function listTimeZones(): string[] | null {
  try {
    const zones = Intl.supportedValuesOf("timeZone");
    return zones.length > 0 ? zones : null;
  } catch {
    return null;
  }
}

function TimeZoneForm() {
  const client = useApiClient();
  const me = useMe();
  const { setMe } = useAuth();
  const [detected] = useState(detectTimeZone);
  const [known] = useState(listTimeZones);
  const confirmed = me.user.timezoneConfirmed;
  const [zone, setZone] = useState(confirmed ? me.user.timezone : (detected ?? me.user.timezone));
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<Status>(null);

  // The saved zone and the detected one are always offered, even if the
  // browser's own list leaves them out (it omits "UTC", for example).
  const options = known ? Array.from(new Set([me.user.timezone, ...(detected ? [detected] : []), "UTC", ...known])).sort() : null;

  async function save(event: FormEvent) {
    event.preventDefault();
    const timezone = zone.trim();
    if (timezone === "" || busy) {
      return;
    }
    setBusy(true);
    setStatus(null);
    try {
      const updated = await unwrapData(client.PATCH("/api/v1/me", { body: { timezone } }));
      setMe(updated);
      setStatus({ tone: "success", text: `Time zone saved: ${updated.user.timezone}.` });
    } catch (failure) {
      const details = fieldMessages(failure);
      setStatus({ tone: "error", text: details.length > 0 ? details.join(" ") : describeError(failure) });
    } finally {
      setBusy(false);
    }
  }

  const unchanged = confirmed && zone === me.user.timezone;
  return (
    <section className="card" aria-labelledby="tz-title">
      <h2 id="tz-title">Time zone</h2>
      {confirmed ? null : (
        <div className="notice notice--info" role="note">
          <InfoIcon />
          <p>
            Please confirm your time zone.
            {detected ? ` This device reports ${detected}.` : ""} Your streak counts days in the zone you choose; until
            you confirm, {me.user.timezone} is used.
          </p>
        </div>
      )}
      <form onSubmit={(event) => void save(event)}>
        <label className="field">
          <span className="field__label">Your time zone</span>
          {options ? (
            <select className="input" value={zone} onChange={(event) => setZone(event.target.value)} data-testid="timezone-select">
              {options.map((name) => (
                <option key={name} value={name}>
                  {name.replaceAll("_", " ")}
                </option>
              ))}
            </select>
          ) : (
            <input
              className="input"
              type="text"
              value={zone}
              onChange={(event) => setZone(event.target.value)}
              placeholder="Europe/Athens"
              autoCapitalize="none"
              autoCorrect="off"
              spellCheck={false}
              maxLength={64}
              aria-describedby="tz-format"
              data-testid="timezone-select"
            />
          )}
        </label>
        {options ? null : (
          <p className="muted" id="tz-format">
            Use an IANA name such as Europe/Athens or America/Sao_Paulo.
          </p>
        )}
        <p className="muted">A change applies from now on. Streak days already counted are not recalculated.</p>
        {status ? <InlineAlert tone={status.tone}>{status.text}</InlineAlert> : null}
        <button type="submit" className="btn btn--primary" disabled={busy || unchanged} data-testid="timezone-save">
          {busy ? "Saving…" : confirmed ? "Save time zone" : "Confirm time zone"}
        </button>
      </form>
    </section>
  );
}

function DailyGoalForm() {
  const client = useApiClient();
  const me = useMe();
  const { setMe } = useAuth();
  // The choice shows at once; it falls back to the saved goal if saving fails.
  const [pending, setPending] = useState<number | null>(null);
  const [status, setStatus] = useState<Status>(null);
  const busy = pending !== null;
  const selected = pending ?? me.user.dailyGoal;

  async function choose(dailyGoal: number) {
    if (busy || dailyGoal === me.user.dailyGoal) {
      return;
    }
    setPending(dailyGoal);
    setStatus(null);
    try {
      const updated = await unwrapData(client.PATCH("/api/v1/me", { body: { dailyGoal } }));
      setMe(updated);
      setStatus({
        tone: "success",
        text: `Daily goal saved: ${updated.user.dailyGoal} ${updated.user.dailyGoal === 1 ? "session" : "sessions"} a day.`,
      });
    } catch (failure) {
      setStatus({ tone: "error", text: describeError(failure) });
    } finally {
      setPending(null);
    }
  }

  return (
    <section className="card" aria-labelledby="goal-title">
      <h2 id="goal-title">Daily goal</h2>
      <fieldset className="goal">
        <legend className="field__label">Sessions per day</legend>
        <div className="parse__options">
          {[1, 2, 3].map((goal) => (
            <label key={goal} className="pill">
              <input
                className="pill__input"
                type="radio"
                name="daily-goal"
                value={goal}
                checked={selected === goal}
                onChange={() => void choose(goal)}
                data-testid="daily-goal"
                data-goal={goal}
              />
              <span className="pill__text">{goal}</span>
            </label>
          ))}
        </div>
      </fieldset>
      <p className="muted">
        The goal is only a personal target shown on your Progress page. One session a day is enough to keep a streak,
        and nothing is locked if you miss one.
      </p>
      {status ? <InlineAlert tone={status.tone}>{status.text}</InlineAlert> : null}
    </section>
  );
}

function SignOutSection() {
  const { signOut } = useAuth();
  const navigate = useNavigate();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function leave() {
    setBusy(true);
    setError(null);
    try {
      await signOut();
      await navigate("/", { replace: true });
    } catch (failure) {
      setError(describeError(failure));
      setBusy(false);
    }
  }

  return (
    <section className="card" aria-labelledby="signout-title">
      <h2 id="signout-title">Sign out</h2>
      <p>Signing out ends your session on this device. Your progress stays saved.</p>
      {error ? <InlineAlert>{error}</InlineAlert> : null}
      <button type="button" className="btn btn--secondary" onClick={() => void leave()} disabled={busy} data-testid="logout">
        {busy ? "Signing out…" : "Sign out"}
      </button>
    </section>
  );
}

function DeleteAccountSection() {
  const client = useApiClient();
  const me = useMe();
  const { markDeleted, signOut } = useAuth();
  const navigate = useNavigate();
  const [confirmText, setConfirmText] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [needsFreshSignIn, setNeedsFreshSignIn] = useState(false);
  const blocked = !me.canDeleteNow || needsFreshSignIn;

  async function remove(event: FormEvent) {
    event.preventDefault();
    if (confirmText !== "DELETE" || busy || blocked) {
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await unwrapData(client.DELETE("/api/v1/me", { body: { confirm: "DELETE" } }));
      markDeleted();
      await navigate("/", { replace: true });
    } catch (failure) {
      if (errorStatus(failure) === 403) {
        setNeedsFreshSignIn(true);
      } else {
        setError(describeError(failure));
      }
      setBusy(false);
    }
  }

  async function signOutForFreshLink() {
    setBusy(true);
    try {
      await signOut();
      await navigate("/", { replace: true });
    } catch (failure) {
      setError(describeError(failure));
      setBusy(false);
    }
  }

  return (
    <section className="card card--danger" aria-labelledby="delete-title">
      <h2 id="delete-title">Delete account</h2>
      <p>
        This permanently deletes your account, your progress, your review schedule, XP, streak and achievements. It
        cannot be undone.
      </p>
      {blocked ? (
        <div className="notice notice--warn" role="note">
          <InfoIcon />
          <div>
            <p className="notice__title">A fresh sign-in is required first.</p>
            <p>
              To protect your account, deleting it is only possible shortly after signing in. Sign out, sign in again
              with a new email link, then come straight back to this page.
            </p>
            <button type="button" className="btn btn--secondary btn--small" onClick={() => void signOutForFreshLink()} disabled={busy}>
              Sign out to get a new link
            </button>
          </div>
        </div>
      ) : (
        <form onSubmit={(event) => void remove(event)}>
          <label className="field">
            <span className="field__label">Type DELETE to confirm</span>
            <input
              className="input"
              type="text"
              value={confirmText}
              onChange={(event) => setConfirmText(event.target.value)}
              autoComplete="off"
              autoCapitalize="characters"
              spellCheck={false}
              maxLength={6}
              data-testid="delete-confirm-input"
            />
          </label>
          {error ? <InlineAlert>{error}</InlineAlert> : null}
          <button type="submit" className="btn btn--danger" disabled={busy || confirmText !== "DELETE"} data-testid="delete-account">
            {busy ? "Deleting…" : "Delete my account"}
          </button>
        </form>
      )}
      {blocked && error ? <InlineAlert>{error}</InlineAlert> : null}
    </section>
  );
}

export function SettingsPage() {
  usePageTitle("Settings");
  const me = useMe();
  return (
    <div className="settings">
      <header className="page-head">
        <h1>Settings</h1>
        <p>
          Signed in as <strong className="break-anywhere">{me.user.email}</strong>
        </p>
      </header>
      <TimeZoneForm />
      <DailyGoalForm />
      <section className="card" aria-labelledby="about-title">
        <h2 id="about-title">About the content</h2>
        <p>Where the Greek text, the counts and the translations come from, and how they were prepared.</p>
        <p className="muted">Content version {me.contentVersion}</p>
        <Link className="btn btn--secondary" to="/sources">
          Sources, licences and methods
        </Link>
      </section>
      <SignOutSection />
      <DeleteAccountSection />
    </div>
  );
}
