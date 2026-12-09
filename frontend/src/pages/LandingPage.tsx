import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link, useLocation, useNavigate } from "react-router";

import { describeError, fieldMessages, unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import { useAuth, type SignedOutNotice } from "../auth/AuthContext";
import { Brick } from "../components/Brick";
import { Greek } from "../components/Greek";
import { ArrowRightIcon } from "../components/Icons";
import { InlineAlert, Loading } from "../components/States";
import { rememberPendingEmail } from "../lib/pendingEmail";
import { usePageTitle } from "../lib/usePageTitle";

const NOTICES: Record<SignedOutNotice, string> = {
  expired: "Your session has ended. Sign in again to pick up where you left off.",
  "signed-out": "You are signed out.",
  deleted: "Your account and all of its data have been deleted.",
};

/** The six sections of the course, in order, with their first verbs. */
const SECTIONS: { tense: string; teaches: string; verbs: string[] }[] = [
  { tense: "Present", teaches: "Stem, connecting vowel and personal ending.", verbs: ["πιστεύω", "λύω", "ἀκούω", "γράφω"] },
  { tense: "Imperfect", teaches: "The augment and the secondary endings.", verbs: ["ἔχω", "θέλω", "ποιέω", "ζητέω"] },
  { tense: "Future", teaches: "The σ marker, and verbs that change their stem.", verbs: ["λέγω", "ἔρχομαι", "γίνομαι", "λαμβάνω"] },
  { tense: "Aorist", teaches: "First and second aorists, and the passive in θη.", verbs: ["γινώσκω", "εὑρίσκω", "βάλλω", "ἐσθίω"] },
  { tense: "Perfect", teaches: "Reduplication and the κ marker.", verbs: ["οἶδα", "ἵστημι", "τίθημι", "πληρόω"] },
  { tense: "Pluperfect", teaches: "Augment and reduplication together: the rarest tense.", verbs: ["ἀναβαίνω", "καταβαίνω", "εἰσέρχομαι", "ἐξέρχομαι"] },
];

export function LandingPage() {
  usePageTitle("Learn Koine Greek verbs");
  const client = useApiClient();
  const navigate = useNavigate();
  const { state } = useAuth();
  const [email, setEmail] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const { hash } = useLocation();
  const emailRef = useRef<HTMLInputElement>(null);
  // The home page is for everyone: a visitor finds the sign-in form on it, a
  // signed-in learner the way back to their path.
  const signedIn = state.status === "authenticated";
  const ready = state.status === "anonymous" || signedIn;

  // "Start learning", "Sign in" and the section links are in-page anchors.
  // Arriving from another page, the section does not exist yet when the
  // browser looks for it, so bring it into view once it does.
  useEffect(() => {
    if (!ready || hash.length < 2) {
      return;
    }
    document.getElementById(hash.slice(1))?.scrollIntoView();
    if (hash === "#start") {
      emailRef.current?.focus({ preventScroll: true });
    }
  }, [hash, ready]);

  if (state.status === "loading") {
    return <Loading />;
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

      <section className="hero" aria-labelledby="hero-title">
        <div className="hero__copy">
          <p className="kicker">New Testament Greek</p>
          <h1 id="hero-title" className="hero__title">
            Learn to read New&nbsp;Testament Greek.
          </h1>
          <p className="hero__lead">Master Greek verbs, one piece at a time.</p>
          {signedIn ? (
            <Link className="btn btn--accent btn--hero" to="/learn" data-testid="hero-continue">
              Continue learning <ArrowRightIcon />
            </Link>
          ) : (
            <a className="btn btn--accent btn--hero" href="#start">
              Start learning <ArrowRightIcon />
            </a>
          )}
        </div>

        <figure className="anatomy">
          <figcaption className="kicker kicker--ink">The anatomy of a verb</figcaption>
          <p className="anatomy__word">
            <Greek>ἐπιστεύσαμεν</Greek>
          </p>
          <div
            className="anatomy__pieces"
            role="img"
            aria-label="epsilon, the augment; pisteu, the stem; sigma, the aorist marker; amen, the ending"
          >
            <Brick text="ἐ" label="Augment" kind="augment" />
            <Brick text="πιστευ" label="Stem" kind="stem" />
            <Brick text="σ" label="Aorist marker" kind="tense" />
            <Brick text="αμεν" label="Ending" kind="ending" />
          </div>
          <p className="anatomy__meaning">We believed.</p>
          <p className="anatomy__parse">First person plural</p>
        </figure>
      </section>

      <section className="promises" aria-label="What the course covers">
        <div className="promise">
          <h2 className="promise__title">60 essential verbs</h2>
          <p>A carefully chosen set of high-frequency verbs that open up the New Testament.</p>
        </div>
        <div className="promise">
          <h2 className="promise__title">Six indicative tenses</h2>
          <p>Learn the full indicative system in Koine Greek, with clear, visual morphology.</p>
        </div>
        <div className="promise">
          <h2 className="promise__title">Practice in Scripture</h2>
          <p>Reinforce your learning with guided practice using real New Testament passages.</p>
        </div>
      </section>

      <section className="glance" id="curriculum" aria-labelledby="curriculum-title">
        <header className="glance__head">
          <h2 id="curriculum-title" className="section-title">
            Curriculum at a Glance
          </h2>
          <p className="section-lead">A focused, step-by-step path through the Greek indicative: six tenses, ten new verbs in each.</p>
        </header>
        <ol className="glance__list">
          {SECTIONS.map((section, index) => (
            <li className="glance__item" key={section.tense}>
              <span className="glance__number" aria-hidden="true">
                {index + 1}
              </span>
              <div>
                <h3 className="glance__title">{section.tense} indicative</h3>
                <p className="glance__teaches">{section.teaches}</p>
                <p className="glance__verbs">
                  <Greek>{section.verbs.join(" · ")}</Greek>
                  <span aria-hidden="true">&nbsp;…</span>
                </p>
              </div>
            </li>
          ))}
        </ol>
      </section>

      <section className="how" id="how" aria-labelledby="how-title">
        <h2 id="how-title" className="section-title">
          How it works
        </h2>
        <ol className="how__list">
          <li className="how__item">
            <h3 className="how__title">Meet the verb in a real verse</h3>
            <p>
              Every verb is introduced with its meaning, how often it appears in the New Testament and the Septuagint,
              and an authentic verse in which you can see it at work.
            </p>
          </li>
          <li className="how__item">
            <h3 className="how__title">See how it is built</h3>
            <p>
              Each form is taken apart into its pieces — stem, markers, ending — and put back together, sound changes
              included, so you learn to recognise forms rather than memorise tables.
            </p>
          </li>
          <li className="how__item">
            <h3 className="how__title">Practise, then come back to it</h3>
            <p>
              Short practice with an explanation for every answer. What you have learned returns for review before it
              fades. No timers, no lives.
            </p>
          </li>
        </ol>
      </section>

      <section className="start" id="start" aria-labelledby="start-title">
        <div className="start__card">
          <h2 id="start-title" className="section-title">
            {signedIn ? "Welcome back" : "Start learning"}
          </h2>
          {signedIn ? (
            <>
              <p className="section-lead">You are signed in. Your path is where you left it.</p>
              <Link className="btn btn--accent btn--large" to="/learn">
                Continue learning <ArrowRightIcon />
              </Link>
            </>
          ) : (
            <>
          <p className="section-lead">
            No password needed. Enter your email address and we will send you a one-time sign-in link.
          </p>
          <form className="start__form" onSubmit={(event) => void submit(event)}>
            <label className="field start__field">
              <span className="field__label">Email address</span>
              <input
                ref={emailRef}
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
            <button type="submit" className="btn btn--accent btn--large" disabled={busy} data-testid="send-link">
              {busy ? "Sending…" : "Email me a sign-in link"}
            </button>
          </form>
          {error ? (
            <p className="inline-alert inline-alert--error" role="alert" id="signin-error">
              {error}
            </p>
          ) : null}
          <p className="start__fine">
            The same form signs you in and creates your account: an account is created the first time you confirm a
            link. Your email address is used only to sign you in and to keep your progress. See the{" "}
            <Link to="/privacy">privacy notice</Link> and the <Link to="/terms">terms</Link>.
          </p>
            </>
          )}
        </div>
      </section>
    </div>
  );
}
