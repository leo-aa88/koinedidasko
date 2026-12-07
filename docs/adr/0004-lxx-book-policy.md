# ADR 0004 — Septuagint counting policy

**Status:** accepted, pending editorial confirmation (open question `q-lxx-policy`)

## Context

`OpenScriptorium/lxx-morph` (revision `c91f6b1`) ships 59 per-book files of
Rahlfs' 1935 text. Six books exist twice, in parallel recensions, and the Odes
re-print canticles from other books and from Luke. Counting every file would
count many verses twice.

## Decision

Count one text per book:

| Counted | Excluded parallel | Why |
| --- | --- | --- |
| `joshua-vaticanus-b` (full text) | `joshua` (A-text of 15:21–62; 18:22–19:45 only) | the unsuffixed file is a 96-verse fragment |
| `judges` (A) | `judges-vaticanus-b` | one recension per book |
| `tobit` (BA) | `tobit-sinaiticus` | one recension per book |
| `daniel` (Old Greek) | `daniel-theodotion` | one recension per book |
| `susanna` (Old Greek) | `susanna-theodotion` | one recension per book |
| `bel-and-the-dragon` (Old Greek) | `bel-and-the-dragon-theodotion` | one recension per book |
| — | `odes` | duplicates of counted passages and of NT canticles; side effect: the Prayer of Manasseh is not counted |

52 files are counted (582,956 tokens). A lemma count is the number of tokens
with `pos` `verb` or `participle` whose `lemma` equals a mapped lemma
(`content/authoring/lexicon.json`). The only non-identity mapping is
ἀποθνῄσκω → ἀποθνήσκω (LSJ spelling in lxx-morph).

Tokens of the excluded files are reported per verb in
`content/corpus/frequency.json` (`excludedVariantTokens`) and never added.

## Caveat shown to learners

The dataset's morphology comes from Morpheus plus automated disambiguation and
corrections. Counts are edition- and snapshot-specific. The validator warns
when 10% or more of a verb's tokens carry `low` tagging confidence (currently
ὁράω: 340 of 1,392).
