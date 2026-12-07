import { unwrapData } from "../api/call";
import { useApiClient } from "../api/client";
import type { SourcesView, SourceView } from "../api/types";
import { useLoad } from "../api/useLoad";
import { RichText } from "../components/Greek";
import { ErrorState, Loading } from "../components/States";
import { usePageTitle } from "../lib/usePageTitle";

function ExternalLink({ href, children }: { href: string; children?: string }) {
  // Only real web links become anchors; anything else is shown as text.
  if (!/^https?:\/\//.test(href)) {
    return <span className="break-anywhere">{children ?? href}</span>;
  }
  return (
    <a className="break-anywhere" href={href} rel="noopener noreferrer">
      {children ?? href}
    </a>
  );
}

function Source({ source }: { source: SourceView }) {
  return (
    <li className="card source">
      <h3 className="source__name">{source.name}</h3>
      <dl className="source__facts">
        <div>
          <dt>Edition</dt>
          <dd>
            <RichText text={source.edition} />
          </dd>
        </div>
        <div>
          <dt>Repository</dt>
          <dd>
            <ExternalLink href={source.repository} />
          </dd>
        </div>
        <div>
          <dt>Pinned revision</dt>
          <dd>
            <code className="break-anywhere">{source.revision}</code>
          </dd>
        </div>
        <div>
          <dt>Licence</dt>
          <dd>
            {source.license} (<ExternalLink href={source.licenseUrl}>licence text</ExternalLink>)
          </dd>
        </div>
        <div>
          <dt>Attribution</dt>
          <dd className="break-anywhere">
            <RichText text={source.attribution} />
          </dd>
        </div>
        <div>
          <dt>What is included</dt>
          <dd>
            <RichText text={source.inclusionPolicy} />
          </dd>
        </div>
        <div>
          <dt>Modifications</dt>
          <dd>
            <RichText text={source.modifications} />
          </dd>
        </div>
      </dl>
    </li>
  );
}

function SourcesBody({ data }: { data: SourcesView }) {
  const sources = data.sources ?? [];
  const methods = data.methods ?? [];
  const conventions = data.conventions ?? [];
  const reviewed = data.reviewTotal - data.reviewPending;
  return (
    <>
      <section className="card" aria-labelledby="review-status-title">
        <h2 id="review-status-title">Review status</h2>
        {data.releaseStatus === "released" ? (
          <p>This content has been reviewed and released.</p>
        ) : (
          <p>
            <strong>Preview content.</strong> It has not yet been reviewed by a Koine Greek specialist and may contain
            mistakes. Release status: <strong>{data.releaseStatus}</strong>.
          </p>
        )}
        <p>
          {reviewed} of {data.reviewTotal} content items have been reviewed; {data.reviewPending} are still awaiting
          review.
        </p>
        <progress className="bar" value={reviewed} max={Math.max(data.reviewTotal, 1)} aria-label="Content items reviewed" />
        <dl className="source__facts">
          <div>
            <dt>Content version</dt>
            <dd>{data.contentVersion}</dd>
          </div>
          <div>
            <dt>Content hash</dt>
            <dd>
              <code className="break-anywhere">{data.hash}</code>
            </dd>
          </div>
        </dl>
      </section>

      <section aria-labelledby="corpora-title">
        <h2 id="corpora-title">Texts and data</h2>
        {sources.length === 0 ? (
          <p className="muted">No sources are listed for this content version.</p>
        ) : (
          <ul className="source-list">
            {sources.map((source) => (
              <Source key={source.id} source={source} />
            ))}
          </ul>
        )}
      </section>

      {methods.length > 0 ? (
        <section aria-labelledby="methods-title">
          <h2 id="methods-title">Methods</h2>
          <ul className="prose-list">
            {methods.map((method, index) => (
              <li key={index}>
                <RichText text={method} />
              </li>
            ))}
          </ul>
        </section>
      ) : null}

      {conventions.length > 0 ? (
        <section aria-labelledby="conventions-title">
          <h2 id="conventions-title">Editorial conventions</h2>
          <ul className="prose-list">
            {conventions.map((convention, index) => (
              <li key={index}>
                <RichText text={convention} />
              </li>
            ))}
          </ul>
        </section>
      ) : null}
    </>
  );
}

export function SourcesPage() {
  usePageTitle("Sources");
  const client = useApiClient();
  const sources = useLoad("sources", () => unwrapData(client.GET("/api/v1/sources")));
  return (
    <div className="sources">
      <header className="page-head">
        <h1>Sources, licences and methods</h1>
        <p>Where the Greek text, the word counts and the translations in this course come from.</p>
      </header>
      {sources.status === "loading" ? <Loading label="Loading the sources" /> : null}
      {sources.status === "error" ? <ErrorState error={sources.error} onRetry={sources.reload} /> : null}
      {sources.status === "ready" ? <SourcesBody data={sources.data} /> : null}
    </div>
  );
}
