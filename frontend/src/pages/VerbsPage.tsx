import { useEffect, useState } from "react";
import { Link } from "react-router";

import { unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import { useLoad } from "../api/useLoad";
import { Greek } from "../components/Greek";
import { EmptyState, ErrorState, Loading } from "../components/States";
import { usePageTitle } from "../lib/usePageTitle";

export function VerbsPage() {
  usePageTitle("Verbs");
  const client = useApiClient();
  const [text, setText] = useState("");
  const [query, setQuery] = useState("");

  // Search as the learner types, but not on every keystroke.
  useEffect(() => {
    const next = text.normalize("NFC").trim();
    const timer = window.setTimeout(() => setQuery(next), 250);
    return () => window.clearTimeout(timer);
  }, [text]);

  const verbs = useLoad(
    `verbs:${query}`,
    () => unwrapData(client.GET("/api/v1/verbs", { params: { query: query ? { q: query } : {} } })),
    { keepPrevious: true },
  );

  const list = verbs.status === "ready" ? (verbs.data.verbs ?? []) : [];
  return (
    <div className="verbs">
      <header className="page-head">
        <h1>Verbs</h1>
        <p>The verbs you have met so far, with the forms you have learned.</p>
      </header>
      <form className="search" role="search" onSubmit={(event) => event.preventDefault()}>
        <label className="field">
          <span className="field__label">Search in Greek or English</span>
          <input
            className="input"
            type="search"
            value={text}
            onChange={(event) => setText(event.target.value)}
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            maxLength={60}
            data-testid="verb-search"
          />
        </label>
      </form>

      {verbs.status === "loading" ? <Loading label="Loading your verbs" /> : null}
      {verbs.status === "error" ? <ErrorState error={verbs.error} onRetry={verbs.reload} /> : null}
      {verbs.status === "ready" ? (
        <div aria-busy={verbs.refreshing}>
          <p className="muted" role="status">
            {query
              ? `${verbs.data.total} ${verbs.data.total === 1 ? "verb matches" : "verbs match"} “${query}”.`
              : `${verbs.data.total} ${verbs.data.total === 1 ? "verb" : "verbs"} unlocked.`}
            {verbs.data.total > list.length ? ` Showing the first ${list.length}.` : ""}
          </p>
          {list.length === 0 ? (
            query ? (
              <EmptyState title="No match">
                <p>None of your unlocked verbs matches that search. Verbs from later lessons appear once you meet them.</p>
              </EmptyState>
            ) : (
              <EmptyState title="No verbs yet">
                <p>Verbs appear here as your lessons introduce them.</p>
                <Link className="btn btn--primary" to="/learn">
                  Go to your path
                </Link>
              </EmptyState>
            )
          ) : (
            <ul className="verb-list">
              {list.map((verb) => (
                <li key={verb.id}>
                  <Link className="verb-card" to={`/verbs/${verb.id}`} data-testid="verb-link" data-verb-id={verb.id}>
                    <Greek className="verb-card__lemma">{verb.lemma}</Greek>
                    <span className="verb-card__gloss">{verb.gloss}</span>
                    <span className="verb-card__meta">
                      Section {verb.section} · {verb.nt.toLocaleString("en")}× in the NT
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </div>
      ) : null}
    </div>
  );
}
