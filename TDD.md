# Koine Greek Verb Trainer — Technical Design Document

**Version:** 1.0 · MVP implementation contract  
**Date:** 2026-12-06 · **Revised:** 2026-12-11 (§4: accents that make another form; §6: mixed paradigms, attestation apart from annotation; §7: one 70% gate, mastery dimensions, verse-only reading lessons, parsing apart from reading in context, cell evidence; passage pools, session scope; §3.5: the table of a pattern; ADR 0007–0014)  
**Status:** Proposed technical baseline; product scope fixed, technical defaults identified below.  
**Working name:** Koine Greek Verb Trainer (not a branding or domain decision).

## 1. Product vision

Build an English-language web application that teaches learners to understand, construct, translate and recognize Koine Greek indicative verbs, ultimately in the Greek New Testament.

**The core product is a teaching engine, AS DIDACTIC AS POSSIBLE, not a conjugation engine.**

The curriculum is the product; software delivers it. Teach one mechanism at a time, show how meaningful components fit together, explain transformations and exceptions, and repeatedly recall earlier material. Success is transferable understanding and delayed retention, not XP or lesson completion alone.

Target learners know or are learning the Greek alphabet; no prior verb morphology is assumed. Provide a brief optional alphabet/input orientation, not a separate language course. Avoid unexplained terminology; define person, number, tense/aspect, voice, mood, lemma, stem, augment and ending at first use. Teach Greek aspect carefully: an aorist is not inherently instantaneous, present is not inherently continuous, and middle is not invariably reflexive.

## 2. Scope and decisions

### Fixed requirements

- Exactly 60 verb lemmas in the release curriculum; six sections of ten newly introduced verbs each.
- Indicative mood only: present, imperfect, future, aorist, perfect and pluperfect, in that order.
- Active, middle and passive where linguistically appropriate; six persons (1/2/3 singular/plural) when available.
- Each section progressively introduces its ten new verbs, exercises earlier tenses as well as the new one, and reuses earlier vocabulary.
- Each voice-oriented subsection ends with an authentic NT contextual parsing exercise of a studied verb.
- Visual component-building (LEGO analogy), regular patterns, explicit irregularities, diagnostic feedback.
- Vocabulary introductions show lemma, English meanings, NT and LXX lemma-token counts, and an authentic NT excerpt containing the dictionary form wherever attested, with English translation.
- Bidirectional translation, morphological component exercises, full parsing, contextual parsing, adaptive review, gamified progression.
- English UI and instruction; Greek polytonic text.
- Gombit (Go, React, TypeScript); Fly.io hosting; Cloudflare domain/DNS; passwordless email link.

### Technical defaults proposed in this document

PostgreSQL (Fly Managed Postgres), Resend, same-origin modular monolith, immutable versioned content bundles, deterministic server-side selection, DB-backed opaque sessions, simple transparent review scheduler (not FSRS in v1), native accessible controls, authored teaching translations, conservative accent-tolerant typing. These choices are reversible; changes require a documented rationale. Pin dependency versions after inspecting the actual Gombit release/repository.

*Amended 2027-01-01, ADR 0019.* The course is being extended to one hundred verbs in ten sections; sections 7–10 teach participles. The requirements above describe the indicative course (sections 1–6) and hold for it unchanged. Of the non-goals below, participle instruction is lifted, and noun declension and syntax only as far as reading participles needs them.

### Non-goals

Subjunctive, imperative, optative, infinitive and participle instruction; noun declensions; general syntax; full Bible translation; LXX exercises; universal conjugation generation; AI tutor/runtime LLM; payments, ads, leaderboards, multiplayer, push notifications, native apps, public profiles, content CMS, offline syncing, microservices, Redis, queues. Non-indicative forms may appear in authentic quotations but cannot be tested or required for advancement. Do not build future mood teaching infrastructure beyond a straightforward extensible data representation.

## 3. Learning architecture

### 3.1 Six-section curriculum

| Section | New | Total | Focus |
|---|---:|---:|---|
| S1 Present indicative | 10 | 10 | Lexical stems, thematic vowels, primary endings, contractions, shared middle/passive morphology, common irregulars |
| S2 Imperfect indicative | 10 | 20 | Augments (syllabic/temporal as applicable), secondary endings, contrast with present |
| S3 Future indicative | 10 | 30 | Future stems, sigma and sound changes, liquid/contract patterns, middle versus passive futures |
| S4 Aorist indicative | 10 | 40 | Sigmatic, second and other aorist patterns; augment; active/middle/passive; contrast with imperfect and future |
| S5 Perfect indicative | 10 | 50 | Reduplication, perfect stems, kappa and other patterns, perfect middle/passive, aspect in context |
| S6 Pluperfect indicative | 10 | 60 | Past-state/result contexts, perfect stem and secondary forms, variation; cumulative indicative mastery |

*Added 2027-01-01, ADR 0019.* Sections 7 (present participles), 8 (aorist), 9 (perfect) and 10 (participles in context) follow. Of section 7 the foundations subsection, seven lessons on gender, case and number taught through the present active participle, is written; its other participles, ten verbs and challenge are still to come.

Subsections: active, middle, passive (combine middle/passive morphology where forms are shared, particularly present/imperfect and perfect/pluperfect; explain distinct contextual interpretations); cumulative challenge. Do not create a fictional independent passive paradigm where morphology is shared. A subsection is a sequence of short lessons, not one giant paradigm table. Each applicable voice subsection requires an NT contextual capstone. Mixed-form challenges also occur at section end.

Introduce verbs within each section incrementally, preferably 1–2 per lesson. Use familiar verbs for unfamiliar grammar and familiar grammar for unfamiliar verbs. New vocabulary appears in all already-taught applicable patterns after its introduction, not only in the new tense. A new lemma does not need an attested form in the section's new tense: pluperfect examples are sparse; use prior suitable verbs for new grammar and the new ten for cumulative practice. Do not manufacture forms to meet a quota.

### 3.2 Candidate vocabulary (content-authoring baseline)

This is a proposed 60-item roster, not a claim that each lemma has every paradigm or an exact-form NT example. Validate against pinned corpora and pedagogy; substitutions within a section are allowed before release only if documented and preserving 10 unique entries per section, relevant morphology and frequency. First ten already proposed in discussion. Prioritize dictionary-form attestations when selecting substitutes; maintain high-frequency coverage without sacrificing good teaching exemplars.

| Section | Ten candidate lemmas |
|---|---|
| S1 | πιστεύω, λύω, ἀκούω, γράφω, βλέπω, πέμπω, μένω, λαλέω, ἀγαπάω, εἰμί |
| S2 | ἔχω, θέλω, ποιέω, ζητέω, ἀκολουθέω, τηρέω, δοξάζω, καλέω, περιπατέω, διδάσκω |
| S3 | λέγω, ἔρχομαι, γίνομαι, λαμβάνω, ὁράω, δίδωμι, σώζω (canonical σῴζω if corpus uses it), κρίνω, ἐγείρω, ἀποστέλλω |
| S4 | γινώσκω, εὑρίσκω, βάλλω, ἐσθίω, πίνω, ἀποθνῄσκω, φέρω, ἄγω, ἀποκρίνομαι, ἀφίημι |
| S5 | οἶδα, ἵστημι, τίθημι, πληρόω, γεννάω, μαρτυρέω, δέχομαι, δοκέω, παραδίδωμι, ἀνοίγω |
| S6 | ἀναβαίνω, καταβαίνω, εἰσέρχομαι, ἐξέρχομαι, ἀπέρχομαι, προσέρχομαι, πορεύομαι, δύναμαι, προσεύχομαι, προσκυνέω |

The candidate οἶδα is perfect in morphology with present meaning and a defective paradigm; introduce and explain as such rather than pretending there is a normal first-person present form. Conventional middle headwords are legitimate. Canonical spelling and homograph identity come from the editorial lexicon mapping. Final vocabulary is a reviewed deliverable, not generated at runtime.

### 3.3 Lesson lifecycle

1. Short recall warm-up from unlocked concepts.
2. New lexical card(s) or one new morphological mechanism (never both at excessive cognitive load).
3. Worked example: identify components, reveal assembly/transformation in small steps, explain meaning.
4. Guided recognition/construction using a familiar example, with optional hints.
5. Independent practice using different taught verbs/forms; explicitly introduce a new rule before testing it.
6. Cumulative interleaved practice with eligible earlier tenses, lexical items and error patterns.
7. Summary and remediation; contextual NT capstone at the end of each voice subsection; section challenge at section end.

Target 8–14 scored items in ordinary sessions (~3–8 minutes, no timers); 12–18 in a section challenge. Each new concept gets an explanation and guided example, followed by at least two independent examples where the content permits it. Hints are always available; practice with hints does not count as independent mastery. Introductions and guided questions are unscored; do not penalize experimentation. Do not lock a learner indefinitely: a failed checkpoint gives a focused retry with parallel items. Earlier completed sections and review stay accessible. Show clear reasons for locked content; no payment/time gate.

Illustrative initial progression: introduce πιστεύω and λύω with active endings, practice six persons in small groups, then additional thematic verbs; explicitly teach contract patterns before λαλέω and ἀγαπάω forms are scored, and εἰμί as a special paradigm. Order individual lessons according to dependencies, not alphabetically. A first-person headword may be read on its card before its grammar is testable.

### 3.4 Lexical introduction card

Must show:
- Actual Greek dictionary lemma (including breaths/accents), English dictionary glosses and first-person rendering when applicable; short sense notes where needed. No mandatory transliteration in practice.
- NT and LXX counts, edition/corpus name accessible next to each count; counts are lemma occurrences across **all inflections and moods**, not distinct spellings, not root families.
- Authentic Greek NT passage (whole verse or explicitly marked contiguous excerpt), highlighted target token, English teaching translation of the same displayed excerpt, book/chapter/verse reference and attribution.
- Prefer exact headword in context, including conventional middle/perfect headwords; match canonical spelling with contextual acute/grave equivalence and case normalization, not a different person or tense. If none exists after querying all occurrences, use a verified closest form, visibly identify the difference, explain its morphology without testing unlearned grammar, and record a reviewed exception. Never fabricate a verse.
- A short worked morphology example tied to current/previously introduced grammar. Translation in English must match the contextual token rather than mechanically translate the dictionary gloss.

Example: λέγω, “to say/speak; I say,” Matthew 5:44 excerpt with λέγω highlighted; actual corpus punctuation and spelling control rendering. Do not hard-code example counts from online concordances.

### 3.5 Morphological teaching

Use reusable color + label conventions: augment/reduplication, stem, thematic vowel, tense/voice marker, personal ending. Color is supplementary, never the only cue. Show underlying pieces, intermediate transformations and exact accented surface (not necessarily concatenation). E.g. ἐ + γραφ + σ + α → ἐγραψα → ἔγραψα, with φ + σ → ψ explained as a fusion. An alternative defensible segmentation is allowed only if the editorial convention is documented and internally consistent. Do not label an ambiguous surface segment as independently encoding everything.

For irregulars, expose the actual alternate stem or whole-form exception; no pretending that arbitrary pieces concatenate to produce it. For λέγω → εἶπον, explain the suppletive aorist stem and teach applicable endings. Treat accent/breathing as part of the displayed word, distinguish underlying pieces from surface spelling, and don't require premature accent mastery.

*Added 2026-12-10, ADR 0014.* The step that explains a set of endings shows one model paradigm as a table under its prose: person and number, the subject pronouns, the pieces that follow the stem in the colours of the verb pieces, the form and its meaning. The singular step shows three forms; the plural step shows all six of the same verb with the plural marked as new. A contract verb is shown with its uncontracted pieces beside the contracted spelling; an irregular paradigm learned as whole words has no column of pieces. The column is headed "Ending" only when it holds nothing but personal endings, otherwise "Formation". The table holds only forms the lesson has taught, and every Greek string in it comes from the validated forms of the bundle: the build chooses the model, the server derives the table, the frontend spells nothing.

## 4. Exercise contract

| Kind | Prompt and response | Evidence |
|---|---|---|
| lexical_choice | Greek headword → English gloss OR English → headword, 4 options | lemma meaning |
| greek_to_english | Given inflected Greek form and context when needed, choose English meaning | lexical + dimensions tested |
| english_to_greek | Given English meaning and sufficient context/aspect specification, select correct Greek construction from 4 forms | form recognition and differential features |
| assemble | Choose labeled pieces in order, then reveal transformations and completed word | individual pieces/rules |
| decompose | Identify or label pieces/transformations in a displayed form | tested morphology |
| stem_choice | Select specific stem or underlying component identified by prompt | stem association |
| ending_choice | Choose ending appropriate to person/number within specified paradigm | ending |
| grammar_choice | Identify tense/voice/person/number from form with enough context | selected attributes |
| transform | Change one requested feature and choose or type result | target feature + rule |
| conjugate | Supply form by Greek keyboard/text entry, or progressively less scaffolded assembly | production |
| parse | Identify lemma, tense, voice, person, number; mood fixed indicative (visible) | each actually tested field |
| nt_parse | Highlight a real token in a Greek passage; parse it in context, reveal English translation after submission | context-specific analysis |

Exercises use an authored item or a generated template over reviewed form records, with concept requirements, stable IDs, source references, answer spec and explanatory feedback. No template may invent Greek forms or scripture. Option count is normally four; if fewer than three safe distractors exist, use a different exercise type or curated item, not absurd fillers. Distractors contrast one meaningful misconception at a time when possible (e.g. tense, person, missing augment, wrong stem). Every option has a diagnostic mapping; ensure no duplicate visible options after normalization and no alternative correct answer. English prompts must disambiguate aspect/voice where English alone doesn't, e.g. indicate simple past narrative/aorist where appropriate; accept all legitimately valid options or reject the item in validation. No one-to-one mapping of English tense to Greek tense.

For typing, normalize NFC, Unicode case, ordinary/final sigma, trim spacing, compare accent-aware first and then accent-insensitive per item. Accent/breathing-only differences are accepted with corrective feedback in MVP unless the item explicitly teaches them, or (*revised 2026-12-09, ADR 0011*) unless the text is accented like another real form of the same verb, which is then that form (μενεῖ typed for μένει is the future, not a slip); an accepted spelling always takes precedence over such a conflict, and text with no accent is given the benefit of the doubt; iota subscript, lexical letters, meaningful differences and elision are not silently discarded. Use explicit aliases (movable nu, contextual grave/acute, variant spelling) validated per form. Preserve canonical Greek for display. A built-in Greek keyboard with letters, final sigma, accents/breathings and delete is available alongside the device keyboard and paste; no mandatory input-method installation. Accept only allowed answer types/lengths server-side. Shared middle/passive forms accept shared label or all contextually defensible analyses as configured; never require impossible disambiguation in isolation. (*Revised 2026-12-09, ADR 0011*: a parse names the form and never grades the reading; which of the two a shared form means in a verse is a separate question, asked only where the verse has an explicit editorial reading with its reason, never from the corpus tag alone, and never where the reading is recorded as open to both.)

### Item eligibility and feedback

Each item declares prerequisite concept IDs, introduced lemma IDs and form IDs; its prompt/choices require only unlocked knowledge (an incorrect option can be a misconception of already-taught rules). Context text can contain other forms, with gloss/support when needed, but only target tokens are tested. Feedback states correct answer, why, component breakdown, and why selected alternative is wrong. For parse, report each dimension separately; a single wrong field must not erase evidence about other fields. Choice selection alone is weaker evidence than unaided production. Use no runtime model inference.

## 5. Corpus and content pipeline

### 5.1 Source selection and reproducibility

Default NT: SBL Greek New Testament (SBLGNT; CC BY 4.0 per current official license) with MACULA Greek SBLGNT word-level TSV morphology (CC BY 4.0 for specified morphology; inspect full upstream license and exclude extra restricted annotations). MACULA upstream describes an edition including the pericope adulterae; pin explicit edition/snapshot, token inclusion policy and record differences. Use a single consistent snapshot for counts, verses and contextual parses. If source alignment is not adequate, documented alternative is MorphGNT SBLGNT (morphology CC BY-SA 3.0; derivative data kept separately licensed and attributed). Never mix edition counts with another text without labeling it.

Default LXX: OpenScriptorium/lxx-morph, Rahlfs 1935 digital text (data CC BY 4.0; verify license, book coverage, variant/duplicate passages, provenance and confidence). This is a relatively new dataset using automated/disambiguated morphology plus corrections; label counts as edition/data-snapshot based, review selected lemma mappings and suspicious counts; do not assert perfect accuracy. Count each token once in explicitly listed books/variants; document policy for alternative Daniel/Judges versions, additions and titles. No LXX passage rendering required. Do not silently substitute restricted CATSS/LXXM data.

English NT excerpts: original, short, editorially reviewed literal teaching translations aligned to the selected Greek excerpt. Mark “Teaching translation”; do not copy a modern copyrighted Bible translation. Corpus attribution, modifications, version/checksum, license links and methods on Sources page and in bundle manifest; retain license notices in distribution. Verify redistributability of all incorporated fields before release.

Sources (verify pinned revision/license during implementation):
- https://sblgnt.com/license/
- https://github.com/Clear-Bible/macula-greek (README, LICENSE.md, SBLGNT/TSV)
- https://github.com/OpenScriptorium/lxx-morph (README, license and JSONL word data)
- https://openscriptorium.org/posts/free-lxx-morphology
- https://github.com/morphgnt/sblgnt (fallback only)

### 5.2 Authoring/build process

1. Download source revisions in an explicit one-time import command, not production serving. Record URL, commit/tag, SHA-256, license, edition, canonical book/variant policy and upstream parser version.
2. Parse upstream formats into normalized tokens with stable corpus-token IDs, ordered reference/position, Greek surface, preserved punctuation and analysis. Map source tags and canonical lemma identities (including alternate orthography/suppletive forms); explicit mappings for homographs; no prefix/root-family merging. Audit unmapped tags and selected lemma mappings. Missing counts are errors, not zero. Zero requires a successful complete query.
3. Count all eligible lexical tokens per selected lemma including non-indicatives; compare counts with independent grouping/query and spot-check against concordances within edition. Flag ambiguity, low-confidence LXX tags and mapping changes. Generate lexical candidate report including exact-headword occurrences and all eligible indicative attestations.
4. Build reviewed form inventory from NT attested forms plus necessary pedagogical paradigms sourced from a checked grammar/lexicon. Mark provenance and distinguish attested vs validated unattested. Do not confuse non-attestation with impossibility. A specific text token has a source analysis; a surface string may have many legitimate analyses.
5. Authors fill introductions, translations, morphology explanations, dependency graph, worked examples, capstone passages and targeted items. Review language content separately from automated validity; no fabricated “reviewed” flags. Maintain review findings and sources. Where no exact headword occurrence exists, require a recorded negative query and reviewed exception. Where no relevant NT capstone exists for a planned skill, adjust lesson design rather than fabricate context.
6. Compile deterministic content bundle, validate references, counts, IDs, prerequisite order, item ambiguity, coverage, licensing and review status; produce machine-readable audit report. Build freezes bundle with a content version and hash. Production uses local immutable bundle (embed or image asset) with no network to corpora.

The implementation may contain a small verified development fixture while importing and authoring full data. It MUST NOT masquerade as a completed release. Full 60-verb corpus-backed reviewed content is a launch gate; if specialist review is unavailable, honestly label candidate content and prevent production release.

## 6. Content model

Keep static JSON files in version control, not hand-edited production tables. Use Go typed structs, strict decoding (reject unknown fields) and JSON schema or equivalent validator. Stable opaque IDs separate identity from spelling. Suggested layout (adapt to Gombit scaffold):
- content/manifest.json, concepts.json, lexemes.json, forms.json, passages.json
- content/sections/s01..s06.json, templates.json, authored-items.json
- content/sources.lock.json, ATTRIBUTION.md, editorial-review.json
- cmd/content-import, cmd/content-validate; generated bundle or deterministic build artifact.

Entities:
- CorpusManifest: id, edition, pinnedRevision, checksum, license, attribution, inclusionPolicy, mappingVersion.
- Lexeme: id, Greek lemma, variants, semantic glosses (IDs), firstPersonGloss, morphologyClass, frequencyNT/LXX {sourceId,count}, principalParts [{kind,surface,stem,status,source}], introPassageId, targetTokenId, exceptionReason?, orientationConceptIds, introducedSection. Principal parts may be absent; no invented placeholders.
- Form: id, lexemeId, surface, aliases, features {tense, mood, voice, person, number}, applicability, provenance {kind, source, reference}, decompositionId?, conceptIds. Shared morphology can be represented by separate analyses with same surface and a common decomposition; distinguish contextual voice from morphological label. Multiple forms per cell allowed. A paradigm is one unit even when its forms differ in voice (*revised 2026-12-09, ADR 0010*: the imperfect of εἰμί is one paradigm in which ἤμην and ἤμεθα are middle and the rest active; such a form carries its own voice, may be practised as a word before its voice is taught, and is parsed by voice only afterwards). Attestation and annotation are kept apart: a form is attested if its spelling occurs in the text for that verb, tense, person and number; where the corpus's voice tag differs from the course's classification the difference is declared per spelling with a reason, the corpus is left unchanged, and nothing is absorbed silently. A defective verb gets no paradigm the text does not have (εἰμί: present, imperfect and future only). Only finite indicative forms eligible for practice. Unattested teaching forms require a reference and reviewer.
- Decomposition: id, ordered underlying blocks [{id, kind, text, conceptId}], ordered steps [{input, output, explanation, ruleId?}], surface, explanation, alternate segmentation note?; supports whole-form/irregular and fused pieces, not blindly concatenated.
- Concept: id, type (lexical, tense, voice, person/number, stem, rule, discrimination, context), title, prereqs, teaching explanation, example IDs, reviewEligible.
- Passage: id, corpusId, reference, exact ordered tokens [{id,surface,separatorAfter,formId?/analysis?}], display excerpt bounds, target token IDs, reviewed English translation, credits. Token-based highlight, not substring replace.
- Section: id, order, tense, ten introLexemeIds, subsectionIds, challenge blueprint.
- Lesson/subsection: id, parent, position, unlock requirements, steps (intro/explain/guided/practice/capstone), teachesConceptIds, requiredOutcome, item pool refs. Voice subsections combined only where justified by shared morphology.
- ItemTemplate/AuthoredItem: id, kind, prerequisites, eligible form/passage/lexeme refs, prompt, response schema, scoring/accepted set, distractor diagnostics, explanation/decomposition references, evidence targets, difficulty/scaffold.

Example (illustrative, not imported corpus data):
```json
{
  "id": "grapho-aor-act-ind-1sg",
  "lexemeId": "grapho",
  "surface": "ἔγραψα",
  "features": {"tense":"aorist","mood":"indicative","voice":"active","person":1,"number":"singular"},
  "decompositionId": "grapho-aorist-active-1sg",
  "conceptIds": ["augment","labial-sigma-fusion","aorist-active-1sg"]
}
```
A full source-backed record must also include provenance and applicability. A parsing question in context binds a specific token+analysis, not a surface-only global lookup. Use explicit gap statuses (unknown, unattested, inapplicable, disputed) in editorial audit; no gaps silently converted to forms.

## 7. Adaptive review and progression

Keep mastery explainable and inexpensive. FSRS can be considered later; don't build it now. Review units are concrete knowledge targets, not all 6,480 theoretical verb cells. Track, each independently (§7.4): verb vocabulary and verb-specific stems; tense; voice; person and number; each kind of morphological piece (preverb, augment, reduplication, stem, tense marker, connecting (thematic) vowel, personal ending); the grammatical cell/pattern (e.g. aorist active 1pl); and each sound-change rule. Stable target IDs are versioned content references. Only actual question-tested concepts receive evidence; merely appearing in a distractor or passage is not evidence.

### 7.1 Scheduler v1

Per user/target: stage 0–5, due_at, last_review_at, independent_correct, independent_wrong, last_result, lapse_count. Dates UTC; user timezone only for presentation and streak dates. Intervals by stage [0,1,3,7,14,30] days. At first eligible exposure a target is stage 0 due now. For first response per target per session:
- Incorrect: stage=max(0,stage−1); due now; lapse++ and wrong++ if independent; schedule guided remediation.
- Correct with hint / after correction: do not increase; if stage 0 due now; otherwise keep existing due time; no independent correct increment.
- Correct independently: increment independent_correct; increase stage by one (max 5) only if due or stage 0; due_at=now+interval for resulting stage. Early rehearsal records evidence without postponing existing due dates.
- If multiple items target same skill within this session, a subsequent independent failure may reduce stage once and make it due; no repeated stage inflation. Keep all attempts immutable. A target is weak when stage≤1 after testing, or a recent independent miss occurred and not yet repaired by independent due review; due targets sorted by due_at, recent lapse and stable ID. Unintroduced targets cannot enter review.
- Guided remedial retry after a miss appears later in session, not immediately as the identical question; it does not inflate XP or erase original miss. Delayed due sessions remeasure retention.

Apply per-field evidence for parsing; a multiple-choice wrong alternative maps to a specific confusion only if supported by that choice. Do not downgrade unrelated skills based on a blanket wrong answer. For production vs choice, use separate target modes where needed or require production evidence for construction mastery. Store evidence and schedule in same transaction as answer; retries never double count.

### 7.2 Session composition

Server generates a deterministic plan from content version, eligible pool, session type, target set and random seed. For ordinary 12-question lesson target approximately 6 current concepts, 3 prior grammar with current/previous vocab, 2 due/weak earlier targets, 1 integration item. First lesson redistributes unavailable prior/due slots to taught current material. For review default 12 items prioritize due/weak eligible targets (~8), remaining mixed reinforcement; filters by tense or verb optional (intersect with unlocked material). A dimension the learner is struggling with (a kind of piece, a person and number, a tense or a voice whose last unaided answer was a miss) is practised first, on at least two different verbs, inside the same review and within its due share; a lesson's warm-up slot does the same. It never becomes a separate session, path or gate. If no due targets, offer a clearly labeled optional practice session. No repeats of the same surface+prompt within a session except configured remediation with feedback; vary lemma and person. If pool insufficient, shorten transparently or fail content validation rather than duplicate meaningless questions. The lesson that closes each voice subsection (“Reading … in the New Testament”) is read entirely in the New Testament (revised 2026-12-08, ADR 0009): every scored item shows an authentic verse with one taught verb highlighted, no verse twice in a session; items alternate between one feature of the verb in context (person and number, tense, voice) and a full contextual parse, and the session ends with a parse. A missed verse item is retried on a different verse. In other lessons with a contextual capstone (section challenges) it is the last planned item.

*Revised 2026-12-11, ADR 0013.* A lesson's session has a grammatical scope of its own, apart from what the learner has acquired: forms taught by the lesson's place in the course that belong to its own tense, to a comparison it declares, to the verbs it introduces or to the concepts it teaches (a reading lesson or challenge: its focus). Every question, wrong choice, transformation, verse and retry is generated from that scope alone; the prior-grammar and due/weak slots are filled from it, and a target it cannot serve gives its place to in-scope material. Spaced repetition of other tenses belongs to Review sessions only. A lesson revisited later is the session it was. The names of tenses and voices already taught stay available as choices, and every analysis of an ambiguous spelling stays accepted. Section challenges keep to their tense; the course challenge alone is cumulative.

*Revised 2026-12-28, ADR 0017.* The focus is the only declaration of a regular lesson's paradigms: a concept the lesson teaches brings in the forms that carry it inside the focus, never a paradigm of its own. A lesson about particular verbs (it introduces verbs, or teaches nothing but the stems of particular verbs) asks about those verbs and about the forms that carry what it teaches, and about no other verb: it has no warm-up on earlier verbs (§3.3 step 1), and its places go to the lesson's own material. A lesson about a mechanism (a pattern, a rule, a tense, a voice) keeps every verb taught so far in its tense, as examples. Session composition is otherwise unchanged.

*Revised 2026-12-29, ADR 0018.* Which of the two a regular lesson is, the curriculum declares and nothing infers: its own verbs, or every verb taught by its place. A lesson that introduces a verb may declare the second.

*Revised 2026-12-17, ADR 0015.* About a quarter of a review or practice session (three of twelve) is asked about a verb in an authentic verse from the passage pools: every other question planned for a due tense, voice, person and number or cell, then reinforcement questions, each swapped for a verse question only when the verse shows every due target the question alone showed. It is a goal, never at the cost of a due target, the session's length or its filter. At least one is a full parse. A verse never stands for a verb's meaning. Verses the learner has not met lately come first, varied by tense and voice, verb, and person and number; no verse twice.

*Revised 2026-12-10, ADR 0012.* Verse questions (reading lessons, the verse questions of review, the last question of a section challenge) draw on passage pools: every passage with one highlighted studied verb, by verb, tense and morphological voice, at most twenty distinct verses a pool. A session samples them by its seed: no verse twice (by canonical reference), the verb shown least in the session next, the verse the learner met longest ago first, a person and number not yet shown. Reading lessons no longer force their fixed passages in; half a session is on the lesson's own paradigm. Contextual questions keep the rate they had. A challenge keeps exactly one verse question, its last. Regular lessons, session lengths, exercise kinds, mastery and the 70% gate are unchanged, and no verse has a mastery target.

### 7.3 Unlock criteria

*Revised 2026-12-08 (ADR 0007). The first version required 80% and an unaided success in every exercise category.*

One gate: a lesson is passed, and the next unlocks, when **70% or more** of independent first-attempt scored items are correct (parse: the item is correct iff every field is). Nothing else blocks: not a category of exercise, not a particular verb or concept, not the contextual capstone, not any mastery dimension of §7.4. What had no unaided correct answer is shown as "coming back in your review" and left to the scheduler. Outcomes by accuracy without help: 90–100% excellent, 70–89% passed, 50–69% needs practice, below 50% needs reinforcement. A session below 70% gets a recommendation and may be retried at once with fresh questions. Higher accuracy earns extra XP and never access. A section challenge uses the same rule. Delayed review stage ≥3 is labeled retained, not required to unlock. Never claim mastery from XP. An unlocked lesson is never locked again, whatever happens to mastery later.

### 7.4 Mastery dimensions and evidence

*Added 2026-12-08 (ADR 0008).* The aim is granular assessment without fragmented learning: the engine diagnoses precisely where a learner struggles; the learner still sees one path, one kind of review and one pass rule.

All dimensions are targets in the one scheduler of §7.1 (same `review_targets` and `target_evidence` tables, same stages and intervals):

| Target id | Dimension |
| --- | --- |
| `lex:<verb>` | verb vocabulary: the meaning of a verb, and recognising it by its stem |
| `stem:<verb>.<stem>` | one verb-specific stem (λαβ- of λαμβάνω) |
| `tense:<tense>` | recognising or producing a tense |
| `voice:<voice>` | recognising or producing a voice |
| `pn:<1sg…3pl>` | person and number, in any tense and voice |
| `piece:<kind>` | one kind of morphological piece, on any verb: `preverb`, `augment`, `reduplication`, `stem` (finding the stem in a form), `tense` (tense marker), `vowel` (connecting/thematic vowel), `ending` (personal ending) |
| `cell:<tense>.<voice>.<pn>` | one ending-set cell |
| `rule:*`, `irr:*` | one sound-change rule or irregular paradigm |
| `ctx:voice` | reading a shared middle/passive form in a verse: middle or passive in meaning there (ADR 0011) |

An exercise contributes to every dimension it is real evidence about, and to no other. One mistake is charged to what was wrong, never to every dimension of the form:

- **Parse:** each field is graded separately (verb, tense, voice, person and number). The cell is credited only when tense, voice, person and number are all right, and missed otherwise; the verb is not part of the cell. A question that asks person and number alone is no evidence about the cell (*revised 2026-12-09, ADR 0011*).
- **Reading a shared form in its verse:** evidence about `ctx:voice` only. A contextual mistake is never charged to voice, cell, tense or verb, and a parse is never evidence about interpretation.
- **Building a form from pieces:** each kind of piece is graded on its own pieces. A piece counts as placed when it belongs to the longest run of the response that keeps the right order. The cell is graded on the connecting vowel and ending; a stem or augment/reduplication rule on the pieces that show it.
- **Choosing among real forms** (meaning, form, ending, transformation): a dimension is tested only if some offered choice differs from the answer in it. A right answer credits those dimensions; a wrong choice is charged only to the dimensions in which that choice differs. Choosing another form of the same verb never counts against the verb.
- **Typing a form:** a right answer credits verb, tense, voice, person and number, cell and rules. A wrong answer is charged to the cell; to tense, voice or person and number only when what was typed is another real form that differs there; never to the verb.
- **Naming a highlighted piece:** evidence about that kind of piece only.
- **Rules and verb-specific stems** are credited by producing the form; a miss that cannot be attributed to them records nothing.

Only introduced material is assessed: items are generated from forms the learner has been taught, so a target for a piece, tense, voice or person exists only once a taught form carries it. A missed question comes back later in the session as a parallel question on the dimension that was wrong, on another form.

The learner-facing surface does not grow: these targets appear by plain names ("The augment", "Person and number: 2nd person plural") in the existing review list, and nowhere as a separate track.

## 8. Gamification and UX

Original visual identity (not a copy of Duolingo); calm, playful Greek-inspired visual language; simple consistent typography including Greek glyphs; mobile-first and accessible. Six-section path with subsection/lesson statuses locked/available/in-progress/completed; progress indicates 0–60 unique introductions and section mastery separately. Single-question focus, option cards, clear progress bar, tap-to-assemble blocks and accessible keyboard/button reorder alternative, feedback panel, continue, end summary, review CTA. No time pressure, punitive hearts, ads, fake scarcity or compulsory streak mechanics. No externally visible rankings.
- XP: 10 per independently correct first scored response in a study/review session; 3 for a completed guided/incorrect item only if it is a distinct scored item (not retry); 20 once per passed lesson; no XP for re-submission/refresh/hints-only walkthrough/identical remedial item. XP never gates progression. Award by unique ledger event in same transaction.
- Streak: day counts if learner completes one eligible lesson/review session with at least one independent scored response; one credit per local day; store IANA timezone selected/detected with user confirmation and allow changes prospectively (no historical recalculation). Current streak derived from credited dates (today or yesterday qualifies), reset if gap; longest streak computed. Daily goal default one session, optional user preference 1–3. No notification service.
- Achievements: first lesson, first review, section completion, all six complete, 7-day streak; derived/granted idempotently.

Routes/screens:
- / landing and sign in; /auth/check-email, /auth/confirm (neutral states)
- /learn path; /learn/lesson/:id intro/lesson; /session/:id resumable exercise player
- /review recommended review and verb/tense filters; /progress learned/weak/retained breakdown
- /verbs unlocked cards and form lookup restricted to taught concepts; /settings timezone, preferences, logout/account removal; /sources attribution and methods.
- Empty/loading/error/retry/locked states across routes. Layout 320px+; no horizontal overflow except optional scrollable tables; Greek legibility, WCAG AA contrast, focus, ARIA feedback, no color-only distinctions, reduced motion. Provide accessible labels in English and lang="grc" for Greek. Never display correct option in initial question payload or DOM.

## 9. Application architecture

Single Gombit web app, React/TS frontend and Go backend serving same-origin built assets/API. Use framework's actual router, Huma/OpenAPI client generation, GORM and versioned migration conventions where present; do not create a parallel framework or hand-maintained client. Inspect pinned release/docs; if an absent capability requires extension, isolate thin adapter and document. No runtime network needed for learning content. Server authoritative for scoring, selection, unlocking, XP and review; frontend renders question + local ephemeral selection. DB persistence for resume and multiple devices. Production app stateless except Postgres. Static content read-only in app image. One process group; choose one Fly region near expected users and database (verify actual availability).

Modules: auth, content/catalog/import/validation, curriculum, exercises (generation/grading), learning/session orchestration, mastery/review, gamification, HTTP/API, frontend. Avoid generic plugin engines or unnecessary repository interfaces; use clear Go package boundaries, dependency injection for clock/random/email for tests. Content service indexes immutable bundle once at startup. Record decision deviations in docs/adr/ with rationale.

## 10. Persistence contract (logical schema)

Use Gombit migrations and Postgres constraints. UUID user/session/item attempt IDs; text immutable content IDs; timestamptz UTC; all per-user lookups scoped by authenticated user. Index FKs and due queries. Explicit timestamps; migrations checked into repo. Static corpus remains outside DB.

| Table | Important columns and constraints |
|---|---|
| users | id PK, email_normalized unique, email_display, created_at, timezone, daily_goal |
| magic_links | id PK, email_normalized, token_hash unique, created_at, expires_at, consumed_at nullable; email/time index |
| auth_sessions | id PK, user_id FK, token_hash unique, created_at, expires_at, last_seen_at, revoked_at; use equivalent framework tables if compliant |
| auth_rate_limits | bucket hash + window PK, count/expiry; DB atomic counters |
| lesson_progress | user_id + lesson_id + content_version PK, status, seen_steps, started_at, completed_at, best_score; no unauthorized transitions |
| user_lexemes | user_id + lexeme_id PK, introduced_at, content_version |
| user_concepts | user_id + concept_id PK, introduced_at, content_version |
| learning_sessions | id PK, user_id, kind, lesson_id nullable, content_version, seed, status, current_position, created_at, completed_at, checkpoint_result; one resumable active session per user (or explicit abandon) |
| session_items | id PK, session_id FK, position unique per session, item/template ID, immutable server-side prompt/options/accepted answers/evidence snapshot JSONB, state, selection metadata |
| attempts | id PK, session_item_id FK, user_id, idempotency_key, response_hash, answer JSONB, result JSONB, hint_used, first_attempt, created_at; unique (user_id,idempotency_key), unique final response per session item; remediation is separate item |
| review_targets | user_id + target_id PK, stage check 0–5, due_at, last_review_at, last_result, independent_correct/wrong, lapse_count, content_version; index (user_id,due_at) |
| target_evidence | attempt_id + target_id PK, outcome, hinted, independent; FK, immutable; derive per-session stage-change guard |
| xp_events | user_id + event_key PK, amount, created_at, source |
| activity_days | user_id + local_date PK, timezone_at_credit, credited_at, session_count |
| achievements | user_id + achievement_id PK, earned_at |

For evidence targeting/grading, no reliance on client feature classification. Learning state updates in transactions: lock session row, validate ownership/status/position, idempotency check (same key different payload 409), grade server snapshot, append attempt/evidence, update review/XP and persist feedback atomically. The separate continue transaction advances position and, on final item, finalizes checkpoint/progression/achievement/activity atomically. Consistent locking order for concurrent requests; duplicate tabs receive existing authoritative state or 409. A feedback answer is saved so reload resumes feedback until continue. If active session uses old content, persist snapshots; retain relevant bundle or mark session stale and offer restart without losing attempts; content ID changes require mapping/migration, never quietly reset mastery. Store only required learner data; account deletion cascades all personal rows (or explicit transaction), revoke auth sessions. Document backup expiry.

## 11. HTTP API (logical contract)

Prefix /api/v1, JSON, generated typed client from Gombit/OpenAPI, cookie auth. Define exact DTOs with request/response schemas and errors. Standard error body {code,message,requestId}; codes 400 malformed, 401 unauthenticated, 403 not allowed, 404 absent/foreign resource, 409 stale/locked/conflict, 422 invalid response format, 429 throttled, 503 transient. Never log or leak answer keys before submission.

| Method | Path | Purpose |
|---|---|---|
| POST | /auth/link | email; always generic accepted response (rate limit without account enumeration) |
| POST | /auth/confirm | magic token (consumption); set auth cookie |
| POST | /auth/logout | revoke session |
| GET | /me | user and summary |
| PATCH | /me | timezone, daily goal, allowed settings |
| DELETE | /me | confirmed account deletion, revoke sessions |
| GET | /curriculum | sections/subsections/lesson statuses, counts |
| GET | /lessons/:id | unlocked outlines + current educational step (no protected keys) |
| POST | /lessons/:id/steps/:stepId/complete | mark eligible intro/explanation as viewed, idempotent |
| GET | /verbs | unlocked lexical cards; filter/paginate |
| GET | /verbs/:id | card/learned forms only |
| POST | /sessions | {kind,lessonId?,filters?}, create/resume eligible plan |
| GET | /sessions/:id | state, current safe question or feedback, progress |
| POST | /sessions/:id/items/:itemId/hint | reveal authorized scaffold; persist hint status |
| POST | /sessions/:id/items/:itemId/answer | {response,idempotencyKey}; return grade and feedback |
| POST | /sessions/:id/items/:itemId/continue | acknowledge feedback, advance/finalize atomically |
| POST | /sessions/:id/abandon | explicit abandon, keep completed attempts |
| GET | /review | due/weak targets, filters, counts |
| GET | /progress | mastery, streak, XP, achievements |
| GET | /sources | edition/attribution/method metadata |
| GET | /healthz, /readyz | process & DB/content readiness; no sensitive metadata |

Answer and continue semantics: grade saves feedback and evidence; continue advances current_position/finalizes only after grade exists. Repeated answer returns same feedback, not extra XP. Repeated continue returns existing resulting state; old position cannot skip next item. Clients do not receive future answers, option diagnostics or accepted sets; send randomized opaque option IDs, prompts, Greek token highlights, visible piece options, response constraints, progress. Post-answer includes accepted rendering, explanation, per-field results and updated progress. Guided steps can display known example answer; only scored unseen items hide answers. Public auth endpoint and sources/health as appropriate; all user endpoints require auth, guard access to targets and content prerequisites. Use same-origin request policy.

## 12. Authentication and abuse protection

Passwordless email link, self-service user creation on first **successful** confirmation. Prefer Gombit built-in secure session feature if it satisfies these requirements; inspect real API. Otherwise implement a minimal DB-backed session adapter; no JWT in localStorage, no passwords/social auth.

1. POST request: validate normalized email, rate limit by email and trusted client IP (e.g. 3/15 min per email, 10/15 min IP, configurable); generic neutral response. Create 256-bit cryptographically random opaque token, store SHA-256 hash only, expiry 15 minutes, single use. New request may invalidate prior unused links, with clear “use newest link” text. Send using Resend HTTPS API, verified sender. Failures log safe status and allow retry; no token/email in logs. Do not send real email in tests.
2. Link uses configured HTTPS public origin (never Host header); prefer fragment token /auth/confirm#token=... so server logs/referrers do not see it. Confirmation page removes fragment from history promptly; token only in JS memory; explicit user Continue POST consumes it, so GET/link scanners do not consume. No analytics or third-party scripts on auth pages; Referrer-Policy no-referrer and no-store. Email click tracking disabled. If fragment incompatibility is demonstrated, reviewed query alternative with redaction and same GET/POST separation. Cross-device sign-in supported.
3. Atomically validate unconsumed token and expiry, consume, upsert verified user by normalized email, mint fresh opaque hashed session token. Set __Host- session cookie (Secure, HttpOnly, SameSite=Lax, Path=/, no Domain); development-only localhost exception. Default absolute expiry 30 days, idle 7 days; revoke on logout, no token in JSON. Server expiry enforced. Auth endpoints have body limits and rate limits, request origin validation.
4. Enforce CSRF for state-changing cookie-authenticated requests via framework-supported CSRF protection or strict Origin check plus CSRF token (document and test). Set security headers including CSP, frame-ancestors, nosniff, HSTS in production. Validate allowed origin/forwarded headers from trusted Fly proxy only; generic errors. HTML/render Greek and translations as text, no uncontrolled HTML. Secrets in environment; never commit them. Enforce ownership for all IDs; logs redact PII, tokens, answers and query strings. Add rate limits for answer/session creation. Account deletion requires confirmation and recent authentication (fresh magic link if needed); revoke/delete atomically.

Sources: https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html and https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html; https://resend.com/go. Treat this as a baseline, not proof of security.

## 13. Deployment and operations

- Pin Gombit/Go/Node/package-manager versions and lockfiles; use Gombit generator and existing repo conventions. Official guide https://gombit.dev/guide and https://github.com/gombit-dev/gombit. Record actual inspected API/version in README.
- Local: Postgres via compose (or framework dev setup), fake email sink displaying development link only locally, deterministic fixture and content commands; provide .env.example without secrets; one documented setup command and separate content-import/validate/build/test commands.
- Multi-stage Dockerfile builds frontend then Go binary with assets/content; non-root runtime, minimal image, health checks, no corpus network access. fly.toml parameterized app/region, force HTTPS, internal port, health checks, release migration command (actual framework command), deployable stateless server. Fly Managed Postgres attached with pooled runtime connection and direct migration connection if required by driver/migration tools. One region/app instance initially; one warm instance preferred if cost acceptable. No data stored on app volumes. Set connection pool/timeouts and graceful shutdown. Verify availability and cost rather than assume free tier.
- Env: APP_ENV, APP_ORIGIN, PORT, DATABASE_URL, MIGRATION_DATABASE_URL (if needed), RESEND_API_KEY, MAIL_FROM, CONTENT_VERSION/expected hash, LOG_LEVEL, auth config; fail securely if missing in production. Test env separate. Resend sender domain DNS SPF/DKIM, DMARC policy, disabled click tracking. Cloudflare domain registrar/DNS; initially DNS-only records per Fly certificate instructions, HTTPS verified; optional proxy later with Full (strict), no caching of auth/private API.
- CI: Go fmt/vet/test/race where appropriate, frontend typecheck/lint/test/build, generated API drift check, deterministic content validation, Docker build, migration test on empty and previous schema, Playwright flows. Production deploy only after content validation and editorial review gates. No provisioning/purchase/deploy without owner authorization and resources; deliver commands/runbook; staging smoke tests before production release.
- Backup/restore: Fly managed backups verify configuration and documented restore drill; migration roll-forward, compatible schema changes (expand/contract) and previous image rollback plan retaining matching content version; document destructive migrations separately. Keep dependency/corpus update PRs explicit.
- Structured logs with request ID, route, timing, error code, no PII; counters for auth attempts/failures, session completion, item error rates, scheduler backlog, latency and application errors; simple Fly logs/metrics initially. Track aggregate item quality (unusual incorrect rates) without unnecessary analytics. Readiness verifies DB and content; liveness no DB dependency. Health endpoints expose no internals.
- Runbook references: https://fly.io/web-app-with-postgres/ ; https://fly.io/docs/networking/custom-domain/ ; https://fly.io/docs/flyctl/mpg/ ; https://resend.com/go.

## 14. Testing and acceptance criteria

Automated:
- Content validator: exactly 6 sections/60 canonical unique lemmas/10 new each; all IDs unique and referenced; acyclic concept/lesson prerequisites; introduction precedes tested use; each voice subsection ends in contextual capstone; no non-indicative tested items; all targets match source text; counts computed against complete specified corpus; exact dictionary-form intro or justified exception; no missing translations; source/parse disagreements flagged; normalized answer uniqueness, accepted forms, distractor confounds; valid Greek NFC and decomposition transforms display correct output; sources, licenses and review states. Every concept required by checkpoint has eligible independent items and alternate retry items. All six sections feasible despite unattested/defective cells. Validate all generated item combinations for this finite corpus or bounded deterministic exhaustive templates.
- Unit: normalization (acute/grave, final sigma, iota subscript, spacing, breathings, NFC/NFD), alternative forms, shared middle/passive, English ambiguity, scoring, hints, partial parse evidence, diagnostic feedback, due stage/lapses/early review/clock boundaries, XP, timezone/DST/streak, selection reproducibility, prerequisites.
- Integration with Postgres: migrations, concurrent same-answer submissions, stale item, replay with different body, unauthorized session access, persistence/resume, dual tabs, content version mismatch, transaction rollback; email token expiry/single-use/GET scanner non-consumption/CSRF/rate limits; account deletion; API hides keys; no unlock ahead.
- E2E: local email sign-in -> present introduction -> worked LEGO example -> both translation directions -> practice error feedback -> contextual capstone -> fail then retry/pass -> later section unlocked -> refresh/re-login resume -> adaptive review due/weak and filters -> XP/streak -> logout. Repeat through all six sections via test fixture/time-travel to validate actual release bundle flow; include mobile viewport, keyboard-only and accessibility smoke. Use fake clock to simulate days and prove delayed recall schedule.
- Manual content QA: qualified Koine reader/reviewer checks every shipped explanation/form/translation, ambiguity, progression and capstones; retain actual reviewer/status and corrections. Automated schema passing does not prove Greek accuracy.

Definition of done (MVP release):
- Full corpus-backed, reviewed six-section content with 60 introductions, all required counts and NT samples, all exercise types, all subsection capstones and checkpoint pools. No placeholder data, mock-only UI, fabricated statistics or unsupported forms. Source and editorial reports present.
- Core user flows, security, schedule, resume, mobile accessibility and idempotency demonstrated; all automated checks pass.
- Production-ready application, migrations, generated typed client, Docker image, Fly config, deployment and recovery guide, email and privacy/settings workflows. Actual live launch requires credentials, owned domain and approval; cannot claim deployment if not performed.
- README documents local start, content authoring/validation, tests, source attribution and known limitations. Explicit remaining blockers if any. First-ten vertical slice is development milestone, not MVP release.

## 15. Implementation sequencing

P0 — inspect repo and Gombit; pin stack; scaffold app, CI, Postgres, content contracts; acquire sources, record legal/edition/mapping decisions, create import/validation and real fixture.
P1 — first section vertical slice: lexical cards, explanations, construction, all relevant exercise kinds, authenticated session flow, scoring, feedback, capstone and progression. Validate actual learners' interaction before designing all content. Do not add broad features.
P2 — adaptive review, evidence, scheduler, progress, gamification, resilience, accessibility, auth hardening; complete all shared UI/API.
P3 — author S2–S6, iterate corpus and review, ensure exactly 60; complete capstones, alternate items, source audit. No need for universal conjugator.
P4 — full automated and manual QA, deployment files, staging smoke, operational documentation, release checklist and blockers. Finish all authorized implementation steps; only external review/provisioning/credentials can block verified release.

Use small testable milestones and commits if authorized. No scope creep. Keep assumptions in a concise decision log. When choices conflict, prefer pedagogical correctness and then implementation simplicity.

## 16. Open decisions and risks

- User has not selected a product name/domain, hosting region/budget, email sender domain, app license or monetization model; no purchase or paid provisioning implied.
- Corpus candidates and their licenses were researched; exact commits, counts, source crosswalks, translation texts and final roster still require import and editorial validation. The proposed LXX dataset is new and may contain tagging errors; report methodology and exceptions. A known count or example cannot stand in for computing the release dataset.
- Gombit exact version/API and repository state are not yet inspected in a project checkout. Verify before implementing. Do not assume it provides magic links natively.
- Proposed review algorithm, XP rules, technical storage and UI defaults are decisions made for this TDD, not user-confirmed requirements. They can be changed with explicit documented rationale, preserving educational behavior.
- Pluperfect sparsity, irregular headwords and ambiguous middle/passive analysis are real curricular constraints. Keep the six sections and ten new lemmas each while teaching only valid applicable forms.
