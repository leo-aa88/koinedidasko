import { useEffect, useLayoutEffect, useRef } from "react";

import type { Prompt, PromptOption } from "../../api/types";
import { Brick } from "../../components/Brick";
import { Greek, OptionText } from "../../components/Greek";
import { GreekKeyboard } from "../../components/GreekKeyboard";
import { ArrowLeftIcon, ArrowRightIcon, CrossIcon } from "../../components/Icons";
import type { Edit } from "../../lib/greekInput";
import { settleParse, voiceOptionIds } from "./draft";

/**
 * The colour of a piece from the name printed under it. The name is already
 * on the tile, so the colour tells the learner nothing new.
 */
function kindOfLabel(label: string | undefined): string | undefined {
  const name = (label ?? "").toLowerCase();
  if (name.includes("participle")) return "participle";
  if (name.includes("case")) return "case";
  if (name.includes("stem")) return "stem";
  if (name.includes("ending")) return "ending";
  if (name.includes("vowel")) return "vowel";
  if (name.includes("augment")) return "augment";
  if (name.includes("reduplication")) return "reduplication";
  if (name.includes("preverb") || name.includes("prefix")) return "preverb";
  if (name.includes("marker") || name.includes("tense")) return "tense";
  if (name.includes("whole")) return "whole";
  return undefined;
}

/** A radio group of option cards. */
export function ChoiceInput({
  name,
  options,
  value,
  disabled,
  onChange,
}: {
  name: string;
  options: PromptOption[];
  value: string | null;
  disabled: boolean;
  onChange: (optionId: string) => void;
}) {
  return (
    <fieldset className="choices" disabled={disabled}>
      <legend className="sr-only">Choose one answer</legend>
      {options.map((option) => (
        <label key={option.id} className="choice" data-testid="option" data-option-id={option.id}>
          <input
            className="choice__input"
            type="radio"
            name={name}
            value={option.id}
            checked={value === option.id}
            onChange={() => onChange(option.id)}
          />
          <span className="choice__text">
            <OptionText text={option.text} lang={option.lang} />
          </span>
        </label>
      ))}
    </fieldset>
  );
}

/**
 * Tap-to-assemble. Choosing a brick in the tray appends it to the row; each
 * placed brick has move-left, move-right and remove buttons, so the whole
 * exercise works with a keyboard or a screen reader and needs no dragging.
 */
export function AssembleInput({
  pieces,
  value,
  disabled,
  result,
  onChange,
}: {
  pieces: PromptOption[];
  value: string[];
  disabled: boolean;
  /** Once the server has graded the form: the row fuses, or shakes. */
  result?: "right" | "wrong";
  onChange: (pieceIds: string[]) => void;
}) {
  const builtRef = useRef<HTMLOListElement>(null);
  const refocus = useRef<{ id: string; action: "left" | "right" } | null>(null);
  const byId = new Map(pieces.map((piece) => [piece.id, piece]));
  const built = value.flatMap((id) => {
    const piece = byId.get(id);
    return piece ? [piece] : [];
  });

  // Reordering moves DOM nodes, which drops focus: put it back on the same
  // control of the same brick (or its sibling when that one is now disabled).
  useEffect(() => {
    const target = refocus.current;
    if (!target || !builtRef.current) {
      return;
    }
    refocus.current = null;
    const item = builtRef.current.querySelector(`[data-piece-id="${CSS.escape(target.id)}"]`);
    const preferred = item?.querySelector<HTMLButtonElement>(`button[data-action="${target.action}"]:not(:disabled)`);
    const fallback = item?.querySelector<HTMLButtonElement>("button:not(:disabled)");
    (preferred ?? fallback)?.focus();
  }, [value]);

  function move(index: number, delta: -1 | 1) {
    const to = index + delta;
    if (to < 0 || to >= value.length) {
      return;
    }
    const next = [...value];
    [next[index], next[to]] = [next[to], next[index]];
    refocus.current = { id: value[index], action: delta === -1 ? "left" : "right" };
    onChange(next);
  }

  return (
    <div className={`assemble${result ? ` assemble--${result}` : ""}`}>
      <div className="assemble__built-wrap">
        <p className="assemble__label" id="assemble-built-label">
          Your form
        </p>
        <ol className="assemble__built" ref={builtRef} aria-labelledby="assemble-built-label">
          {built.map((piece, index) => (
            <li
              key={piece.id}
              className={`assemble__slot assemble__slot--filled${index === 0 ? " assemble__slot--first" : ""}${index === built.length - 1 ? " assemble__slot--last" : ""}`}
              data-testid="built-piece"
              data-piece-id={piece.id}
            >
              <Brick text={piece.text} label={piece.label} kind={kindOfLabel(piece.label)} />
              <span className="assemble__controls">
                <button
                  type="button"
                  className="icon-btn"
                  data-action="left"
                  aria-label={`Move ${piece.text} left`}
                  disabled={disabled || index === 0}
                  onClick={() => move(index, -1)}
                >
                  <ArrowLeftIcon size={16} />
                </button>
                <button
                  type="button"
                  className="icon-btn"
                  data-action="remove"
                  aria-label={`Remove ${piece.text}`}
                  disabled={disabled}
                  onClick={() => onChange(value.filter((id) => id !== piece.id))}
                >
                  <CrossIcon size={16} />
                </button>
                <button
                  type="button"
                  className="icon-btn"
                  data-action="right"
                  aria-label={`Move ${piece.text} right`}
                  disabled={disabled || index === built.length - 1}
                  onClick={() => move(index, 1)}
                >
                  <ArrowRightIcon size={16} />
                </button>
              </span>
            </li>
          ))}
          {disabled || built.length >= pieces.length ? null : (
            // The open slot the next piece will snap into. How many pieces the
            // form needs is part of the question, so only one is ever shown.
            <li className="assemble__slot assemble__slot--open" aria-hidden="true">
              <span className="assemble__socket" />
              <span className="brick__label">{built.length === 0 ? "first piece" : "next piece"}</span>
            </li>
          )}
        </ol>
        <p className="assemble__readout" aria-hidden="true">
          {built.length === 0 ? (
            "Choose a piece below. Each one snaps into the row, left to right."
          ) : (
            <>
              <Greek className="assemble__running">{built.map((piece) => piece.text).join("")}</Greek>
              <span className="assemble__names">
                {built.map((piece) => piece.label ?? "piece").join(" + ")}
              </span>
            </>
          )}
        </p>
        <p className="sr-only" aria-live="polite">
          {built.length === 0 ? "No pieces placed." : `Placed, in order: ${built.map((piece) => `${piece.text}${piece.label ? `, ${piece.label}` : ""}`).join("; ")}.`}
        </p>
      </div>

      <div className="assemble__tray-wrap">
        <p className="assemble__label" id="assemble-tray-label">
          Pieces
        </p>
        <ul className="assemble__tray" aria-labelledby="assemble-tray-label">
          {pieces.map((piece) => {
            const used = value.includes(piece.id);
            return (
              <li key={piece.id}>
                <button
                  type="button"
                  className={`brick-btn${used ? " brick-btn--used" : ""}`}
                  data-testid="piece"
                  data-piece-id={piece.id}
                  disabled={disabled || used}
                  aria-label={`${piece.text}${piece.label ? `, ${piece.label}` : ""}${used ? " (placed)" : ""}`}
                  onClick={() => onChange([...value, piece.id])}
                >
                  <Brick text={piece.text} label={piece.label} kind={kindOfLabel(piece.label)} />
                </button>
              </li>
            );
          })}
        </ul>
        {value.length > 0 ? (
          <button type="button" className="btn btn--ghost btn--small" disabled={disabled} onClick={() => onChange([])}>
            Clear the row
          </button>
        ) : null}
      </div>
    </div>
  );
}

/** A Greek text field with the on-screen polytonic keyboard. */
export function TypedInput({
  value,
  maxLength,
  disabled,
  onChange,
}: {
  value: string;
  maxLength?: number;
  disabled: boolean;
  onChange: (text: string) => void;
}) {
  const inputRef = useRef<HTMLInputElement>(null);
  const pendingCaret = useRef<number | null>(null);

  useLayoutEffect(() => {
    const caret = pendingCaret.current;
    if (caret !== null && inputRef.current) {
      pendingCaret.current = null;
      inputRef.current.setSelectionRange(caret, caret);
    }
  }, [value]);

  function applyEdit(edit: Edit) {
    if (edit.text === value) {
      inputRef.current?.setSelectionRange(edit.caret, edit.caret);
      return;
    }
    pendingCaret.current = edit.caret;
    onChange(edit.text);
  }

  return (
    <div className="typed">
      <label className="field">
        <span className="field__label">Your answer, in Greek</span>
        <input
          ref={inputRef}
          className="input input--greek"
          type="text"
          lang="grc"
          inputMode="text"
          autoCapitalize="none"
          autoCorrect="off"
          autoComplete="off"
          spellCheck={false}
          enterKeyHint="done"
          maxLength={maxLength}
          value={value}
          disabled={disabled}
          onChange={(event) => onChange(event.target.value)}
          aria-describedby="typed-help"
          data-testid="greek-input"
        />
      </label>
      <p className="typed__help" id="typed-help">
        Use the keys below, your own Greek keyboard, or paste. A missing accent or breathing is normally accepted,
        with a note.
      </p>
      <GreekKeyboard
        value={value}
        maxLength={maxLength}
        disabled={disabled}
        getSelection={() => {
          const input = inputRef.current;
          const end = input?.selectionEnd ?? value.length;
          return { start: input?.selectionStart ?? end, end };
        }}
        onEdit={applyEdit}
      />
    </div>
  );
}

/** Full parsing: one radio group per dimension. What kind of form it is, finite or participle, is given. */
export function ParseInput({
  name,
  prompt,
  value,
  disabled,
  onChange,
}: {
  name: string;
  prompt: Prompt;
  value: Record<string, string>;
  disabled: boolean;
  onChange: (fields: Record<string, string>) => void;
}) {
  const fields = prompt.fields ?? [];
  // The voices on offer follow the verb and tense the learner has chosen.
  const voices = voiceOptionIds(prompt, value);
  return (
    <div className="parse">
      {fields.map((field) => {
        const shown =
          field.name === "voice" && voices !== null
            ? (field.options ?? []).filter((option) => voices.includes(option.id))
            : (field.options ?? []);
        return (
          <fieldset key={field.name} className="parse__field" disabled={disabled}>
            <legend className="parse__legend">{field.label}</legend>
            <div className="parse__options">
              {field.name === "voice" && voices !== null && voices.length === 0 ? (
                <p className="parse__wait muted" data-testid="voice-wait">
                  Choose the tense first.
                </p>
              ) : null}
              {shown.map((option) => (
                <label key={option.id} className="pill">
                  <input
                    className="pill__input"
                    type="radio"
                    name={`${name}-${field.name}`}
                    value={option.id}
                    checked={value[field.name] === option.id}
                    onChange={() => onChange(settleParse(prompt, { ...value, [field.name]: option.id }))}
                    data-testid="field-option"
                    data-field={field.name}
                    data-option-id={option.id}
                  />
                  <span className="pill__text">
                    <OptionText text={option.text} lang={option.lang} />
                  </span>
                </label>
              ))}
            </div>
          </fieldset>
        );
      })}
      {prompt.mood ? (
        <p className="parse__mood">
          {prompt.mood === "participle" ? (
            <>
              Form: <strong>participle</strong>
            </>
          ) : (
            <>
              Mood: <strong>{prompt.mood}</strong> <span className="muted">(every finite verb in this course)</span>
            </>
          )}
        </p>
      ) : null}
    </div>
  );
}

/** The form of a decompose question as unlabelled bricks, one emphasised. */
export function DecomposeBlocks({ blocks }: { blocks: NonNullable<Prompt["blocks"]> }) {
  return (
    <ol className="brick-row brick-row--question" aria-label="The form, split into its pieces">
      {blocks.map((block, index) => (
        <li key={index} className="brick-row__item">
          <Brick text={block.text} emphasis={Boolean(block.highlight)} label={block.highlight ? "this piece" : undefined} />
        </li>
      ))}
    </ol>
  );
}

export function PromptGreek({ text }: { text: string }) {
  return (
    <p className="question__greek">
      <Greek>{text}</Greek>
    </p>
  );
}
