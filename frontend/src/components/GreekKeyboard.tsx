import type { MouseEvent } from "react";

import { type Diacritic, type Edit, applyDiacriticAt, backspaceAt, insertAt } from "../lib/greekInput";
import { BackspaceIcon } from "./Icons";

const LETTERS: { char: string; name: string }[] = [
  { char: "α", name: "alpha" },
  { char: "β", name: "beta" },
  { char: "γ", name: "gamma" },
  { char: "δ", name: "delta" },
  { char: "ε", name: "epsilon" },
  { char: "ζ", name: "zeta" },
  { char: "η", name: "eta" },
  { char: "θ", name: "theta" },
  { char: "ι", name: "iota" },
  { char: "κ", name: "kappa" },
  { char: "λ", name: "lambda" },
  { char: "μ", name: "mu" },
  { char: "ν", name: "nu" },
  { char: "ξ", name: "xi" },
  { char: "ο", name: "omicron" },
  { char: "π", name: "pi" },
  { char: "ρ", name: "rho" },
  { char: "σ", name: "sigma" },
  { char: "ς", name: "final sigma" },
  { char: "τ", name: "tau" },
  { char: "υ", name: "upsilon" },
  { char: "φ", name: "phi" },
  { char: "χ", name: "chi" },
  { char: "ψ", name: "psi" },
  { char: "ω", name: "omega" },
];

// Each mark is shown on a sample vowel so it is recognisable at key size.
const MARKS: { mark: Diacritic; sample: string; name: string }[] = [
  { mark: "smooth", sample: "ἀ", name: "smooth breathing" },
  { mark: "rough", sample: "ἁ", name: "rough breathing" },
  { mark: "acute", sample: "ά", name: "acute accent" },
  { mark: "grave", sample: "ὰ", name: "grave accent" },
  { mark: "circumflex", sample: "ᾶ", name: "circumflex accent" },
  { mark: "iota", sample: "ᾳ", name: "iota subscript" },
  { mark: "diaeresis", sample: "ϊ", name: "diaeresis" },
];

/** Keeps focus (and the caret) where it is when a key is pressed by pointer. */
function keepFocus(event: MouseEvent) {
  event.preventDefault();
}

/**
 * On-screen polytonic Greek keyboard. It edits at the caret of the input it
 * serves: `getSelection` reports that caret and `onEdit` receives the new
 * text and caret. The device keyboard and paste keep working alongside it.
 */
export function GreekKeyboard({
  value,
  maxLength,
  disabled = false,
  getSelection,
  onEdit,
}: {
  value: string;
  maxLength?: number;
  disabled?: boolean;
  getSelection: () => { start: number; end: number };
  onEdit: (edit: Edit) => void;
}) {
  const type = (text: string) => {
    const { start, end } = getSelection();
    onEdit(insertAt(value, start, end, text, maxLength));
  };
  const mark = (diacritic: Diacritic) => {
    const { start, end } = getSelection();
    if (start !== end) {
      return;
    }
    onEdit(applyDiacriticAt(value, end, diacritic));
  };
  const erase = () => {
    const { start, end } = getSelection();
    onEdit(backspaceAt(value, start, end));
  };

  return (
    <div className="gk" role="group" aria-label="Greek keyboard">
      <div className="gk__keys">
        {LETTERS.map((letter) => (
          <button
            key={letter.char}
            type="button"
            className="gk__key"
            lang="grc"
            aria-label={letter.name}
            title={letter.name}
            disabled={disabled}
            onMouseDown={keepFocus}
            onClick={() => type(letter.char)}
          >
            {letter.char}
          </button>
        ))}
      </div>
      <p className="gk__help">
        Accents and breathings change the letter just before the cursor: type the vowel first, then its marks.
      </p>
      <div className="gk__keys gk__keys--marks">
        {MARKS.map((item) => (
          <button
            key={item.mark}
            type="button"
            className="gk__key gk__key--mark"
            aria-label={item.name}
            title={item.name}
            disabled={disabled}
            onMouseDown={keepFocus}
            onClick={() => mark(item.mark)}
          >
            <span lang="grc" aria-hidden="true">
              {item.sample}
            </span>
          </button>
        ))}
        <button
          type="button"
          className="gk__key gk__key--wide gk__key--space"
          aria-label="space"
          title="space"
          disabled={disabled}
          onMouseDown={keepFocus}
          onClick={() => type(" ")}
        >
          <span aria-hidden="true">space</span>
        </button>
        <button
          type="button"
          className="gk__key gk__key--wide gk__key--back"
          aria-label="backspace"
          title="backspace"
          disabled={disabled}
          onMouseDown={keepFocus}
          onClick={erase}
        >
          <BackspaceIcon />
        </button>
      </div>
    </div>
  );
}
