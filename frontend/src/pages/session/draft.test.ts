import { describe, expect, it } from "vitest";

import type { Prompt } from "../../api/types";
import { initialDraft, inputModeOf, responseOf, settleParse, voiceOptionIds } from "./draft";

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

describe("voice choices of a parse", () => {
  // Present and imperfect offer active and middle/passive; the aorist
  // active, middle and passive; εἰμί in the imperfect active, middle and
  // passive. The ids are opaque, as the server sends them.
  const lemma = { name: "lemma", label: "Verb", options: [{ id: "lyo", text: "λύω" }, { id: "eimi", text: "εἰμί" }] };
  const tense = {
    name: "tense",
    label: "Tense",
    options: [{ id: "pres", text: "present" }, { id: "impf", text: "imperfect" }, { id: "aor", text: "aorist" }],
  };
  const voice = {
    name: "voice",
    label: "Voice",
    options: [
      { id: "act", text: "active" },
      { id: "mid", text: "middle" },
      { id: "pas", text: "passive" },
      { id: "mp", text: "middle/passive" },
    ],
  };
  const parse: Prompt = {
    ...base,
    fields: [lemma, tense, voice],
    voiceChoices: [
      { tense: "pres", options: ["act", "mp"] },
      { tense: "impf", options: ["act", "mp"] },
      { tense: "impf", lemma: "eimi", options: ["act", "mid", "pas"] },
      { tense: "aor", options: ["act", "mid", "pas"] },
    ],
  };

  it("shows no voice until a tense is chosen, then that tense's voices", () => {
    expect(voiceOptionIds(parse, {})).toEqual([]);
    expect(voiceOptionIds(parse, { tense: "pres" })).toEqual(["act", "mp"]);
    expect(voiceOptionIds(parse, { tense: "aor", lemma: "lyo" })).toEqual(["act", "mid", "pas"]);
  });

  it("does not filter a prompt without voice choices", () => {
    expect(voiceOptionIds({ ...parse, voiceChoices: undefined }, { tense: "pres" })).toBeNull();
    expect(settleParse({ ...parse, voiceChoices: undefined }, { voice: "mid" })).toEqual({ voice: "mid" });
  });

  it("clears a voice the newly chosen tense does not offer", () => {
    const chosen = { lemma: "lyo", tense: "aor", voice: "pas" };
    expect(settleParse(parse, { ...chosen, tense: "impf" })).toEqual({ lemma: "lyo", tense: "impf" });
    // A voice the new tense also offers is kept.
    expect(settleParse(parse, { lemma: "lyo", tense: "pres", voice: "act" })).toEqual({ lemma: "lyo", tense: "pres", voice: "act" });
    expect(settleParse(parse, { lemma: "lyo", tense: "impf", voice: "act" })).toEqual({ lemma: "lyo", tense: "impf", voice: "act" });
  });

  it("follows the verb and tense the learner picks for the imperfect of εἰμί", () => {
    // The εἰμί entry applies only when the learner has picked εἰμί and the
    // imperfect, whatever the right answer is.
    expect(voiceOptionIds(parse, { lemma: "eimi", tense: "impf" })).toEqual(["act", "mid", "pas"]);
    expect(voiceOptionIds(parse, { lemma: "lyo", tense: "impf" })).toEqual(["act", "mp"]);
    expect(voiceOptionIds(parse, { tense: "impf" })).toEqual(["act", "mp"]);
    expect(voiceOptionIds(parse, { lemma: "eimi", tense: "pres" })).toEqual(["act", "mp"]);
    // Changing the verb away from εἰμί clears a middle that is no longer on offer.
    expect(settleParse(parse, { lemma: "lyo", tense: "impf", voice: "mid" })).toEqual({ lemma: "lyo", tense: "impf" });
  });

  it("fills in a voice that is the only one on offer", () => {
    const early: Prompt = {
      ...parse,
      fields: [lemma, { name: "tense", label: "Tense", options: [{ id: "pres", text: "present" }] }, voice],
      voiceChoices: [{ tense: "pres", options: ["act"] }],
    };
    expect(initialDraft(early).fields).toEqual({ tense: "pres", voice: "act" });
  });
});
