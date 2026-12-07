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
  return { optionId: null, pieceIds: [], text: "", fields };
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
