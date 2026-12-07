import { describe, expect, it } from "vitest";

import {
  applyDiacritic,
  applyDiacriticAt,
  applyDiacriticToLast,
  backspaceAt,
  insertAt,
  type Diacritic,
} from "./greekInput";

function chain(start: string, ...marks: Diacritic[]): string {
  return marks.reduce((char, mark) => applyDiacritic(char, mark), start);
}

function permutations<T>(items: T[]): T[][] {
  if (items.length <= 1) {
    return [items];
  }
  return items.flatMap((item, index) =>
    permutations([...items.slice(0, index), ...items.slice(index + 1)]).map((rest) => [item, ...rest]),
  );
}

describe("applyDiacritic", () => {
  it("adds a single accent", () => {
    expect(applyDiacritic("α", "acute")).toBe("ά");
    expect(applyDiacritic("α", "acute")).toBe("\u03ac");
    expect(applyDiacritic("ε", "grave")).toBe("ὲ");
    expect(applyDiacritic("ω", "circumflex")).toBe("ῶ");
    expect(applyDiacritic("η", "iota")).toBe("ῃ");
    expect(applyDiacritic("ι", "diaeresis")).toBe("ϊ");
  });

  it("adds breathings, also on rho", () => {
    expect(applyDiacritic("ε", "smooth")).toBe("ἐ");
    expect(applyDiacritic("υ", "rough")).toBe("ὑ");
    expect(applyDiacritic("ρ", "rough")).toBe("ῥ");
  });

  it("stacks rough breathing, circumflex and iota subscript on eta", () => {
    expect(chain("η", "rough", "circumflex", "iota")).toBe("ᾗ");
    expect(chain("η", "rough", "circumflex", "iota")).toBe("\u1f97");
  });

  it("is independent of the order the marks are pressed in", () => {
    for (const order of permutations<Diacritic>(["rough", "circumflex", "iota"])) {
      expect(chain("η", ...order)).toBe("ᾗ");
    }
    for (const order of permutations<Diacritic>(["smooth", "acute"])) {
      expect(chain("α", ...order)).toBe("ἄ");
    }
    for (const order of permutations<Diacritic>(["diaeresis", "acute"])) {
      expect(chain("ι", ...order)).toBe("ΐ");
    }
    for (const order of permutations<Diacritic>(["smooth", "grave", "iota"])) {
      expect(chain("ω", ...order)).toBe("ᾢ");
    }
  });

  it("always returns NFC", () => {
    const marks: Diacritic[] = ["smooth", "rough", "acute", "grave", "circumflex", "iota", "diaeresis"];
    for (const letter of "αεηιουωρ") {
      for (const first of marks) {
        for (const second of marks) {
          const out = chain(letter, first, second);
          expect(out).toBe(out.normalize("NFC"));
          expect(Array.from(out)).toHaveLength(1);
        }
      }
    }
  });

  it("accepts decomposed input", () => {
    // alpha + combining smooth breathing, eta + combining iota subscript
    expect(applyDiacritic("\u03b1\u0313", "acute")).toBe("ἄ");
    expect(applyDiacritic("\u03b7\u0345", "circumflex")).toBe("ῇ");
    // a Latin circumflex pasted as a perispomeni is read as one
    expect(applyDiacritic("\u03c9\u0302", "smooth")).toBe("ὦ");
  });

  it("replaces a rival mark instead of stacking it", () => {
    expect(chain("α", "acute", "grave")).toBe("ὰ");
    expect(chain("α", "acute", "circumflex")).toBe("ᾶ");
    expect(chain("ο", "smooth", "rough")).toBe("ὁ");
  });

  it("toggles a mark off when it is pressed again", () => {
    expect(chain("α", "acute", "acute")).toBe("α");
    expect(chain("ᾗ", "iota")).toBe("ἧ");
    expect(chain("ἄ", "smooth")).toBe("ά");
  });

  it("refuses combinations Greek does not have", () => {
    expect(applyDiacritic("ε", "circumflex")).toBe("ε");
    expect(applyDiacritic("ο", "iota")).toBe("ο");
    expect(applyDiacritic("α", "diaeresis")).toBe("α");
    expect(applyDiacritic("λ", "acute")).toBe("λ");
    expect(applyDiacritic("ς", "smooth")).toBe("ς");
  });

  it("leaves non-Greek characters alone", () => {
    expect(applyDiacritic("a", "acute")).toBe("a");
    expect(applyDiacritic(" ", "acute")).toBe(" ");
    expect(applyDiacritic("", "acute")).toBe("");
  });
});

describe("applyDiacriticToLast", () => {
  it("changes only the last character", () => {
    expect(applyDiacriticToLast("λυ", "acute")).toBe("λύ");
    expect(applyDiacriticToLast("πιστευ", "acute") + "ω").toBe("πιστεύω");
    expect(applyDiacriticToLast("", "acute")).toBe("");
    expect(applyDiacriticToLast("λ", "acute")).toBe("λ");
  });
});

describe("applyDiacriticAt", () => {
  it("applies to the character before the caret and keeps the caret after it", () => {
    expect(applyDiacriticAt("λυω", 2, "acute")).toEqual({ text: "λύω", caret: 2 });
    expect(applyDiacriticAt("λυω", 0, "acute")).toEqual({ text: "λυω", caret: 0 });
  });

  it("treats a letter with loose combining marks as one character", () => {
    // lambda, upsilon + combining acute, omega: the caret sits after the mark
    const loose = "\u03bb\u03c5\u0301\u03c9";
    expect(applyDiacriticAt(loose, 3, "acute")).toEqual({ text: "λυω", caret: 2 });
    expect(applyDiacriticAt(loose, 3, "smooth")).toEqual({ text: "λὔω", caret: 2 });
  });
});

describe("insertAt and backspaceAt", () => {
  it("inserts at the caret and over a selection", () => {
    expect(insertAt("λω", 1, 1, "υ")).toEqual({ text: "λυω", caret: 2 });
    expect(insertAt("λxxω", 1, 3, "υ")).toEqual({ text: "λυω", caret: 2 });
  });

  it("respects the maximum length", () => {
    expect(insertAt("λυω", 3, 3, "ν", 3)).toEqual({ text: "λυω", caret: 3 });
    expect(insertAt("λυω", 1, 2, "ε", 3)).toEqual({ text: "λεω", caret: 2 });
  });

  it("deletes the character before the caret, marks included", () => {
    expect(backspaceAt("λύω", 2, 2)).toEqual({ text: "λω", caret: 1 });
    expect(backspaceAt("\u03bb\u03c5\u0301\u03c9", 3, 3)).toEqual({ text: "λω", caret: 1 });
    expect(backspaceAt("λύω", 0, 0)).toEqual({ text: "λύω", caret: 0 });
    expect(backspaceAt("λύω", 1, 3)).toEqual({ text: "λ", caret: 1 });
  });
});
