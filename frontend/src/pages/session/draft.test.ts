import { describe, expect, it } from "vitest";

import type { Prompt } from "../../api/types";
import { initialDraft, inputModeOf, responseOf } from "./draft";

const base = { kind: "x", instruction: "Do it." };

describe("inputModeOf", () => {
  it("is decided by the fields the prompt carries", () => {
    expect(inputModeOf({ ...base, typedInput: true, maxLength: 40 })).toBe("typed");
    expect(inputModeOf({ ...base, fields: [{ name: "tense", label: "Tense", options: [] }] })).toBe("parse");
    expect(inputModeOf({ ...base, pieces: [{ id: "a", text: "λυ" }] })).toBe("assemble");
    expect(inputModeOf({ ...base, options: [{ id: "a", text: "to loose" }] })).toBe("choice");
    expect(inputModeOf({ ...base })).toBe("unsupported");
  });
});

describe("responseOf", () => {
  const parse: Prompt = {
    ...base,
    fields: [
      { name: "lemma", label: "Verb", options: [{ id: "l1", text: "λύω" }, { id: "l2", text: "πιστεύω" }] },
      { name: "tense", label: "Tense", options: [{ id: "t1", text: "present" }] },
    ],
  };

  it("prefills dimensions that have only one option", () => {
    expect(initialDraft(parse).fields).toEqual({ tense: "t1" });
  });

  it("requires every parse field", () => {
    const draft = initialDraft(parse);
    expect(responseOf(parse, draft)).toBeNull();
    expect(responseOf(parse, { ...draft, fields: { ...draft.fields, lemma: "l2" } })).toEqual({
      fields: { lemma: "l2", tense: "t1" },
    });
  });

  it("sends typed text trimmed and in NFC", () => {
    const typed: Prompt = { ...base, typedInput: true };
    const draft = { ...initialDraft(typed), text: "  λύω " };
    expect(responseOf(typed, draft)).toEqual({ text: "λύω" });
    expect(responseOf(typed, { ...draft, text: "   " })).toBeNull();
  });

  it("sends pieces in the order they were placed", () => {
    const assemble: Prompt = { ...base, pieces: [{ id: "a", text: "λυ" }, { id: "b", text: "ω" }] };
    expect(responseOf(assemble, initialDraft(assemble))).toBeNull();
    expect(responseOf(assemble, { ...initialDraft(assemble), pieceIds: ["b", "a"] })).toEqual({ pieceIds: ["b", "a"] });
  });

  it("sends the chosen option", () => {
    const choice: Prompt = { ...base, options: [{ id: "a", text: "to loose" }] };
    expect(responseOf(choice, initialDraft(choice))).toBeNull();
    expect(responseOf(choice, { ...initialDraft(choice), optionId: "a" })).toEqual({ optionId: "a" });
  });
});
