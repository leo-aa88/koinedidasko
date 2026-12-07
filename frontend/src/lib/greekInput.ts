/**
 * Pure helpers behind the on-screen polytonic Greek keyboard.
 *
 * A diacritic key applies to the character just before the caret. The
 * character is decomposed, the mark is toggled, marks are put into the one
 * canonical order Unicode composes (diaeresis, breathing, accent, iota
 * subscript) and the result is recomposed to NFC. A combination that Greek
 * does not have (for example a circumflex on ε) is refused: the text comes
 * back unchanged.
 */

export type Diacritic =
  | "smooth"
  | "rough"
  | "acute"
  | "grave"
  | "circumflex"
  | "iota"
  | "diaeresis";

const MARK: Record<Diacritic, string> = {
  smooth: "\u0313",
  rough: "\u0314",
  acute: "\u0301",
  grave: "\u0300",
  circumflex: "\u0342",
  iota: "\u0345",
  diaeresis: "\u0308",
};

/** Marks that cannot stand together: choosing one replaces the others. */
const EXCLUSIVE: Diacritic[][] = [
  ["smooth", "rough"],
  ["acute", "grave", "circumflex"],
];

/**
 * The order in which combining marks must follow the letter to compose.
 * Breathings, accents and the diaeresis share one canonical combining class,
 * so normalization does not reorder them: this list does.
 */
const ORDER: Diacritic[] = ["diaeresis", "smooth", "rough", "acute", "grave", "circumflex", "iota"];

const KNOWN_MARKS = new Map<string, Diacritic>(
  (Object.keys(MARK) as Diacritic[]).map((name) => [MARK[name], name]),
);

// Text typed or pasted from elsewhere may spell the perispomeni as a Latin
// circumflex or tilde, or the smooth breathing as a comma above right.
const MARK_ALIASES: Record<string, Diacritic> = {
  "\u0302": "circumflex",
  "\u0303": "circumflex",
  "\u0343": "smooth",
};

const COMBINING = /[\u0300-\u036f]/;

const GREEK_LETTER = /^[\u0370-\u03ff]$/;

/** Splits one user-perceived Greek character into base letter and marks. */
function decompose(char: string): { base: string; marks: Set<Diacritic>; other: string } {
  const points = Array.from(char.normalize("NFD"));
  const base = points[0] ?? "";
  const marks = new Set<Diacritic>();
  let other = "";
  for (const point of points.slice(1)) {
    const known = KNOWN_MARKS.get(point) ?? MARK_ALIASES[point];
    if (known) {
      marks.add(known);
    } else {
      other += point;
    }
  }
  return { base, marks, other };
}

function compose(base: string, marks: Set<Diacritic>, other: string): string {
  let out = base;
  for (const name of ORDER) {
    if (marks.has(name)) {
      out += MARK[name];
    }
  }
  return (out + other).normalize("NFC");
}

/**
 * Toggle `mark` on a single Greek character. Returns the character
 * unchanged when it cannot carry the mark.
 */
export function applyDiacritic(char: string, mark: Diacritic): string {
  if (char === "") {
    return char;
  }
  const { base, marks, other } = decompose(char);
  if (!GREEK_LETTER.test(base)) {
    return char;
  }
  if (marks.has(mark)) {
    marks.delete(mark);
  } else {
    for (const group of EXCLUSIVE) {
      if (group.includes(mark)) {
        for (const rival of group) {
          marks.delete(rival);
        }
      }
    }
    marks.add(mark);
  }
  const result = compose(base, marks, other);
  // Greek has a single precomposed letter for every legitimate combination.
  // More than one code point means the mark did not attach: refuse it.
  if (Array.from(result).length !== 1) {
    return char;
  }
  return result;
}

/** Index where the character ending at `end` begins (letter + its marks). */
function previousCharStart(text: string, end: number): number {
  let start = end;
  while (start > 0) {
    const codeUnit = text.charCodeAt(start - 1);
    // Step over the low half of a surrogate pair.
    const step = codeUnit >= 0xdc00 && codeUnit <= 0xdfff && start > 1 ? 2 : 1;
    start -= step;
    if (!COMBINING.test(text.slice(start, start + step))) {
      break;
    }
  }
  return start;
}

export type Edit = { text: string; caret: number };

/** Apply a diacritic to the character just before the caret. */
export function applyDiacriticAt(text: string, caret: number, mark: Diacritic): Edit {
  const end = clamp(caret, 0, text.length);
  if (end === 0) {
    return { text, caret: end };
  }
  const start = previousCharStart(text, end);
  const before = text.slice(start, end);
  const after = applyDiacritic(before, mark);
  if (after === before) {
    return { text, caret: end };
  }
  return { text: text.slice(0, start) + after + text.slice(end), caret: start + after.length };
}

/** Apply a diacritic to the last character of the text. */
export function applyDiacriticToLast(text: string, mark: Diacritic): string {
  return applyDiacriticAt(text, text.length, mark).text;
}

/** Insert text over the selection, respecting an optional maximum length. */
export function insertAt(
  text: string,
  selectionStart: number,
  selectionEnd: number,
  insert: string,
  maxLength?: number,
): Edit {
  const start = clamp(Math.min(selectionStart, selectionEnd), 0, text.length);
  const end = clamp(Math.max(selectionStart, selectionEnd), 0, text.length);
  const next = text.slice(0, start) + insert + text.slice(end);
  if (maxLength !== undefined && next.length > maxLength) {
    return { text, caret: end };
  }
  return { text: next, caret: start + insert.length };
}

/** Delete the selection, or the whole character before the caret. */
export function backspaceAt(text: string, selectionStart: number, selectionEnd: number): Edit {
  const start = clamp(Math.min(selectionStart, selectionEnd), 0, text.length);
  const end = clamp(Math.max(selectionStart, selectionEnd), 0, text.length);
  if (start !== end) {
    return { text: text.slice(0, start) + text.slice(end), caret: start };
  }
  if (start === 0) {
    return { text, caret: 0 };
  }
  const from = previousCharStart(text, start);
  return { text: text.slice(0, from) + text.slice(start), caret: from };
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), max);
}
