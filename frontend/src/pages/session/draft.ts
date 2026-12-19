import type { AnswerResponse, Prompt } from "../../api/types";

/** What the learner has entered so far for the current question. */
export type Draft = {
  optionId: string | null;
  pieceIds: string[];
  text: string;
  fields: Record<string, string>;
};

export type InputMode = "typed" | "parse" | "assemble" | "choice" | "unsupported";

/** Which control a prompt needs, decided by the fields it carries. */
export function inputModeOf(prompt: Prompt): InputMode {
  if (prompt.typedInput) {
    return "typed";
  }
  if (prompt.fields && prompt.fields.length > 0) {
    return "parse";
  }
  if (prompt.pieces && prompt.pieces.length > 0) {
    return "assemble";
  }
  if (prompt.options && prompt.options.length > 0) {
    return "choice";
  }
  return "unsupported";
}

export function initialDraft(prompt: Prompt): Draft {
  const fields: Record<string, string> = {};
  // A dimension with a single possibility is not a decision: fill it in.
  for (const field of prompt.fields ?? []) {
    const options = field.options ?? [];
    if (options.length === 1) {
      fields[field.name] = options[0].id;
    }
  }
  return { optionId: null, pieceIds: [], text: "", fields: settleParse(prompt, fields) };
}

/**
 * The voice options a parse offers for the verb and tense chosen so far:
 * null when the prompt does not filter them, empty until a tense is chosen.
 * The server sends the choices for every tense and verb on offer, so what is
 * shown follows the learner's choices, never the right answer.
 */
export function voiceOptionIds(prompt: Prompt, fields: Record<string, string>): string[] | null {
  const choices = prompt.voiceChoices ?? [];
  if (choices.length === 0) {
    return null;
  }
  const tense = fields.tense;
  if (!tense) {
    return [];
  }
  const entry =
    choices.find((choice) => choice.tense === tense && choice.lemma === fields.lemma) ??
    choices.find((choice) => choice.tense === tense && !choice.lemma);
  return entry?.options ?? [];
}

/**
 * Keeps a parse draft consistent with what is on offer: a voice the chosen
 * verb and tense do not offer is cleared, and a single voice is filled in.
 */
export function settleParse(prompt: Prompt, fields: Record<string, string>): Record<string, string> {
  const allowed = voiceOptionIds(prompt, fields);
  if (allowed === null) {
    return fields;
  }
  const next = { ...fields };
  if (next.voice && !allowed.includes(next.voice)) {
    delete next.voice;
  }
  if (!next.voice && allowed.length === 1) {
    next.voice = allowed[0];
  }
  return next;
}

/** The request body for the answer, or null while the draft is incomplete. */
export function responseOf(prompt: Prompt, draft: Draft): AnswerResponse | null {
  switch (inputModeOf(prompt)) {
    case "typed": {
      const text = draft.text.normalize("NFC").trim();
      return text === "" ? null : { text };
    }
    case "parse": {
      const names = (prompt.fields ?? []).map((field) => field.name);
      if (names.some((name) => !draft.fields[name])) {
        return null;
      }
      return { fields: Object.fromEntries(names.map((name) => [name, draft.fields[name]])) };
    }
    case "assemble":
      return draft.pieceIds.length === 0 ? null : { pieceIds: draft.pieceIds };
    case "choice":
      return draft.optionId === null ? null : { optionId: draft.optionId };
    default:
      return null;
  }
}
