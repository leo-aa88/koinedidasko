# ADR 0003 — Authored paradigms, proven by assembly and by the corpus

**Status:** accepted · 2026-12-07

## Context

The course needs roughly two thousand finite indicative forms with a labelled
"LEGO" breakdown each. The TDD forbids a universal conjugator, invented forms
and runtime generation, and requires provenance for every form.

## Decision

1. **Every spelling is authored.** `content/authoring/verbs/sN.json` holds, per
   verb and per tense/voice, one line of six explicit, accented spellings.
2. **A paradigm is included only if the New Testament attests at least one of
   its cells for that verb** (exceptions carry a written `unanchored`
   justification and block release until reviewed; currently one: λύω present
   middle/passive).
3. **Pieces are declared, not derived.** Each paradigm names its pattern and
   its pieces (prefix, augment, reduplication, stem). `internal/authoring`
   attaches the pattern's ending set and applies a small table of named sound
   changes (stop + σ, stop + θ, vowel contraction, liquid future, consonant
   assimilation). It never produces a spelling: it **proves** that the declared
   pieces and rules reproduce the authored spelling letter for letter, and
   fails the build otherwise. Irregular paradigms use a `whole.*` pattern and
   are shown as one brick.
4. **Two-way corpus check.** Every authored form is looked up in the pinned
   MACULA SBLGNT analysis and marked `attested` (with token and references) or
   `paradigm` (regular member of an attested paradigm). Conversely, every
   attested indicative spelling of a taught paradigm must equal an authored
   spelling or a listed variant, or the build fails. Attested cells of
   paradigms that are not taught are listed in `build-audit.json`.
5. **Segmentation convention** (recorded in the manifest and shown on the
   Sources page): σ and κ are the tense markers and α belongs to the ending set;
   a connecting vowel and ending that have fused on the surface are one brick,
   with the underlying pair given as a step.

## What this does and does not establish

Established mechanically: letters and iota subscript of all 2,193 forms; full
spelling including accents of the 985 attested forms; verse text, token
analyses and counts against pinned checksums.

**Not** established mechanically: accent and breathing of the 1,208 unattested
forms, the pedagogy, the English glosses and the translations. Those are the
job of the named editorial reviewer (`content/authoring/editorial-review.json`),
and the release gate fails until that review exists.

## Alternatives rejected

- A rule-based conjugator: forbidden by the product contract and unable to
  justify irregular forms.
- Using only attested forms: leaves most paradigms with one or two cells and
  cannot teach six persons.
