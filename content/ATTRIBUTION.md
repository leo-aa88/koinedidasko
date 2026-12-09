# Sources and attribution

This project redistributes derived data from two openly licensed corpora. The
machine-readable source of truth is [`sources.lock.json`](sources.lock.json)
(URL, commit, SHA-256 and role of every file); the same information is embedded
in the content bundle manifest and shown in the app at `/sources`.

## Greek New Testament

- **Text:** SBL Greek New Testament (SBLGNT) v1.2, including John 7:53–8:11.
  © 2010 Society of Biblical Literature and Logos Bible Software.
  Licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
  <https://github.com/LogosBible/SBLGNT>
- **Word-level analysis:** MACULA Greek Linguistic Datasets, available at
  <https://github.com/Clear-Bible/macula-greek/>, © 2022-2024 Biblica, Inc.,
  licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
  Pinned revision `8423afe47b9e8f24b7772e808af45c7159a6fe7e` (2026-07-07), file
  `SBLGNT/tsv/macula-greek-SBLGNT.tsv`,
  SHA-256 `7f71504fdee8659bdd9f85342e4103d645864c2851b8205915bb298f0c004cc5`.
- **Fields used:** `xml:id`, `ref`, `class`, `text`, `after`, `lemma`, `strong`,
  `person`, `number`, `tense`, `voice`, `mood`; `gender` and `case` only to
  find the nominative personal pronouns. The gloss, English/Mandarin,
  semantic-domain, Louw-Nida, frame and referent columns are **not** read and
  not redistributed.
- **Changes made:** text and lemma normalized to Unicode NFC (105 tokens in
  John 8, Luke 14:29 and Ephesians 2:20 are not NFC upstream). Nothing else.

What is redistributed here: the tokens of the sixty course verbs
(`corpus/nt-verb-tokens.tsv`), the verses quoted in the course
(`corpus/nt-verses.json`, `bundle/passages.json`) and counts.

## Septuagint

- **Text:** A. Rahlfs, *Septuaginta* (1935), public domain; diplomatic
  transcription derived from the Eliran Wong public-domain digital edition.
- **Lemmas and morphology:** `lxx-morph`, OpenScriptorium,
  <https://github.com/OpenScriptorium/lxx-morph>, data licensed under
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
  Pinned revision `c91f6b1e8fb3ba37df701e6ae31f675ace71a2b2` (2026-08-21).
- **Fields used:** `ref`, `lemma`, `pos`, `confidence`. No Septuagint text is
  displayed or redistributed; only per-verb counts are.
- **Changes made:** lemmas normalized to Unicode NFC for comparison.
- **Book policy:** one text per book; parallel recensions and the Odes are
  excluded (see [`docs/adr/0004-lxx-book-policy.md`](../docs/adr/0004-lxx-book-policy.md)).
- **Reliability:** the morphology was produced by Perseus Morpheus with
  automated disambiguation and corrections. Counts are specific to this edition
  and snapshot and are not claimed to be free of tagging errors.

## English

Every English translation of a Greek passage in this course is an original
teaching translation written for the course to mirror the Greek closely. None
is taken from a published Bible translation. Grammar explanations are original.

Unattested regular verb forms follow the standard paradigms described in
H. W. Smyth, *Greek Grammar* (1920, public domain), Part II, and in
Blass–Debrunner–Funk §§65–101; they are labelled in the app as regular forms
that do not themselves occur in the New Testament.

## Typeface

Gentium Plus (SIL International), SIL Open Font License 1.1, bundled through
`@fontsource/gentium-plus`.
