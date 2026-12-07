// Combining marks (U+0300–036F), Greek and Coptic, and Greek Extended.
const G = "\\u0300-\\u03ff\\u1f00-\\u1fff";

// A Greek word, optionally written as a stem or ending ("λυ-", "-ετε",
// "-ουσι(ν)"), so the hyphen and movable-nu brackets stay with the word.
const GREEK_RUN = new RegExp(`-?[${G}]+(?:(?:-|\\([${G}]+\\))[${G}]*)*`, "g");

export type TextRun = { text: string; greek: boolean };

/**
 * Split English prose that quotes Greek into runs, so the Greek can be
 * marked up with lang="grc" and set in the polytonic typeface.
 */
export function splitGreekRuns(text: string): TextRun[] {
  const runs: TextRun[] = [];
  let last = 0;
  for (const match of text.matchAll(GREEK_RUN)) {
    const start = match.index;
    if (start > last) {
      runs.push({ text: text.slice(last, start), greek: false });
    }
    runs.push({ text: match[0], greek: true });
    last = start + match[0].length;
  }
  if (last < text.length) {
    runs.push({ text: text.slice(last), greek: false });
  }
  return runs;
}
