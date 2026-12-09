import { Fragment, useState } from "react";
import { Link, useParams } from "react-router";

import { describeError, errorStatus, unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import type { FormRow, ParadigmView, WorkedView } from "../api/types";
import { useLoad } from "../api/useLoad";
import { Greek, RichText } from "../components/Greek";
import { ArrowLeftIcon, CrossIcon } from "../components/Icons";
import { LexemeCardView } from "../components/LexemeCardView";
import { ErrorState, InlineAlert, Loading } from "../components/States";
import { WorkedExample } from "../components/WorkedExample";
import { usePageTitle } from "../lib/usePageTitle";

type Breakdown =
  | { formId: string; status: "loading" }
  | { formId: string; status: "error"; message: string }
  | { formId: string; status: "ready"; worked: WorkedView };

function Paradigm({ paradigm }: { paradigm: ParadigmView }) {
  const client = useApiClient();
  const forms = paradigm.forms ?? [];
  const [breakdown, setBreakdown] = useState<Breakdown | null>(null);

  async function open(form: FormRow) {
    if (breakdown?.formId === form.formId) {
      setBreakdown(null);
      return;
    }
    setBreakdown({ formId: form.formId, status: "loading" });
    try {
      const worked = await unwrapData(client.GET("/api/v1/forms/{id}", { params: { path: { id: form.formId } } }));
      setBreakdown((current) => (current?.formId === form.formId ? { formId: form.formId, status: "ready", worked } : current));
    } catch (failure) {
      setBreakdown((current) =>
        current?.formId === form.formId ? { formId: form.formId, status: "error", message: describeError(failure) } : current,
      );
    }
  }

  const panelId = `breakdown-${paradigm.key}`;
  return (
    <section className="paradigm">
      <div className="table-scroll" tabIndex={0} role="group" aria-label={`${paradigm.title} forms (scrolls sideways on small screens)`}>
        <table className="paradigm__table">
          <caption>{paradigm.title}</caption>
          <thead>
            <tr>
              <th scope="col">Person</th>
              <th scope="col">Pronoun</th>
              <th scope="col">Greek</th>
              <th scope="col">English</th>
              <th scope="col">In the NT?</th>
            </tr>
          </thead>
          <tbody>
            {forms.map((form) => (
              <tr key={form.formId}>
                <th scope="row">{form.person}</th>
                <td className="paradigm__pronoun">
                  {(form.pronouns ?? []).map((pronoun, index) => (
                    <Fragment key={pronoun.form}>
                      {index > 0 ? <span aria-hidden="true"> / </span> : null}
                      <Greek>{pronoun.form}</Greek>
                      {pronoun.attested ? null : (
                        <>
                          <sup aria-hidden="true">*</sup>
                          <span className="sr-only"> (regular form, not in the New Testament)</span>
                        </>
                      )}
                    </Fragment>
                  ))}
                </td>
                <td>
                  <button
                    type="button"
                    className="form-btn"
                    aria-expanded={breakdown?.formId === form.formId}
                    aria-controls={panelId}
                    onClick={() => void open(form)}
                    data-testid="form-breakdown"
                    data-form-id={form.formId}
                  >
                    <Greek>{form.surface}</Greek>
                    <span className="sr-only"> — show how it is built</span>
                  </button>
                  {form.voiceNote ? <span className="tag tag--plain paradigm__voice">{form.voiceNote}</span> : null}
                </td>
                <td>{form.english}</td>
                <td>
                  {form.attested ? (
                    "yes"
                  ) : (
                    <>
                      no<span className="sr-only"> (a regular form of the pattern)</span>
                    </>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {paradigm.note ? (
        <p className="paradigm__note">
          <RichText text={paradigm.note} />
        </p>
      ) : null}
      <div id={panelId} aria-live="polite">
        {breakdown ? (
          <div className="breakdown">
            <div className="breakdown__head">
              <h3 className="breakdown__title">How this form is built</h3>
              <button type="button" className="icon-btn" aria-label="Close the breakdown" onClick={() => setBreakdown(null)}>
                <CrossIcon size={18} />
              </button>
            </div>
            {breakdown.status === "loading" ? <Loading label="Loading the breakdown" /> : null}
            {breakdown.status === "error" ? <InlineAlert>{breakdown.message}</InlineAlert> : null}
            {breakdown.status === "ready" ? (
              <WorkedExample key={breakdown.formId} worked={breakdown.worked} reveal="all" />
            ) : null}
          </div>
        ) : null}
      </div>
    </section>
  );
}

function VerbDetail({ verbId }: { verbId: string }) {
  const client = useApiClient();
  const verb = useLoad(`verb:${verbId}`, () =>
    unwrapData(client.GET("/api/v1/verbs/{id}", { params: { path: { id: verbId } } })),
  );
  usePageTitle(verb.status === "ready" ? verb.data.card.lemma : "Verb");

  const back = (
    <p className="eyebrow">
      <Link to="/verbs">
        <ArrowLeftIcon size={14} /> All verbs
      </Link>
    </p>
  );

  if (verb.status === "loading") {
    return (
      <>
        {back}
        <h1>Verb</h1>
        <Loading label="Loading the verb" />
      </>
    );
  }
  if (verb.status === "error") {
    const status = errorStatus(verb.error);
    if (status === 403 || status === 404) {
      return (
        <div className="narrow">
          {back}
          <h1>{status === 403 ? "Not unlocked yet" : "Verb not found"}</h1>
          <p>
            <RichText text={describeError(verb.error)} />
          </p>
          <Link className="btn btn--primary" to="/verbs">
            Back to your verbs
          </Link>
        </div>
      );
    }
    return (
      <>
        {back}
        <h1>Verb</h1>
        <ErrorState error={verb.error} onRetry={verb.reload} />
      </>
    );
  }

  const { card, hidden } = verb.data;
  const paradigms = verb.data.paradigms ?? [];
  // Pronouns shown here that the New Testament never has as a subject.
  const unattested = [
    ...new Set(
      paradigms.flatMap((paradigm) =>
        (paradigm.forms ?? []).flatMap((form) => (form.pronouns ?? []).filter((p) => !p.attested).map((p) => p.form)),
      ),
    ),
  ];
  return (
    <div className="verb-detail">
      {back}
      <LexemeCardView card={card} headingLevel={1} />

      <section aria-labelledby="forms-title">
        <h2 id="forms-title">Forms you have learned</h2>
        {paradigms.length === 0 ? (
          <p className="muted">No forms of this verb have been taught yet. They appear here as lessons introduce them.</p>
        ) : (
          <>
            <p className="muted">Choose a Greek form to see how it is built.</p>
            {paradigms.map((paradigm) => (
              <Paradigm key={paradigm.key} paradigm={paradigm} />
            ))}
            <p className="muted paradigm__pronoun-note" data-testid="pronoun-note">
              The pronouns are the subject (nominative) forms. Greek usually leaves them out, because the verb’s ending
              already says who; they are added for emphasis or contrast.
              {unattested.length > 0 ? (
                <>
                  {" "}
                  <span aria-hidden="true">* </span>
                  {unattested.map((form, index) => (
                    <Fragment key={form}>
                      {index > 0 ? ", " : null}
                      <Greek>{form}</Greek>
                    </Fragment>
                  ))}{" "}
                  {unattested.length === 1 ? "is a regular form that does" : "are regular forms that do"} not occur as a
                  subject in the New Testament.
                </>
              ) : null}
            </p>
          </>
        )}
        {hidden > 0 ? (
          <p className="callout">
            {hidden} more {hidden === 1 ? "paradigm unlocks" : "paradigms unlock"} later, as you reach the lessons that
            teach {hidden === 1 ? "it" : "them"}.
          </p>
        ) : null}
      </section>
    </div>
  );
}

export function VerbDetailPage() {
  const { id = "" } = useParams();
  return <VerbDetail key={id} verbId={id} />;
}
