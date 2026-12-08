import type { CountView, LexemeCard } from "../api/types";
import { Greek, RichText } from "./Greek";
import { Passage, TeachingTranslation } from "./Passage";
import { WorkedExample } from "./WorkedExample";

/*
 * A verb's lexical card (TDD §3.4), in three parts that each teach one thing:
 * the word and how common it is, the word in a real verse, and how the form
 * in that verse is built. A lesson shows them as three successive screens;
 * the verb's reference page shows them one under the other.
 */

function Count({ label, count, cardLemma }: { label: string; count: CountView; cardLemma: string }) {
  return (
    <div className="count">
      <dt className="count__label">{label}</dt>
      <dd className="count__value">
        <span className="count__number">{count.count.toLocaleString("en")}</span>
        <span className="count__unit"> occurrences</span>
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

/** "to release, untie, loose": the "to" is said once. */
function glossLine(glosses: string[]): string {
  return glosses.map((gloss, index) => (index > 0 && gloss.startsWith("to ") ? gloss.slice(3) : gloss)).join(", ");
}

/** Part 1: the word, what it means, and how often it is met. */
export function LexemeMeet({ card, headingLevel = 3 }: { card: LexemeCard; headingLevel?: 1 | 2 | 3 }) {
  const Heading = (["h1", "h2", "h3"] as const)[headingLevel - 1];
  const glosses = card.glosses ?? [];
  return (
    <div className="lexeme">
      <header className="lexeme__head">
        <Heading className="lexeme__lemma">
          <Greek>{card.lemma}</Greek>
        </Heading>
        <p className="lexeme__glosses">{glossLine(glosses)}</p>
        {card.firstPerson ? <p className="lexeme__first">As it stands, the word says “{card.firstPerson}”.</p> : null}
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
      <dl className="counts">
        <Count label="New Testament" count={card.nt} cardLemma={card.lemma} />
        <Count label="Septuagint" count={card.lxx} cardLemma={card.lemma} />
      </dl>
      <p className="lexeme__count-note">Every occurrence of the verb, in any of its forms.</p>
    </div>
  );
}

/** Part 2: the verb in a New Testament verse. */
export function LexemeScripture({ card }: { card: LexemeCard }) {
  return (
    <div className="lexeme">
      <Passage
        reference={card.passage.reference}
        tokens={card.passage.tokens}
        isExcerpt={card.passage.isExcerpt}
        credits={card.passage.credits}
        targetLabel="this verb"
      >
        <TeachingTranslation text={card.passage.translation} note={card.passage.translationNote} />
      </Passage>
      {card.exception ? (
        <div className="lexeme__shown" role="note">
          <p>
            <RichText text={card.exception.difference} />
          </p>
          <details className="quiet-details">
            <summary>Why not the dictionary form?</summary>
            <p>
              The dictionary form <Greek>{card.lemma}</Greek> does not occur in the New Testament, so the verse shows{" "}
              <Greek>{card.exception.shownForm}</Greek> ({card.exception.shownAnalysis}).
            </p>
            <p>
              <RichText text={card.exception.explanation} />
            </p>
          </details>
        </div>
      ) : null}
    </div>
  );
}

/** Part 3: how the form in the verse is put together. */
export function LexemeConstruction({ card }: { card: LexemeCard }) {
  if (!card.worked) {
    return null;
  }
  return <WorkedExample key={card.worked.formId} worked={card.worked} />;
}

/**
 * Reference material a beginner does not need yet: the verb's type and its
 * principal parts. Closed in a lesson, open on the verb's own page.
 */
export function LexemeReference({ card, open = false }: { card: LexemeCard; open?: boolean }) {
  const parts = card.principalParts ?? [];
  if (parts.length === 0 && !card.morphClass) {
    return null;
  }
  return (
    <details className="quiet-details lexeme__reference" open={open}>
      <summary>Reference: verb type and principal parts</summary>
      {card.morphClass ? (
        <p>
          <RichText text={card.morphClass} />
        </p>
      ) : null}
      {parts.length > 0 ? (
        <>
          <p className="lexeme__count-note">
            The principal parts are the key forms the other tenses are built on. You will meet each one with its tense;
            nothing here is tested before then.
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
        </>
      ) : null}
    </details>
  );
}

/** The whole card on one page, for the verb's reference page. */
export function LexemeCardView({ card, headingLevel = 2 }: { card: LexemeCard; headingLevel?: 1 | 2 | 3 }) {
  const Sub = (["h2", "h3", "h4"] as const)[headingLevel - 1];
  return (
    <article className="lexeme-card">
      <LexemeMeet card={card} headingLevel={headingLevel} />
      <section className="lexeme__section">
        <Sub className="lexeme__subhead">In the New Testament</Sub>
        <LexemeScripture card={card} />
      </section>
      {card.worked ? (
        <section className="lexeme__section">
          <Sub className="lexeme__subhead">
            How <Greek>{card.worked.surface}</Greek> is built
          </Sub>
          <LexemeConstruction card={card} />
        </section>
      ) : null}
      <LexemeReference card={card} open />
    </article>
  );
}
