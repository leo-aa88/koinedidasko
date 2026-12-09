import { Link } from "react-router";

import { CONTACT_EMAIL, REPOSITORY_URL } from "../lib/links";
import { usePageTitle } from "../lib/usePageTitle";

/*
 * The privacy notice and the terms. Both describe what the application in
 * this repository actually does; when the code changes what is stored, sent
 * or kept, change the notice in the same pull request (docs/SECURITY.md has
 * the technical side).
 */

const UPDATED = "9 December 2026";

function Contact() {
  return <a href={`mailto:${CONTACT_EMAIL}`}>{CONTACT_EMAIL}</a>;
}

export function PrivacyPage() {
  usePageTitle("Privacy notice");
  return (
    <article className="legal">
      <header className="page-head">
        <h1>Privacy notice</h1>
        <p>What koinedidasko.com knows about you, why, and how to remove it. Last updated {UPDATED}.</p>
      </header>

      <section aria-labelledby="privacy-short">
        <h2 id="privacy-short">In short</h2>
        <ul>
          <li>The only personal detail we ask for is your email address, to sign you in and keep your progress.</li>
          <li>There are no advertisements, no analytics and no trackers, and nothing is sold or shared for marketing.</li>
          <li>
            You can delete your account, and everything stored with it, at any time under <strong>Settings</strong>.
          </li>
        </ul>
      </section>

      <section aria-labelledby="privacy-who">
        <h2 id="privacy-who">Who is responsible</h2>
        <p>
          koinedidasko.com is run by the Koine Didasko project, a free and open-source project. For anything about your
          data, write to <Contact />.
        </p>
      </section>

      <section aria-labelledby="privacy-what">
        <h2 id="privacy-what">What is stored</h2>
        <ul>
          <li>
            <strong>Your email address.</strong> It identifies your account and receives your sign-in links. No password
            is ever created.
          </li>
          <li>
            <strong>Your settings.</strong> Your time zone (to show dates and count streak days correctly) and your daily
            goal.
          </li>
          <li>
            <strong>Your learning history.</strong> The lessons you have read and passed, the questions you were asked,
            your answers and whether you used a hint, your review schedule, experience points, streak days and
            achievements. This is what lets the course adapt its review to you.
          </li>
          <li>
            <strong>Sign-in records.</strong> For each sign-in link and each signed-in session, a one-way fingerprint of
            its secret (never the secret itself) and the times it was created, used and expires.
          </li>
          <li>
            <strong>Abuse counters.</strong> To limit how many sign-in links can be requested, the service counts
            requests per email address and per network address. The counters are stored under scrambled keys that do not
            contain the address, and are removed when their time window ends.
          </li>
        </ul>
        <p>
          The application's own logs carry a request number and what happened, and never an email address, a sign-in
          link or an answer.
        </p>
      </section>

      <section aria-labelledby="privacy-browser">
        <h2 id="privacy-browser">Cookies and your browser</h2>
        <ul>
          <li>
            <strong>A session cookie</strong> keeps you signed in. Scripts cannot read it. It lasts at most 30 days and
            ends after 7 days without a visit, or when you sign out.
          </li>
          <li>
            <strong>A security cookie</strong> protects forms and buttons against requests forged by other websites.
          </li>
          <li>
            While you wait for a sign-in link, the page remembers the address you typed until you close the tab, so that
            it can show it back to you.
          </li>
        </ul>
        <p>
          Both cookies are needed for the site to work and nothing else is stored. There are no third-party cookies; the
          fonts and scripts are served by the site itself.
        </p>
      </section>

      <section aria-labelledby="privacy-why">
        <h2 id="privacy-why">Why, and on what basis</h2>
        <p>
          Your email address, settings and learning history are used to provide the course you signed up for. The
          sign-in records and abuse counters are used to keep accounts and the service secure. Nothing is used for
          advertising or profiling, and no decision about you is made automatically beyond choosing which questions to
          review next.
        </p>
      </section>

      <section aria-labelledby="privacy-others">
        <h2 id="privacy-others">Who else handles it</h2>
        <ul>
          <li>
            <strong>Fly.io</strong> hosts the application and its database, in São Paulo, Brazil. Like any host, it
            processes the network address of each request in order to deliver it.
          </li>
          <li>
            <strong>Resend</strong> delivers the sign-in emails. It receives your email address and the message
            containing your link, and is based in the United States.
          </li>
          <li>
            <strong>Cloudflare</strong> provides the domain's name service only; visits do not pass through it.
          </li>
        </ul>
        <p>These companies act on the project's instructions. Your data is not given to anyone else.</p>
      </section>

      <section aria-labelledby="privacy-long">
        <h2 id="privacy-long">How long it is kept</h2>
        <ul>
          <li>Your account and learning history: until you delete your account.</li>
          <li>A sign-in link: it works once, for 15 minutes; its record is removed within about a day.</li>
          <li>A session: removed after it expires or within about a day of signing out.</li>
          <li>Database backups: a deleted account can remain in a backup for up to a day before the backup expires.</li>
        </ul>
      </section>

      <section aria-labelledby="privacy-rights">
        <h2 id="privacy-rights">Your choices and rights</h2>
        <ul>
          <li>
            <strong>Delete everything:</strong> Settings → Delete account removes your account, progress, review
            schedule, points, streak and achievements at once.
          </li>
          <li>
            <strong>See, correct or receive a copy of your data,</strong> or ask anything else: write to <Contact />{" "}
            from the address of your account.
          </li>
          <li>
            Depending on where you live (for example under Brazil's LGPD or the European GDPR) you also have the right to
            object, to restrict processing and to complain to your data-protection authority.
          </li>
        </ul>
      </section>

      <section aria-labelledby="privacy-children">
        <h2 id="privacy-children">Children</h2>
        <p>
          The course is written for adult and older teenage learners. If you are under the age at which you can consent
          to online services in your country, please use it only with a parent's or guardian's agreement.
        </p>
      </section>

      <section aria-labelledby="privacy-changes">
        <h2 id="privacy-changes">Changes</h2>
        <p>
          If what is stored or who handles it changes, this page changes with it and the date above is updated. Because
          the project is open source, every version of this notice is in its{" "}
          <a href={REPOSITORY_URL} rel="noopener noreferrer">
            public history
          </a>
          . See also the <Link to="/terms">terms</Link>.
        </p>
      </section>
    </article>
  );
}

export function TermsPage() {
  usePageTitle("Terms of use");
  return (
    <article className="legal">
      <header className="page-head">
        <h1>Terms of use</h1>
        <p>The few rules for using koinedidasko.com. Last updated {UPDATED}.</p>
      </header>

      <section aria-labelledby="terms-what">
        <h2 id="terms-what">What this is</h2>
        <p>
          Koine Didasko is a free course on the indicative verbs of New Testament Greek, run by the Koine Didasko
          project. Using the site means you accept these terms and the <Link to="/privacy">privacy notice</Link>.
        </p>
      </section>

      <section aria-labelledby="terms-preview">
        <h2 id="terms-preview">A preview, not yet reviewed</h2>
        <p>
          The Greek forms and verses are checked by program against the SBL Greek New Testament, but the explanations,
          English glosses and translations have <strong>not yet been reviewed by a Koine Greek specialist</strong> and
          may contain mistakes. Please do not rely on the course as an authority for study, teaching or translation.
          The <Link to="/sources">Sources</Link> page shows the review status, and corrections are welcome.
        </p>
      </section>

      <section aria-labelledby="terms-account">
        <h2 id="terms-account">Your account</h2>
        <ul>
          <li>You sign in with a link sent to your email address. Whoever controls that mailbox controls the account.</li>
          <li>One account is for one person. You may delete it at any time under Settings.</li>
          <li>
            An account that is used to abuse the service or other people may be suspended or removed, where possible
            after a warning.
          </li>
        </ul>
      </section>

      <section aria-labelledby="terms-use">
        <h2 id="terms-use">Fair use</h2>
        <ul>
          <li>Do not try to break into the service, disrupt it, or reach other people's accounts or data.</li>
          <li>Do not load it with automated requests. The course material is available in the source repository.</li>
          <li>
            If you find a security problem, please report it privately as the project's{" "}
            <a href={`${REPOSITORY_URL}/security/policy`} rel="noopener noreferrer">
              security policy
            </a>{" "}
            describes.
          </li>
        </ul>
      </section>

      <section aria-labelledby="terms-licence">
        <h2 id="terms-licence">Licences</h2>
        <ul>
          <li>
            The software and the course material written for it are free software under the GNU Affero General Public
            License, version 3. The{" "}
            <a href={REPOSITORY_URL} rel="noopener noreferrer">
              source code
            </a>{" "}
            is public.
          </li>
          <li>
            The Greek text and its word-by-word analysis come from openly licensed sources (CC BY 4.0), credited on the{" "}
            <Link to="/sources">Sources</Link> page.
          </li>
        </ul>
      </section>

      <section aria-labelledby="terms-warranty">
        <h2 id="terms-warranty">No guarantee</h2>
        <p>
          The service is free and provided as it is, without any guarantee that it is correct, available or suited to a
          particular purpose. It may change, be interrupted or end, and although care is taken, your progress could be
          lost. As far as the law allows, the project is not liable for loss or damage arising from the use of the
          site. Nothing here limits rights the law gives you that cannot be waived.
        </p>
      </section>

      <section aria-labelledby="terms-changes">
        <h2 id="terms-changes">Changes and contact</h2>
        <p>
          These terms may change as the project does; the date above shows the latest version. Questions: <Contact />.
        </p>
      </section>
    </article>
  );
}
