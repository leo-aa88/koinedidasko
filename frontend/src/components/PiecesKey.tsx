import { useMe } from "../auth/AuthContext";
import { Greek } from "./Greek";

/** Every kind of piece, in the order the pieces stand in a verb. */
const PIECES: { kind: string; sample: string; name: string }[] = [
  { kind: "preverb", sample: "ἀπο", name: "Prefix" },
  { kind: "augment", sample: "ἐ", name: "Augment" },
  { kind: "reduplication", sample: "πε", name: "Reduplication" },
  { kind: "stem", sample: "πιστευ", name: "Stem" },
  { kind: "tense", sample: "σ", name: "Tense marker" },
  { kind: "vowel", sample: "ο", name: "Connecting vowel" },
  { kind: "ending", sample: "μεν", name: "Personal ending" },
  { kind: "participle", sample: "οντ", name: "Participle marker" },
  { kind: "case", sample: "ες", name: "Case ending" },
];

/**
 * The colour key for the pieces of a verb. It grows with the learner: only
 * the kinds met so far are listed (the server says which), plus any that the
 * current lesson is introducing. The samples are illustrations, not answers.
 */
export function PiecesKey({ introducing = [] }: { introducing?: string[] }) {
  const me = useMe();
  const known = new Set<string>(["stem", "ending", ...(me.stats.pieceKinds ?? []), ...introducing]);
  const shown = PIECES.filter((piece) => known.has(piece.kind));
  // The pieces of a participle are promised only to a learner who has met one.
  const nominal = (kind: string) => kind === "participle" || kind === "case";
  const complete = PIECES.every((piece) => known.has(piece.kind) || (nominal(piece.kind) && !shown.some((one) => nominal(one.kind))));
  return (
    <section className="aside-block" aria-labelledby="pieces-key-title">
      <h2 id="pieces-key-title" className="aside-block__title">
        {complete ? "The pieces of a verb" : "The pieces so far"}
      </h2>
      <ul className="pieces-key">
        {shown.map((piece) => (
          <li key={piece.kind} className="pieces-key__item">
            <span className={`pieces-key__tile brick--${piece.kind}`} aria-hidden="true">
              <Greek>{piece.sample}</Greek>
            </span>
            <span>{piece.name}</span>
          </li>
        ))}
      </ul>
      {!complete ? (
        <p className="pieces-key__more">More pieces join the set as you meet them.</p>
      ) : null}
    </section>
  );
}
