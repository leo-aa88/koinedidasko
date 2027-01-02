// Package authoring compiles the hand-authored curriculum sources in
// content/authoring plus the corpus extracts in content/corpus into the
// immutable bundle in content/bundle. It runs offline (`content build`).
//
// Nothing here invents Greek. Every surface spelling is written by an author
// in a paradigm line; this package only (1) attaches the labelled pieces of
// the declared pattern, (2) proves that those pieces and the named sound
// changes reproduce the authored spelling letter for letter, and (3) checks
// every authored paradigm against every attested token of the pinned NT.
package authoring

import "github.com/leo-aa88/koinedidasko/internal/content"

// VerbSpec is one authored verb in content/authoring/verbs/sN.json.
type VerbSpec struct {
	ID           string         `json:"id"`
	Glosses      []string       `json:"glosses"`
	FirstPerson  string         `json:"firstPerson"`
	HeadwordNote string         `json:"headwordNote,omitempty"`
	SenseNote    string         `json:"senseNote,omitempty"`
	MorphClass   string         `json:"morphClass"`
	English      EnglishSpec    `json:"english"`
	Intro        IntroSpec      `json:"intro"`
	Paradigms    []ParadigmSpec `json:"paradigms"`
}

// EnglishSpec holds the English principal parts used for teaching glosses.
// Style is "progressive" (default: "I am loosing"), "simple" (stative verbs:
// "I believe") or "be" (εἰμί-like: Base is "be" or "be able").
type EnglishSpec struct {
	Base  string `json:"base"`
	S     string `json:"s"`
	Past  string `json:"past"`
	PP    string `json:"pp"`
	Ing   string `json:"ing"`
	Style string `json:"style,omitempty"`
}

// IntroSpec binds the lexical card to a passage and a worked example.
type IntroSpec struct {
	Passage string `json:"passage"`
	Worked  string `json:"worked"`
	// Difference/Explanation are required only when the corpus has no
	// indicative token spelled like the headword (closest-form exception).
	Difference  string `json:"difference,omitempty"`
	Explanation string `json:"explanation,omitempty"`
}

// ParadigmSpec is one authored paradigm line: six explicit spellings plus
// the pieces that explain them.
type ParadigmSpec struct {
	// Key is "tense.voice", e.g. "aor.act"; voice mp marks shared forms.
	Key     string `json:"key"`
	Pattern string `json:"pattern"`
	// Variant distinguishes a second paradigm of the same tense and voice
	// (ἵστημι has both ἔστησα and ἔστην); it becomes part of the form ids.
	Variant string `json:"variant,omitempty"`
	// Forms are six whitespace-separated slots in the order 1sg 2sg 3sg 1pl
	// 2pl 3pl. "-" is a deliberate gap. "a/b" lists accepted real variants,
	// the first being the displayed one. "(ν)" marks movable nu.
	Forms string `json:"forms"`
	// Pieces. Pre is the prefix as it appears in these forms, PreFrom its
	// full shape when a vowel was elided before the augment.
	Pre     string `json:"pre,omitempty"`
	PreFrom string `json:"preFrom,omitempty"`
	PreNote string `json:"preNote,omitempty"`
	Aug     string `json:"aug,omitempty"`
	Redup   string `json:"redup,omitempty"`
	Stem    string `json:"stem,omitempty"`
	// StemPl is the plural stem of μι-verbs and similar alternations.
	StemPl string `json:"stemPl,omitempty"`
	// Head is the fused shape of augment/reduplication + stem when they do
	// not simply stand side by side (temporal augment, vocalic reduplication).
	Head   string `json:"head,omitempty"`
	HeadPl string `json:"headPl,omitempty"`
	// HeadNote replaces the standard explanation of the Head step when the
	// augment or reduplication is not the regular one (εἶχον, ἤθελον).
	HeadNote string `json:"headNote,omitempty"`
	// StemFrom shows a stem change before assembly (lexical stem → tense
	// stem), explained by StemRule/StemNote.
	StemFrom string `json:"stemFrom,omitempty"`
	StemRule string `json:"stemRule,omitempty"`
	StemNote string `json:"stemNote,omitempty"`
	// Marker overrides the pattern's tense marker (use "" for none).
	Marker *string `json:"marker,omitempty"`
	// Sense is the English rendering: active, passive or middle. Defaults:
	// act→active, mid→active (deponent use), pas/mp→passive.
	Sense string `json:"sense,omitempty"`
	// En gives six explicit English glosses when templates do not fit.
	En []string `json:"en,omitempty"`
	// Note explains an irregularity; it is shown with every form.
	Note string `json:"note,omitempty"`
	// StemConcept is the concept that must be taught before these forms are
	// tested (a suppletive or otherwise unpredictable stem).
	StemConcept string   `json:"stemConcept,omitempty"`
	Concepts    []string `json:"concepts,omitempty"`
	// FormVoices gives individual spellings a voice other than the
	// paradigm's, keyed by the variant as written in Forms. εἰμί's imperfect
	// is one paradigm whose ἤμην and ἤμεθα are middle and the rest active.
	// Such a form stays in this paradigm and is checked against the corpus
	// under its own voice.
	FormVoices map[string]string `json:"formVoices,omitempty"`
	// VoiceConcept is the concept that teaches those voices. The only form of
	// a cell (ἤμην) is known as a word from the paradigm's own lesson and its
	// voice is asked only once this concept is taught; a second form of a
	// cell (ἤμεθα beside ἦμεν) is introduced with it.
	VoiceConcept string `json:"voiceConcept,omitempty"`
	// AnnotationOverrides records, spelling by spelling, where the course
	// deliberately gives a voice other than the corpus's tag. The corpus
	// annotation is kept as it is; the form counts as attested; the
	// disagreement and its reason go into the bundle and the build audit.
	AnnotationOverrides []AnnotationOverrideSpec `json:"annotationOverrides,omitempty"`
	// Enclitic marks paradigms whose corpus accents vary by enclisis (εἰμί).
	Enclitic bool `json:"enclitic,omitempty"`
	// Gaps gives the reason for a "-" slot whose cell IS attested in the NT.
	Gaps map[string]string `json:"gaps,omitempty"`
	// Unanchored justifies a paradigm with no attested cell at all.
	Unanchored string `json:"unanchored,omitempty"`
	// Ignore lists attested spellings deliberately not taught, with reasons
	// ("3pl:εἶπαν": "..."); they are reported in the build audit.
	Ignore map[string]string `json:"ignore,omitempty"`
}

// AnnotationOverrideSpec is one authored disagreement with the corpus's
// morphological tag (not with its text).
type AnnotationOverrideSpec struct {
	Spelling    string `json:"spelling"`
	CorpusVoice string `json:"corpusVoice"`
	Reason      string `json:"reason"`
}

// ConceptSpec is one entry of content/authoring/concepts.json.
type ConceptSpec struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Title       string   `json:"title"`
	Prereqs     []string `json:"prereqs,omitempty"`
	Explanation []string `json:"explanation"`
	// ExplanationPl is shown with the plural half of a pattern concept.
	ExplanationPl []string `json:"explanationPl,omitempty"`
	Examples      []string `json:"examples,omitempty"`
}

// PassageSpec is one entry of content/authoring/passages.json. Positions are
// "REF!n" (1-based word of that verse).
type PassageSpec struct {
	ID        string   `json:"id"`
	Use       string   `json:"use"`
	Reference string   `json:"reference"`
	Verses    []string `json:"verses"`
	// From/To bound a contiguous excerpt; empty means the whole verse(s).
	From        string            `json:"from,omitempty"`
	To          string            `json:"to,omitempty"`
	Target      string            `json:"target"`
	Translation string            `json:"translation"`
	Note        string            `json:"note,omitempty"`
	Glosses     map[string]string `json:"glosses,omitempty"`
	// Reading is the editorial reading of the target's voice in this verse,
	// for a shared middle/passive form: "mid", "pas" or "either", with the
	// reason. It is a judgement about meaning, written by an editor; the
	// corpus tag is not one and is never copied here by the build.
	Reading *ReadingSpec `json:"reading,omitempty"`
}

// PoolGroupSpec is one entry of content/authoring/pools/<tense>.json: a verse
// (or a contiguous excerpt of it) with its translation, and every verb of it
// that is highlighted for a passage pool. The build makes one passage per
// target, so a verse that serves two pools is authored, and translated, once.
type PoolGroupSpec struct {
	Verse       string            `json:"verse"`
	From        string            `json:"from,omitempty"`
	To          string            `json:"to,omitempty"`
	Targets     []string          `json:"targets"`
	Translation string            `json:"translation"`
	Note        string            `json:"note,omitempty"`
	Glosses     map[string]string `json:"glosses,omitempty"`
}

// PoolPolicySpec is content/authoring/pools/policy.json.
type PoolPolicySpec struct {
	Complete   []string                `json:"complete"`
	Exclusions []content.PoolExclusion `json:"exclusions"`
	Unlinked   []content.UnlinkedToken `json:"unlinked"`
}

// ReadingSpec is a contextual reading with its justification.
type ReadingSpec struct {
	Voice  string `json:"voice"`
	Reason string `json:"reason"`
}

// SectionSpec is content/authoring/curriculum/sN.json.
type SectionSpec struct {
	ID string `json:"id"`
	// Tense, Mood and Draft belong to the sections after the six of the
	// indicative, whose tense is their place in the course (ADR 0019).
	Tense       string           `json:"tense,omitempty"`
	Mood        string           `json:"mood,omitempty"`
	Draft       bool             `json:"draft,omitempty"`
	Title       string           `json:"title"`
	Summary     string           `json:"summary"`
	Subsections []SubsectionSpec `json:"subsections"`
}

// SubsectionSpec groups lessons by voice.
type SubsectionSpec struct {
	ID         string       `json:"id"`
	Title      string       `json:"title"`
	Voice      string       `json:"voice"`
	SharedNote string       `json:"sharedNote,omitempty"`
	Lessons    []LessonSpec `json:"lessons"`
}

// LessonSpec is one authored lesson. Lexeme cards, concept explanations and
// worked examples become unscored steps; Guided adds try-it questions.
type LessonSpec struct {
	ID      string       `json:"id"`
	Kind    string       `json:"kind,omitempty"`
	Title   string       `json:"title"`
	Summary string       `json:"summary"`
	Lexemes []string     `json:"lexemes,omitempty"`
	Teaches []string     `json:"teaches,omitempty"`
	Worked  []string     `json:"worked,omitempty"`
	Guided  []GuidedSpec `json:"guided,omitempty"`
	Focus   []string     `json:"focus,omitempty"`
	// Compare lists the paradigms of Focus that belong to another tense and
	// that the lesson explicitly compares with its own.
	Compare []string `json:"compare,omitempty"`
	// Verbs declares which verbs a regular lesson practises: "own" or
	// "taught" (ADR 0018). Required there, refused on any other lesson.
	Verbs     string         `json:"verbs,omitempty"`
	Items     int            `json:"items,omitempty"`
	Capstones []CapstoneSpec `json:"capstones,omitempty"`
}

// GuidedSpec is an authored unscored question.
type GuidedSpec struct {
	Prompt  string   `json:"prompt"`
	Options []string `json:"options"`
	Answer  int      `json:"answer"`
	Why     string   `json:"why"`
}

// CapstoneSpec names a passage; its target token is the passage's target.
type CapstoneSpec struct {
	Passage string `json:"passage"`
}

// ReleaseSpec is content/authoring/release.json.
type ReleaseSpec struct {
	ContentVersion string   `json:"contentVersion"`
	ReleaseStatus  string   `json:"releaseStatus"`
	Conventions    []string `json:"conventions"`
}
