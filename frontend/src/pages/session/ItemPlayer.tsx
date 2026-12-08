import { useEffect, useRef, useState, type FormEvent } from "react";

import { describeError, errorStatus, unwrapData } from "../../api/call";
import { useApiClient } from "../../api/client";
import type { ItemView, SessionView } from "../../api/types";
import { RichText } from "../../components/Greek";
import { ArrowRightIcon, LightbulbIcon, RepeatIcon } from "../../components/Icons";
import { Passage } from "../../components/Passage";
import { InlineAlert } from "../../components/States";
import { newIdempotencyKey } from "../../lib/format";
import { initialDraft, inputModeOf, responseOf, type Draft } from "./draft";
import { FeedbackPanel } from "./FeedbackPanel";
import { AssembleInput, ChoiceInput, DecomposeBlocks, ParseInput, PromptGreek, TypedInput } from "./inputs";

/** The short name of each kind of question; the instruction follows it. */
const KIND_TITLE: Record<string, string> = {
  lexical_choice: "Choose the meaning",
  greek_to_english: "Translate the form",
  english_to_greek: "Find the Greek",
  assemble: "Build the verb",
  decompose: "Name the piece",
  stem_choice: "Choose the stem",
  ending_choice: "Choose the ending",
  grammar_choice: "Choose the right form",
  transform: "Change the form",
  conjugate: "Write the form",
  parse: "Parse the verb",
  nt_parse: "Parse it in Scripture",
};

const INCOMPLETE: Record<string, string> = {
  choice: "Choose an answer first.",
  parse: "Choose one option in every group first.",
  assemble: "Place at least one piece first.",
  typed: "Type your answer first.",
};

/**
 * One question: prompt, answer control, hint, submit; then the feedback and
 * Continue. Mounted with key={item.id}, so its state belongs to one item.
 */
export function ItemPlayer({
  sessionId,
  item,
  focusOnMount,
  onSession,
  onConflict,
}: {
  sessionId: string;
  item: ItemView;
  /** Move focus to the question when it appears (not on the first page load). */
  focusOnMount: boolean;
  onSession: (session: SessionView) => void;
  /** 409: another tab or device moved the session on. */
  onConflict: () => void;
}) {
  const client = useApiClient();
  const prompt = item.prompt;
  const mode = inputModeOf(prompt);
  const feedback = item.feedback;
  const [draft, setDraft] = useState<Draft>(() => initialDraft(prompt));
  const [busy, setBusy] = useState<"answer" | "hint" | "continue" | null>(null);
  const [error, setError] = useState<string | null>(null);
  // One idempotency key for this item's answer, reused on every retry.
  const idempotencyKey = useRef<string | null>(null);
  const headingRef = useRef<HTMLHeadingElement>(null);
  const feedbackRef = useRef<HTMLElement>(null);
  const answeredHere = useRef(false);

  useEffect(() => {
    if (focusOnMount) {
      headingRef.current?.focus({ preventScroll: true });
      window.scrollTo(0, 0);
    }
  }, [focusOnMount]);

  const hasFeedback = feedback !== undefined;
  useEffect(() => {
    if (hasFeedback && answeredHere.current) {
      feedbackRef.current?.focus({ preventScroll: true });
      feedbackRef.current?.scrollIntoView({ block: "nearest" });
    }
  }, [hasFeedback]);

  const path = { id: sessionId, itemId: item.id };

  async function run(kind: "answer" | "hint" | "continue", call: () => Promise<SessionView>) {
    if (busy) {
      return;
    }
    setBusy(kind);
    setError(null);
    try {
      const session = await call();
      if (kind === "answer") {
        answeredHere.current = true;
      }
      onSession(session);
    } catch (failure) {
      if (errorStatus(failure) === 409) {
        onConflict();
      } else {
        setError(describeError(failure));
      }
    } finally {
      setBusy(null);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (feedback) {
      return;
    }
    const response = responseOf(prompt, draft);
    if (response === null) {
      setError(INCOMPLETE[mode] ?? "Answer the question first.");
      return;
    }
    idempotencyKey.current ??= newIdempotencyKey();
    const key = idempotencyKey.current;
    void run("answer", () =>
      unwrapData(
        client.POST("/api/v1/sessions/{id}/items/{itemId}/answer", {
          params: { path },
          body: { idempotencyKey: key, response },
        }),
      ),
    );
  }

  function revealHint() {
    void run("hint", () =>
      unwrapData(client.POST("/api/v1/sessions/{id}/items/{itemId}/hint", { params: { path } })),
    );
  }

  function proceed() {
    void run("continue", () =>
      unwrapData(client.POST("/api/v1/sessions/{id}/items/{itemId}/continue", { params: { path } })),
    );
  }

  const locked = hasFeedback || busy !== null;
  const edit = (patch: Partial<Draft>) => {
    setError(null);
    setDraft((current) => ({ ...current, ...patch }));
  };

  return (
    <section className="question" aria-labelledby="question-title">
      {item.remedial ? (
        <p className="tag tag--retry">
          <RepeatIcon size={16} /> A second look at something you missed. It earns no XP.
        </p>
      ) : null}
      <h2 id="question-title" className="question__title" tabIndex={-1} ref={headingRef}>
        {prompt.passage && prompt.kind !== "nt_parse" ? "Read it in Scripture" : (KIND_TITLE[prompt.kind] ?? "Practice")}
      </h2>
      <p className="question__instruction">
        <RichText text={prompt.instruction} />
      </p>

      {prompt.passage ? (
        <Passage
          reference={prompt.passage.reference}
          tokens={prompt.passage.tokens}
          isExcerpt={prompt.passage.isExcerpt}
          credits={prompt.passage.credits}
          targetLabel={prompt.kind === "nt_parse" ? "word to parse" : "the verb in question"}
        />
      ) : null}
      {prompt.greek ? <PromptGreek text={prompt.greek} /> : null}
      {prompt.english ? <p className="question__english">“{prompt.english}”</p> : null}
      {prompt.cue ? (
        <p className="question__cue">
          <RichText text={prompt.cue} />
        </p>
      ) : null}
      {prompt.blocks && prompt.blocks.length > 0 ? <DecomposeBlocks blocks={prompt.blocks} /> : null}

      <form className="question__form" onSubmit={submit} noValidate>
        {mode === "choice" ? (
          <ChoiceInput
            name={`q-${item.id}`}
            options={prompt.options ?? []}
            value={draft.optionId}
            disabled={locked}
            onChange={(optionId) => edit({ optionId })}
          />
        ) : null}
        {mode === "assemble" ? (
          <AssembleInput
            pieces={prompt.pieces ?? []}
            value={draft.pieceIds}
            disabled={locked}
            result={feedback ? (feedback.correct ? "right" : "wrong") : undefined}
            onChange={(pieceIds) => edit({ pieceIds })}
          />
        ) : null}
        {mode === "typed" ? (
          <TypedInput
            value={draft.text}
            maxLength={prompt.maxLength}
            disabled={locked}
            onChange={(text) => edit({ text })}
          />
        ) : null}
        {mode === "parse" ? (
          <ParseInput
            name={`q-${item.id}`}
            prompt={prompt}
            value={draft.fields}
            disabled={locked}
            onChange={(fields) => edit({ fields })}
          />
        ) : null}
        {mode === "unsupported" ? (
          <InlineAlert>
            This kind of question cannot be shown by this version of the app. Reload the page, or end the session.
          </InlineAlert>
        ) : null}

        {item.hint ? (
          <div className="hint" role="status">
            <LightbulbIcon />
            <div>
              <p>
                <strong>Hint:</strong> <RichText text={item.hint} />
              </p>
              {hasFeedback ? null : (
                <p className="hint__note">With a hint, this answer will not count as an independent success.</p>
              )}
            </div>
          </div>
        ) : null}

        {error ? <InlineAlert>{error}</InlineAlert> : null}

        {hasFeedback ? null : (
          <>
            <div className="action-bar">
              <button
                type="submit"
                className="btn btn--accent btn--large"
                disabled={busy !== null || mode === "unsupported"}
                data-testid="submit"
              >
                {busy === "answer" ? "Checking…" : "Check answer"} <ArrowRightIcon />
              </button>
              <button
                type="button"
                className="link-btn"
                onClick={revealHint}
                disabled={busy !== null || Boolean(item.hint)}
                aria-describedby={item.hint ? undefined : "hint-note"}
                data-testid="hint"
              >
                {busy === "hint" ? "Finding a hint…" : item.hint ? "Hint shown" : "Need a hint?"}
              </button>
            </div>
            {item.hint ? null : (
              <p className="question__hint-note" id="hint-note">
                A hint is always available, but a hinted answer does not count as an independent success.
              </p>
            )}
          </>
        )}
      </form>

      {feedback ? (
        <>
          <FeedbackPanel item={item} feedback={feedback} panelRef={feedbackRef} />
          <div className="action-bar">
            <button
              type="button"
              className="btn btn--accent btn--large"
              onClick={proceed}
              disabled={busy !== null}
              data-testid="continue"
            >
              {busy === "continue" ? "Loading…" : "Continue"} <ArrowRightIcon />
            </button>
          </div>
        </>
      ) : null}
    </section>
  );
}
