# ADR 0006 — What a review target is

**Status:** accepted · 2026-12-07 · extended by [ADR 0008](0008-mastery-dimensions.md) (person-and-number and piece targets; evidence per component)

Review units are concrete, question-tested targets, not the theoretical grid of
every verb in every cell:

| Target id | Meaning | Tested by |
| --- | --- | --- |
| `lex:<verb>` | the meaning of a verb | lexical choice, Greek→English, stem choice, the verb field of a parse |
| `cell:<tense>.<voice>.<person+number>` | recognising or producing that ending set cell | English→Greek, ending choice, transform, assemble, conjugate, the person/number fields of a parse |
| `tense:<tense>` | recognising a tense by its signs | tense question, the tense field of a parse, labelling an augment/marker brick |
| `voice:<voice>` | recognising a voice | voice question, the voice field of a parse |
| `rule:*`, `stem:*`, `irr:*` | one sound-change rule or one verb-specific stem | assemble, conjugate, transform on a form that uses it |

Evidence is written only for targets an item actually tested, and per field for
parses: one wrong field does not erase the others. A distractor or a word in a
passage is never evidence. Remedial retries and hinted answers are recorded but
never promote a target. The scheduler is the six-stage ladder of TDD §7.1
(`internal/mastery`, pure functions with table tests); FSRS was deliberately
not built.
