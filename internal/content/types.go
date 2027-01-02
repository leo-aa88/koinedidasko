// Package content defines the immutable, versioned curriculum bundle (TDD §6)
// and loads, indexes and validates it. The bundle is static JSON compiled by
// `content build`; the server reads it once at startup and never writes it.
package content

// Tense, voice and person/number codes used in every stable content id.
const (
	TensePresent    = "pres"
	TenseImperfect  = "impf"
	TenseFuture     = "fut"
	TenseAorist     = "aor"
	TensePerfect    = "perf"
	TensePluperfect = "plup"

	VoiceActive  = "act"
	VoiceMiddle  = "mid"
	VoicePassive = "pas"
	// VoiceMP is the morphological label of forms whose middle and passive
	// are one and the same spelling (present, imperfect, perfect, pluperfect).
	// Context, not the form, decides between the two readings.
	VoiceMP = "mp"

	MoodIndicative = "indicative"
)

// Tenses in curriculum order; index+1 is the section that introduces it.
var Tenses = []string{TensePresent, TenseImperfect, TenseFuture, TenseAorist, TensePerfect, TensePluperfect}

// TenseNames are the learner-facing names.
var TenseNames = map[string]string{
	TensePresent: "present", TenseImperfect: "imperfect", TenseFuture: "future",
	TenseAorist: "aorist", TensePerfect: "perfect", TensePluperfect: "pluperfect",
}

// VoiceNames are the learner-facing names.
var VoiceNames = map[string]string{
	VoiceActive: "active", VoiceMiddle: "middle", VoicePassive: "passive", VoiceMP: "middle/passive",
}

// PersonNumbers in paradigm order.
var PersonNumbers = []string{"1sg", "2sg", "3sg", "1pl", "2pl", "3pl"}

// PersonNumberNames are the learner-facing names.
var PersonNumberNames = map[string]string{
	"1sg": "1st person singular", "2sg": "2nd person singular", "3sg": "3rd person singular",
	"1pl": "1st person plural", "2pl": "2nd person plural", "3pl": "3rd person plural",
}

// Pronoun is a nominative personal pronoun (ἐγώ, σύ, αὐτός) shown beside
// the forms of a verb. An attested one is derived by the corpus import, never
// authored: spelling, count and first reference all come from the text. A
// regular form that the pinned New Testament does not have as a subject
// (the feminine plural αὐταί) may be authored in content/authoring/
// pronouns.json; it is then marked not attested, with a note saying so.
type Pronoun struct {
	PN       string `json:"pn"`
	Gender   string `json:"gender,omitempty"`
	Form     string `json:"form"`
	Lemma    string `json:"lemma"`
	Attested bool   `json:"attested"`
	Count    int    `json:"count"`
	Ref      string `json:"ref,omitempty"`
	Note     string `json:"note,omitempty"`
}

// Manifest is manifest.json: identity, provenance and integrity of a bundle.
type Manifest struct {
	SchemaVersion  int    `json:"schemaVersion"`
	ContentVersion string `json:"contentVersion"`
	// ReleaseStatus is "candidate" until every editorial review unit is
	// approved by a named reviewer; only "released" bundles may be deployed
	// to production (enforced by `content validate --release`).
	ReleaseStatus string            `json:"releaseStatus"`
	Hash          string            `json:"hash"`
	Files         map[string]string `json:"files"`
	Corpora       []CorpusManifest  `json:"corpora"`
	Counts        map[string]int    `json:"counts"`
	Conventions   []string          `json:"conventions"`
}

// CorpusManifest pins one source corpus (TDD §6 CorpusManifest).
type CorpusManifest struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Edition         string `json:"edition"`
	Repository      string `json:"repository"`
	PinnedRevision  string `json:"pinnedRevision"`
	Checksum        string `json:"checksum"`
	License         string `json:"license"`
	LicenseURL      string `json:"licenseUrl"`
	Attribution     string `json:"attribution"`
	InclusionPolicy string `json:"inclusionPolicy"`
	Modifications   string `json:"modifications"`
	MappingVersion  int    `json:"mappingVersion"`
}

// Lexeme is one of the sixty verbs.
type Lexeme struct {
	ID          string   `json:"id"`
	Lemma       string   `json:"lemma"`
	Section     int      `json:"section"`
	Order       int      `json:"order"`
	Glosses     []string `json:"glosses"`
	FirstPerson string   `json:"firstPerson"`
	// HeadwordNote explains a headword that is not an ordinary active
	// first-person present (middle headwords, οἶδα, μι-verbs).
	HeadwordNote string          `json:"headwordNote,omitempty"`
	SenseNote    string          `json:"senseNote,omitempty"`
	MorphClass   string          `json:"morphClass"`
	Frequency    Frequency       `json:"frequency"`
	Parts        []PrincipalPart `json:"principalParts"`
	Intro        LexemeIntro     `json:"intro"`
}

// Frequency is the verified lemma-token count in each corpus.
type Frequency struct {
	NT  Count `json:"nt"`
	LXX Count `json:"lxx"`
}

// Count is one corpus count with the source it was computed from.
type Count struct {
	SourceID string `json:"sourceId"`
	Lemma    string `json:"lemma"`
	Count    int    `json:"count"`
	Note     string `json:"note,omitempty"`
}

// PrincipalPart is the first-person form that opens a tense system. Status
// is "attested" (in the pinned NT), "paradigm" (regular, not attested in this
// exact form) — absent parts are simply not listed.
type PrincipalPart struct {
	Kind    string `json:"kind"`
	Surface string `json:"surface"`
	FormID  string `json:"formId"`
	Status  string `json:"status"`
	Note    string `json:"note,omitempty"`
}

// LexemeIntro binds the lexical card to its authentic passage.
type LexemeIntro struct {
	PassageID     string `json:"passageId"`
	TargetTokenID string `json:"targetTokenId"`
	// ExactHeadword is true when the highlighted token is the dictionary
	// form itself (same spelling, indicative first person singular).
	ExactHeadword bool `json:"exactHeadword"`
	// Exception is set when no exact headword exists in the corpus.
	Exception    *HeadwordException `json:"exception,omitempty"`
	WorkedFormID string             `json:"workedFormId"`
}

// HeadwordException documents a verified closest-form substitution.
type HeadwordException struct {
	// NegativeQuery states what was searched and that nothing matched.
	NegativeQuery string `json:"negativeQuery"`
	ShownForm     string `json:"shownForm"`
	ShownAnalysis string `json:"shownAnalysis"`
	Difference    string `json:"difference"`
	Explanation   string `json:"explanation"`
}

// Features are the grammatical features of a form: person and number of a
// finite verb, gender, case and number of a participle (see Valid).
type Features struct {
	Tense  string `json:"tense"`
	Mood   string `json:"mood"`
	Voice  string `json:"voice"`
	Person int    `json:"person,omitempty"`
	Number string `json:"number"`
	Gender string `json:"gender,omitempty"`
	Case   string `json:"case,omitempty"`
}

// PN is the compact person/number code, e.g. "3pl". A participle has no
// person, so it has none: "".
func (f Features) PN() string {
	if f.IsParticiple() {
		return ""
	}
	n := "sg"
	if f.Number == "plural" {
		n = "pl"
	}
	return string(rune('0'+f.Person)) + n
}

// Form is one reviewed form record: a finite indicative or a participle.
type Form struct {
	ID         string `json:"id"`
	LexemeID   string `json:"lexemeId"`
	ParadigmID string `json:"paradigmId"`
	Surface    string `json:"surface"`
	// Citation is the paradigm-table notation, e.g. "λύουσι(ν)".
	Citation string `json:"citation"`
	// Aliases are other accepted real spellings (movable nu, attested variant).
	Aliases  []string `json:"aliases,omitempty"`
	Features Features `json:"features"`
	// AlsoCells are the other cells a participle's spelling can be, by its
	// endings: -οντος is masculine and neuter. They are analyses, not forms
	// the course teaches (ADR 0019).
	AlsoCells []string `json:"alsoCells,omitempty"`
	// Sense is how the form is rendered in English: "active", "passive" or
	// "middle". A middle/passive form with sense "active" is a deponent use.
	Sense string `json:"sense"`
	// English are accepted teaching glosses; the first is the primary one.
	English       []string      `json:"english"`
	Applicability string        `json:"applicability"`
	Provenance    Provenance    `json:"provenance"`
	Decomposition Decomposition `json:"decomposition"`
	ConceptIDs    []string      `json:"conceptIds"`
	// VoiceConceptID, when set, is the concept that teaches this form's
	// voice. The form may be practised as a word before it is taught; its
	// voice is asked, and counted as evidence, only afterwards.
	VoiceConceptID string `json:"voiceConceptId,omitempty"`
}

// Provenance distinguishes attested forms from validated unattested ones.
type Provenance struct {
	// Kind is "attested" (this spelling with this analysis occurs in the
	// pinned NT) or "paradigm" (regular member of a paradigm whose stem is
	// anchored by attested sister forms; not itself attested).
	Kind    string   `json:"kind"`
	Source  string   `json:"source"`
	TokenID string   `json:"tokenId,omitempty"`
	Refs    []string `json:"refs,omitempty"`
	Count   int      `json:"count,omitempty"`
	// Enclitic marks a form whose accent in the text varies by enclisis
	// (εἰμί's present); it is compared with the corpus by letters alone.
	Enclitic bool `json:"enclitic,omitempty"`
	// Pattern and Anchors justify a "paradigm" form.
	Pattern string   `json:"pattern"`
	Anchors []string `json:"anchors,omitempty"`
	// Overrides are spellings of this form that the corpus attests under a
	// voice tag the course does not follow. Attestation is a fact about the
	// text; the tag is an analysis, and here the course's differs.
	Overrides []AnnotationOverride `json:"overrides,omitempty"`
}

// AnnotationOverride is one such spelling: the corpus's tag, how many tokens
// carry it, and why the course classifies the form otherwise.
type AnnotationOverride struct {
	Spelling    string `json:"spelling"`
	CorpusVoice string `json:"corpusVoice"`
	Count       int    `json:"count"`
	Reason      string `json:"reason"`
}

// Block is one labelled LEGO piece of a form's underlying assembly.
type Block struct {
	Kind      string `json:"kind"`
	Text      string `json:"text"`
	Label     string `json:"label"`
	ConceptID string `json:"conceptId,omitempty"`
}

// Block kinds.
const (
	BlockPreverb       = "preverb"
	BlockAugment       = "augment"
	BlockReduplication = "reduplication"
	BlockStem          = "stem"
	BlockTense         = "tense"
	BlockVowel         = "vowel"
	BlockEnding        = "ending"
	BlockWhole         = "whole"
	// Of a participle.
	BlockParticiple = "participle"
	BlockCase       = "case"
)

// BlockLabels are the learner-facing names of block kinds.
var BlockLabels = map[string]string{
	BlockPreverb: "prefix", BlockAugment: "augment", BlockReduplication: "reduplication",
	BlockStem: "stem", BlockTense: "tense marker", BlockVowel: "connecting vowel",
	BlockEnding: "personal ending", BlockWhole: "whole form",
	BlockParticiple: "participle marker", BlockCase: "case ending",
}

// Step is one visible transformation from underlying pieces toward the
// surface spelling.
type Step struct {
	Input       string `json:"input"`
	Output      string `json:"output"`
	RuleID      string `json:"ruleId,omitempty"`
	Explanation string `json:"explanation"`
}

// Decomposition is the reviewed assembly of one form: underlying blocks, the
// transformations between them and the exact accented surface. WholeForm
// marks an irregular form that is honestly taught as a unit.
type Decomposition struct {
	Blocks    []Block `json:"blocks"`
	Steps     []Step  `json:"steps"`
	Surface   string  `json:"surface"`
	WholeForm bool    `json:"wholeForm,omitempty"`
	Note      string  `json:"note,omitempty"`
}

// Concept is one teachable idea with its explanation.
type Concept struct {
	ID string `json:"id"`
	// Type is lexical, tense, voice, pattern, stem, rule, discrimination or context.
	Type           string   `json:"type"`
	Title          string   `json:"title"`
	Prereqs        []string `json:"prereqs,omitempty"`
	Explanation    []string `json:"explanation"`
	ExampleFormIDs []string `json:"exampleFormIds,omitempty"`
	// ModelParadigmID is the paradigm shown as a table with the concept's
	// explanation: for a pattern, the same verb in its singular and plural
	// steps; for an irregular paradigm, the paradigm itself; for a
	// contraction rule, a contract verb's paradigm (its present where the
	// course has one). Every form of it shown at
	// the lesson that teaches the concept has been taught by then. The build
	// chooses it; no Greek is authored for it (ADR 0014).
	ModelParadigmID string `json:"modelParadigmId,omitempty"`
	ReviewEligible  bool   `json:"reviewEligible"`
}

// PassageToken is one exact corpus token of a passage.
type PassageToken struct {
	ID      string `json:"id"`
	Surface string `json:"surface"`
	After   string `json:"after"`
	Verse   string `json:"verse"`
	// Analysis is the corpus's contextual analysis, present on verb tokens.
	Analysis *Analysis `json:"analysis,omitempty"`
	// FormID links a target token to the studied form it instantiates.
	FormID string `json:"formId,omitempty"`
	// Gloss is optional reading support for an untaught word.
	Gloss string `json:"gloss,omitempty"`
}

// Analysis is a token-bound contextual parse (never a surface-only lookup).
type Analysis struct {
	Lemma  string `json:"lemma"`
	Tense  string `json:"tense"`
	Voice  string `json:"voice"`
	Mood   string `json:"mood"`
	Person int    `json:"person,omitempty"`
	Number string `json:"number,omitempty"`
	// Gender and Case are a participle's.
	Gender string `json:"gender,omitempty"`
	Case   string `json:"case,omitempty"`
}

// Passage is an authentic NT verse or marked contiguous excerpt.
type Passage struct {
	ID        string   `json:"id"`
	CorpusID  string   `json:"corpusId"`
	Reference string   `json:"reference"`
	Verses    []string `json:"verses"`
	// VerseSHA256 proves each source verse unchanged against the corpus.
	VerseSHA256 map[string]string `json:"verseSha256"`
	Tokens      []PassageToken    `json:"tokens"`
	// IsExcerpt is true when Tokens are a contiguous part of the verse(s).
	IsExcerpt       bool     `json:"isExcerpt"`
	TargetTokenIDs  []string `json:"targetTokenIds"`
	Translation     string   `json:"translation"`
	TranslationNote string   `json:"translationNote,omitempty"`
	// Reading is the course's editorial reading of how the target, a shared
	// middle/passive form, is used in this verse. It is authored, with its
	// reason, and never derived from the corpus tag; without it no question
	// about the contextual voice is asked of this verse (ADR 0011).
	Reading *ContextReading `json:"reading,omitempty"`
	Use     string          `json:"use"`
	Credits string          `json:"credits"`
}

// Contextual readings of a shared middle/passive form.
const (
	ReadingMiddle  = VoiceMiddle
	ReadingPassive = VoicePassive
	// ReadingEither records that both readings are defensible in the verse.
	// Nothing is graded on such a verse; the note is shown after a parse.
	ReadingEither = "either"
)

// ContextReading is an editorial judgement about one verse: which voice the
// shared form has there, and why. The corpus's own tag for the token stays in
// the token's Analysis; the two are independent, and CorpusVoice repeats the
// tag here only so that a difference is visible to a reviewer.
type ContextReading struct {
	Voice       string `json:"voice"`
	Reason      string `json:"reason"`
	CorpusVoice string `json:"corpusVoice"`
}

// UsePool marks a passage authored for the passage pools; "intro" and
// "capstone" passages are in the pools as well.
const UsePool = "pool"

// MaxPool is the most distinct verses a passage pool holds.
const MaxPool = 20

// PoolPolicy is the editorial side of the passage pools: which tenses are
// declared complete, which eligible verses are left out and why, and what is
// known about the corpus tokens that link to no studied form.
type PoolPolicy struct {
	// Complete lists the tenses whose pools are finished: each holds twenty
	// verses, or every eligible verse when there are fewer. The validator
	// enforces that for these tenses and only reports the others.
	Complete []string `json:"complete"`
	// Exclusions are eligible verses deliberately left out of a pool.
	Exclusions []PoolExclusion `json:"exclusions"`
	// Unlinked classifies every indicative token of a course verb that is no
	// studied form, so that none falls out of the pools unnoticed.
	Unlinked []UnlinkedToken `json:"unlinked"`
}

// PoolExclusion leaves one verse out of one pool, with the reason.
type PoolExclusion struct {
	Pool   string `json:"pool"`
	Verse  string `json:"verse"`
	Reason string `json:"reason"`
}

// Classes of unlinked token.
const (
	UnlinkedVariant  = "variant"  // a real form or spelling the course does not list
	UnlinkedCorpus   = "corpus"   // the corpus's lemma or parse is in question; for the reviewer
	UnlinkedExcluded = "excluded" // a paradigm the course deliberately does not teach
)

// UnlinkedToken is one corpus token that is no studied form.
type UnlinkedToken struct {
	Token   string `json:"token"`
	Ref     string `json:"ref"`
	Surface string `json:"surface"`
	Lexeme  string `json:"lexeme"`
	Class   string `json:"class"`
	Note    string `json:"note"`
}

// Section is one section of the course. The first six each teach a tense of
// the indicative; later ones teach participles (ADR 0019).
type Section struct {
	ID    string `json:"id"`
	Order int    `json:"order"`
	Tense string `json:"tense"`
	// Mood is empty for the indicative.
	Mood string `json:"mood,omitempty"`
	// Draft marks a section still being written. It need not yet have its
	// ten verbs or its challenge, and the bundle cannot be released.
	Draft          bool         `json:"draft,omitempty"`
	Title          string       `json:"title"`
	Summary        string       `json:"summary"`
	IntroLexemeIDs []string     `json:"introLexemeIds"`
	Subsections    []Subsection `json:"subsections"`
}

// Subsection groups lessons by voice (or is the section challenge).
type Subsection struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Voice is act, mp, mid, pas, "challenge", or "foundations" for lessons
	// on what every participle has in common.
	Voice string `json:"voice"`
	// SharedNote explains why middle and passive are taught together here.
	SharedNote string   `json:"sharedNote,omitempty"`
	Lessons    []Lesson `json:"lessons"`
}

// Subsections that are not about a voice.
const (
	SubChallenge   = "challenge"
	SubFoundations = "foundations"
)

// Lesson kinds.
const (
	LessonOrdinary  = "lesson"
	LessonCapstone  = "capstone"
	LessonChallenge = "challenge"
)

// Lesson is a short teaching unit ending in one scored practice session.
type Lesson struct {
	ID                string       `json:"id"`
	Position          int          `json:"position"`
	Kind              string       `json:"kind"`
	Title             string       `json:"title"`
	Summary           string       `json:"summary"`
	IntroLexemeIDs    []string     `json:"introLexemeIds,omitempty"`
	TeachesConceptIDs []string     `json:"teachesConceptIds,omitempty"`
	Steps             []LessonStep `json:"steps"`
	Practice          Practice     `json:"practice"`
}

// Lesson step kinds. All steps are unscored teaching.
const (
	StepLexeme  = "lexeme"
	StepExplain = "explain"
	StepWorked  = "worked"
	StepGuided  = "guided"
)

// LessonStep is one unscored teaching step.
type LessonStep struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"`
	Title     string   `json:"title"`
	Body      []string `json:"body,omitempty"`
	LexemeID  string   `json:"lexemeId,omitempty"`
	ConceptID string   `json:"conceptId,omitempty"`
	FormID    string   `json:"formId,omitempty"`
	Guided    *Guided  `json:"guided,omitempty"`
}

// Guided is an unscored try-it question whose answer may be shown.
type Guided struct {
	Prompt  string   `json:"prompt"`
	Options []string `json:"options"`
	Answer  int      `json:"answer"`
	Why     string   `json:"why"`
}

// Which verbs a regular lesson practises. The curriculum declares it for
// every regular lesson; nothing infers it (ADR 0018).
const (
	// VerbsOwn: the verbs the lesson introduces, and the forms that carry a
	// concept it teaches. No other verb is asked about.
	VerbsOwn = "own"
	// VerbsTaught: every verb taught by the lesson's place, the lesson's own
	// included, in the paradigms it declares.
	VerbsTaught = "taught"
)

// Practice configures the scored session of a lesson.
type Practice struct {
	Items int `json:"items"`
	// Verbs is VerbsOwn or VerbsTaught for a regular lesson, and empty for a
	// reading lesson or a challenge, whose scope is its focus.
	Verbs string `json:"verbs,omitempty"`
	// RequiredConceptIDs each need one independent success to pass.
	RequiredConceptIDs []string `json:"requiredConceptIds,omitempty"`
	// FocusParadigms are the "tense.voice" patterns this lesson drills.
	FocusParadigms []string `json:"focusParadigms,omitempty"`
	// CompareParadigms are the paradigms of another tense that this lesson
	// explicitly sets beside its own (the aorist against the imperfect; the
	// present beside the imperfect). They are part of FocusParadigms. A
	// paradigm of another tense that is not listed here is in the lesson's
	// scope only for the verbs the lesson introduces (ADR 0013).
	CompareParadigms []string `json:"compareParadigms,omitempty"`
	// Capstones are contextual NT parses; the first is used first, the
	// others are parallel items for a retry.
	Capstones []Capstone `json:"capstones,omitempty"`
}

// Capstone binds a contextual parse to one exact token.
type Capstone struct {
	PassageID string `json:"passageId"`
	TokenID   string `json:"tokenId"`
}

// Template documents one generated exercise kind (templates.json).
type Template struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	Prompt      string   `json:"prompt"`
	Response    string   `json:"response"`
	Evidence    []string `json:"evidence"`
	Mode        string   `json:"mode"`
	MinOptions  int      `json:"minOptions,omitempty"`
	Description string   `json:"description"`
}

// ReviewUnit is one item of the editorial review ledger. Status is
// "unreviewed", "changes-requested" or "approved"; an approval without a
// named reviewer and date is invalid.
type ReviewUnit struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Status   string `json:"status"`
	Reviewer string `json:"reviewer,omitempty"`
	Date     string `json:"date,omitempty"`
	Notes    string `json:"notes,omitempty"`
}

// Review is editorial-review.json.
type Review struct {
	Policy string       `json:"policy"`
	Units  []ReviewUnit `json:"units"`
	// OpenQuestions are unresolved Greek questions flagged for a qualified
	// reviewer; each blocks release until closed.
	OpenQuestions []OpenQuestion `json:"openQuestions"`
}

// OpenQuestion is one flagged linguistic question.
type OpenQuestion struct {
	ID       string `json:"id"`
	Subject  string `json:"subject"`
	Question string `json:"question"`
	Status   string `json:"status"`
}
