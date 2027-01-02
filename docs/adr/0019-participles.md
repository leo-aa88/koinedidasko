# ADR 0019 — Participles

**Status:** accepted · 2027-01-01 · decided by the owner · extends TDD §1
(lifts three non-goals: participle instruction, and, only as far as reading
participles needs them, noun declension and syntax) · extends ADR 0008, 0011,
0012, 0013, 0014 and 0017

## Context

The course teaches the indicative: 15,612 of the 28,102 verb tokens of the
pinned text (55.6%). Participles are the next 6,657 (23.7%). They are not a
further tense. A participle has no person; it has gender and case, which a
learner of this course has never met.

Counted in the pinned text (corpus tags, 2027-01-01): present 3,688, aorist
2,284, perfect 673, future 12. The sixty verbs of the course supply 3,189 of
the 6,657.

## Decisions

### Course

- Four sections follow the six: 7 present, 8 aorist and 9 perfect participles,
  10 participles in context. Each introduces ten new verbs: **one hundred
  verbs, ten sections**. The forty are chosen after a corpus audit. Frequency
  informs the choice and does not make it. Compounds are lexemes of their own
  and may be chosen.
- Section 7 opens with a subsection of nominal foundations, taught **through
  participles** of familiar verbs. There is no noun exercise engine. The
  article is a reference table derived from the corpus, never scored.
- Cases are told apart in a question only once contrasting cases are taught.
- Sections need not have the same number of lessons.
- The future participle is shown, not drilled, and has no review target.

### Three different things

1. **What a spelling can be.** Every legitimate analysis, taught or not.
2. **What the course teaches.** The form records.
3. **What a session may ask.** The scope of ADR 0013 and 0017.

A form record is one cell. The other cells its spelling can be
(`Form.AlsoCells`) come from the endings of its pattern: -οντος is masculine
and neuter for every verb, whether or not the text has the neuter of this
one. So an answer that is right is never marked wrong because the course has
no record of it, and nothing is taught that is not recorded.

A question states the mood it is about. The other mood's analysis of a
spelling (πιστεύουσι, "they believe" or "to those believing") counts against
a question only once the learner has been taught that mood. Sections 1–6
therefore ask exactly what they asked.

When a new verb's indicative paradigm is left out of teaching, the exclusion
is declared for the whole paradigm, with its reason, and must keep the
paradigm's legitimate analyses in (1). That is implemented with the first new
verb, not before.

### Inventory

- **Attested cells only**, except one model verb for each pattern, which has
  the complete paradigm. For the present active it is ἔχω: 17 of its 24 cells
  are attested, more than of any other regular verb. Full paradigms of the
  sixty verbs would be 4,776 records, of which 730 are attested.
- The vocative is not a cell. Its forms here are the nominative's; such a
  token counts as the nominative form and is not used in a verse question.
- Surfaces are authored and proved from their pieces as before. Two kinds of
  piece are new: the participle marker and the case ending.

### Identity

| | Indicative (unchanged) | Participle |
|---|---|---|
| Form | `echo.pres.act.1sg` | `echo.ptcp.pres.act.m.nom.sg` |
| Paradigm key, focus | `pres.act` | `ptcp.pres.act` |
| Pool | `echo\|pres\|act` | `echo\|ptcp.pres\|act` |

`pres.act` never matches a participle. A section owns the paradigms under its
own prefix (`Section.Owns`), so a present participle is another tense's
material to section 1 and the indicative present is to section 7.

### Mastery

Dimensions, not cells: `mood:`, `gender:`, `case:` and `num:`, and one target
for the pattern as a whole, `cell:ptcp.pres.act`, credited by a parse only
when every field is right. Of the 162 cells the text attests across all
tenses and voices, 61 have fewer than five tokens; targets for them would
never come up. `num:` is not `pn:`: number without person is another skill,
and no evidence is moved from one to the other.

Targets are named by the full word: `mood:participle`, `gender:feminine`,
`case:dative`, `num:plural`. A review can be limited to participles by the
filter `ptcp.pres`; `pres` is the indicative alone.

A parse offers a field only when the learner knows two values of it. The
others are stated in the question. What is offered depends on what has been
taught and never on the answer.

A parse names the form, in a verse as on its own (ADR 0016): every analysis
the spelling allows is right, and the feedback says which one the verse has.
An answer is evidence about a dimension only where the spelling settles it.
ἔχοντι is masculine or neuter, and neither answer shows that the learner can
tell the two apart, so it is evidence about the case and not the gender.
"Which gender, case or number?" is asked only of a spelling that settles it.
Participles are never asked for their English: "having" is the same for all
of them and shows nothing.

### Syntax

Agreement and interpretation in a verse are scored only from an editor's
annotation that names the partner token. Gender, case and number can show
that an annotated partner agrees; they cannot show that it is the right one.
Disputed readings stay unscored, with an open question.

### Principal parts

They describe the verb, not its exercises. For a new verb they come from
attested forms, or from an editorial entry with its source; a part that is
not known is marked missing.

### Unfinished sections

A section may be marked `draft`. It is then exempt from the counts a finished
section must meet (ten verbs, a challenge) and **the release gate refuses
it**.

Learners are not served it (decided by the owner, 2027-01-02). The server
leaves a draft section out when it starts (`Bundle.WithoutDrafts`), together
with the verbs, concepts and forms that only the draft teaches, so that no
lesson, count, filter or verb page mentions it. The course is then what it
would be had the draft not been merged. `KOINE_SHOW_DRAFTS=1` shows drafts for
working on them and in the tests; production refuses to start with it.
Removing `draft` from a finished section is what publishes it.

### Display

The model participle is a table of gender, case and number (`NominalTable`),
derived like the tables of ADR 0014. The lesson on agreement shows the
article in the same table, from the corpus extract. A verb's page shows the
participles taught so far; a cell the course does not have is a dash, and a
regular form the text does not have is marked. "All six tenses" stays the
achievement for the indicative; a draft section earns none.

## Consequences

- The first slice is section 7's foundations: seven lessons on the present
  active participle of 26 familiar verbs with regular, uncontracted stems.
  Contract verbs, εἰμί and the μι-verbs need lessons of their own.
- Still to come with the later sections: a parse that asks the mood, the
  paradigm-level exclusion, sourced principal parts, and the agreement
  annotation.
- Measured against `main` on the same machine (2027-01-02): bundle 16.2 MB
  against 15.6 MB, server binary 89.8 MB against 87.7 MB, memory after start
  about 118 MB against 103–111 MB, start-up 0.2 s for both. Planning a session
  takes what it took (0.7–4.5 ms); a participle lesson takes 2.1 ms. The
  validator takes about 20 s longer. No change to how content is loaded is
  needed for this slice; measure again when the aorist pools are added.
