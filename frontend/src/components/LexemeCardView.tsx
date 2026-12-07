import type { CountView, LexemeCard } from "../api/types";
import { Greek, RichText } from "./Greek";
import { InfoIcon } from "./Icons";
import { Passage, TeachingTranslation } from "./Passage";
import { WorkedExample } from "./WorkedExample";

function Count({ label, count, cardLemma }: { label: string; count: CountView; cardLemma: string }) {
  return (
    <div className="count">
      <dt className="count__label">{label}</dt>
      <dd className="count__value">
        <span className="count__number">{count.count.toLocaleString("en")}</span>
        <span className="count__unit"> occurrences, in all forms</span>
        <details className="count__source">
          <summary>Counted in</summary>
          <p>{count.source}</p>
          <p>
            <RichText text={count.edition} />
          </p>
          {count.lemma !== cardLemma ? (
            <p>
              Counted under the lemma <Greek>{count.lemma}</Greek>.
            </p>
          ) : null}
          {count.note ? (
            <p>
              <RichText text={count.note} />
            </p>
          ) : null}
        </details>
      </dd>
    </div>
  );
}

/** The lexical introduction card for one verb (TDD §3.4). */
export function LexemeCardView({ card, headingLevel = 2 }: { card: LexemeCard; headingLevel?: 1 | 2 | 3 }) {
  const Heading = (["h1", "h2", "h3"] as const)[headingLevel - 1];
  const Sub = (["h2", "h3", "h4"] as const)[headingLevel - 1];
  const glosses = card.glosses ?? [];
  const parts = card.principalParts ?? [];
  return (
    <article className="lexeme">
      <header className="lexeme__head">
        <Heading className="lexeme__lemma">
          <Greek>{card.lemma}</Greek>
        </Heading>
        <p className="lexeme__glosses">{glosses.join("; ")}</p>
        {card.firstPerson ? <p className="lexeme__first">As a form: “{card.firstPerson}”</p> : null}
        <p className="lexeme__class">
          <RichText text={card.morphClass} />
        </p>
        {card.headwordNote ? (
          <p className="lexeme__note">
            <RichText text={card.headwordNote} />
          </p>
        ) : null}
        {card.senseNote ? (
          <p className="lexeme__note">
            <RichText text={card.senseNote} />
          </p>
        ) : null}
      </header>

      <section className="lexeme__section">
        <Sub className="lexeme__subhead">How common is it?</Sub>
        <dl className="counts">
          <Count label="New Testament" count={card.nt} cardLemma={card.lemma} />
          <Count label="Septuagint (LXX)" count={card.lxx} cardLemma={card.lemma} />
        </dl>
        <p className="lexeme__count-note">
          Each number counts every occurrence of this verb in any form and mood, in that edition only.
        </p>
      </section>

      <section className="lexeme__section">
        <Sub className="lexeme__subhead">In the New Testament</Sub>
        {card.exception ? (
          <div className="notice notice--exception" role="note">
            <InfoIcon />
            <div>
              <p className="notice__title">
                The dictionary form does not occur in the New Testament. Shown instead:{" "}
                <Greek>{card.exception.shownForm}</Greek> ({card.exception.shownAnalysis})
              </p>
              <p>
                <RichText text={card.exception.difference} />
              </p>
              <p>
                <RichText text={card.exception.explanation} />
              </p>
            </div>
          </div>
        ) : null}
        <Passage
          reference={card.passage.reference}
          tokens={card.passage.tokens}
          isExcerpt={card.passage.isExcerpt}
          credits={card.passage.credits}
          targetLabel="this verb"
        >
          <TeachingTranslation text={card.passage.translation} note={card.passage.translationNote} />
        </Passage>
      </section>

      {card.worked ? (
        <section className="lexeme__section">
          <Sub className="lexeme__subhead">
            How <Greek>{card.worked.surface}</Greek> is built
          </Sub>
          <WorkedExample key={card.worked.formId} worked={card.worked} />
        </section>
      ) : null}

      {parts.length > 0 ? (
        <section className="lexeme__section">
          <Sub className="lexeme__subhead">Principal parts</Sub>
          <p className="lexeme__count-note">
            The key forms the other tenses are built on. You will meet them later; nothing here is tested yet.
          </p>
          <ul className="parts">
            {parts.map((part) => (
              <li key={part.kind} className="parts__item">
                <span className="parts__kind">{part.kind}</span>
                <Greek className="parts__surface">{part.surface}</Greek>
                {part.attested ? null : <span className="tag tag--regular">regular form, not in NT</span>}
              </li>
            ))}
          </ul>
        </section>
      ) : null}
    </article>
  );
}
