// Package learning orchestrates the learner's path: curriculum status, lesson
// teaching steps, exercise sessions, checkpoints and progression (TDD §3, §7,
// §10). The server is authoritative for everything here; the client only
// renders prompts and sends responses.
package learning

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/store"
)

// Error codes the HTTP layer maps to statuses.
const (
	CodeNotFound    = "not_found"
	CodeForbidden   = "forbidden"
	CodeConflict    = "conflict"
	CodeInvalid     = "invalid"
	CodeRateLimited = "rate_limited"
)

// Error is a domain error with a stable code and a learner-safe message.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func fail(code, msg string) error { return &Error{Code: code, Message: msg} }

// Limiter counts one event for a subject and reports whether it is allowed.
type Limiter func(ctx context.Context, kind, subject string, limit int, window time.Duration) (bool, error)

// Service is the learning module.
type Service struct {
	DB    *gorm.DB
	B     *content.Bundle
	Eng   *exercise.Engine
	Now   func() time.Time
	Limit Limiter
	// Seed returns a fresh session seed.
	Seed func() int64

	// kindsAt caches pieceKinds by lesson position (the bundle is immutable).
	kindsAt sync.Map
}

func (s *Service) now() time.Time { return s.Now().UTC() }

// Lesson statuses.
const (
	LessonLocked     = "locked"
	LessonAvailable  = "available"
	LessonInProgress = "in_progress"
	LessonCompleted  = "completed"
)

// progressMap loads the learner's lesson progress. Lesson ids are stable
// across content versions, so progress made under an earlier version still
// counts: a content update never silently resets a learner.
func (s *Service) progressMap(db *gorm.DB, userID uuid.UUID) (map[string]store.LessonProgress, error) {
	var rows []store.LessonProgress
	if err := db.Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := map[string]store.LessonProgress{}
	for _, r := range rows {
		m, ok := out[r.LessonID]
		if !ok {
			out[r.LessonID] = r
			continue
		}
		seen := map[string]bool{}
		for _, st := range append(append([]string{}, m.SeenSteps...), r.SeenSteps...) {
			seen[st] = true
		}
		m.SeenSteps = m.SeenSteps[:0]
		for st := range seen {
			m.SeenSteps = append(m.SeenSteps, st)
		}
		sort.Strings(m.SeenSteps)
		if r.Status == LessonCompleted {
			m.Status, m.CompletedAt = LessonCompleted, r.CompletedAt
		}
		if r.BestScore > m.BestScore {
			m.BestScore = r.BestScore
		}
		out[r.LessonID] = m
	}
	return out, nil
}

// statusOf derives a lesson's status: the first lesson is always available,
// every other lesson once its predecessor is completed.
//
// One exception keeps a content update from taking anything away: a lesson
// the learner has already opened stays open. A progress row exists only for
// a lesson that was unlocked when the learner worked on it, so when a new
// lesson is later added in front of it, the new lesson becomes available and
// the one in progress is not locked behind it. Lessons never opened still
// wait for their predecessor, the new lesson included.
func (s *Service) statusOf(ref *content.LessonRef, prog map[string]store.LessonProgress) (status, reason string) {
	own, started := prog[ref.Lesson.ID]
	if started && own.Status == LessonCompleted {
		return LessonCompleted, ""
	}
	if started {
		return LessonInProgress, ""
	}
	if ref.Index > 0 {
		prev := s.B.Lessons()[ref.Index-1]
		if p, ok := prog[prev.Lesson.ID]; !ok || p.Status != LessonCompleted {
			return LessonLocked, "Pass “" + prev.Lesson.Title + "” first."
		}
	}
	return LessonAvailable, ""
}

// scope loads what the learner has been taught.
func (s *Service) scope(db *gorm.DB, userID uuid.UUID) (exercise.Scope, error) {
	sc := exercise.Scope{Lexemes: map[string]bool{}, Concepts: map[string]bool{}}
	var lex []string
	if err := db.Model(&store.UserLexeme{}).Where("user_id = ?", userID).Pluck("lexeme_id", &lex).Error; err != nil {
		return sc, err
	}
	var con []string
	if err := db.Model(&store.UserConcept{}).Where("user_id = ?", userID).Pluck("concept_id", &con).Error; err != nil {
		return sc, err
	}
	for _, id := range lex {
		sc.Lexemes[id] = s.B.Lexeme(id) != nil
	}
	for _, id := range con {
		sc.Concepts[id] = s.B.Concept(id) != nil
	}
	return sc, nil
}

func (s *Service) activeSession(db *gorm.DB, userID uuid.UUID) (*store.LearningSession, error) {
	var sess store.LearningSession
	err := db.Where("user_id = ? AND status = ?", userID, store.StatusActive).First(&sess).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &sess, err
}

// ---- curriculum ------------------------------------------------------------

// LessonSummary is one lesson on the path.
type LessonSummary struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Summary      string   `json:"summary"`
	Kind         string   `json:"kind"`
	Status       string   `json:"status" enum:"locked,available,in_progress,completed"`
	LockedReason string   `json:"lockedReason,omitempty"`
	NewVerbs     []string `json:"newVerbs"`
	BestScore    float64  `json:"bestScore"`
}

// SubsectionView is one voice subsection on the path.
type SubsectionView struct {
	ID         string          `json:"id"`
	Title      string          `json:"title"`
	Voice      string          `json:"voice"`
	SharedNote string          `json:"sharedNote,omitempty"`
	Lessons    []LessonSummary `json:"lessons"`
}

// SectionView is one section on the path.
type SectionView struct {
	ID    string `json:"id"`
	Order int    `json:"order"`
	Title string `json:"title"`
	Tense string `json:"tense"`
	// Mood is empty for a section on the indicative.
	Mood string `json:"mood,omitempty" enum:"participle"`
	// Draft marks a section that is still being written.
	Draft            bool             `json:"draft,omitempty"`
	Summary          string           `json:"summary"`
	Status           string           `json:"status" enum:"locked,available,completed"`
	LessonsCompleted int              `json:"lessonsCompleted"`
	LessonsTotal     int              `json:"lessonsTotal"`
	VerbsIntroduced  int              `json:"verbsIntroduced"`
	VerbsTotal       int              `json:"verbsTotal"`
	Subsections      []SubsectionView `json:"subsections"`
}

// ActiveSession points at the learner's resumable session.
type ActiveSession struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	LessonID string `json:"lessonId,omitempty"`
}

// CurriculumView is the whole path with the learner's status.
type CurriculumView struct {
	ContentVersion  string         `json:"contentVersion"`
	ReleaseStatus   string         `json:"releaseStatus"`
	VerbsIntroduced int            `json:"verbsIntroduced"`
	VerbsTotal      int            `json:"verbsTotal"`
	Sections        []SectionView  `json:"sections"`
	NextLessonID    string         `json:"nextLessonId,omitempty"`
	ActiveSession   *ActiveSession `json:"activeSession,omitempty"`
}

// Curriculum returns the path for a learner.
func (s *Service) Curriculum(ctx context.Context, userID uuid.UUID) (*CurriculumView, error) {
	db := s.DB.WithContext(ctx)
	prog, err := s.progressMap(db, userID)
	if err != nil {
		return nil, err
	}
	sc, err := s.scope(db, userID)
	if err != nil {
		return nil, err
	}
	out := &CurriculumView{ContentVersion: s.B.Manifest.ContentVersion, ReleaseStatus: s.B.Manifest.ReleaseStatus, VerbsTotal: len(s.B.Lexemes)}
	for _, known := range sc.Lexemes {
		if known {
			out.VerbsIntroduced++
		}
	}
	for si := range s.B.Sections {
		sec := &s.B.Sections[si]
		sv := SectionView{ID: sec.ID, Order: sec.Order, Title: sec.Title, Tense: sec.Tense, Mood: sec.Mood, Draft: sec.Draft, Summary: sec.Summary, VerbsTotal: len(sec.IntroLexemeIDs), Status: LessonLocked}
		for _, id := range sec.IntroLexemeIDs {
			if sc.Lexemes[id] {
				sv.VerbsIntroduced++
			}
		}
		for ui := range sec.Subsections {
			sub := &sec.Subsections[ui]
			uv := SubsectionView{ID: sub.ID, Title: sub.Title, Voice: sub.Voice, SharedNote: sub.SharedNote}
			for li := range sub.Lessons {
				ref := s.B.Lesson(sub.Lessons[li].ID)
				st, reason := s.statusOf(ref, prog)
				ls := LessonSummary{ID: ref.Lesson.ID, Title: ref.Lesson.Title, Summary: ref.Lesson.Summary, Kind: ref.Lesson.Kind, Status: st, LockedReason: reason,
					NewVerbs: []string{}, BestScore: prog[ref.Lesson.ID].BestScore}
				for _, id := range ref.Lesson.IntroLexemeIDs {
					ls.NewVerbs = append(ls.NewVerbs, s.B.Lexeme(id).Lemma)
				}
				sv.LessonsTotal++
				switch st {
				case LessonCompleted:
					sv.LessonsCompleted++
				case LessonAvailable, LessonInProgress:
					if out.NextLessonID == "" {
						out.NextLessonID = ls.ID
					}
				}
				if st != LessonLocked && sv.Status == LessonLocked {
					sv.Status = LessonAvailable
				}
				uv.Lessons = append(uv.Lessons, ls)
			}
			sv.Subsections = append(sv.Subsections, uv)
		}
		if sv.LessonsTotal > 0 && sv.LessonsCompleted == sv.LessonsTotal {
			sv.Status = LessonCompleted
		}
		out.Sections = append(out.Sections, sv)
	}
	if a, err := s.activeSession(db, userID); err != nil {
		return nil, err
	} else if a != nil {
		out.ActiveSession = &ActiveSession{ID: a.ID.String(), Kind: a.Kind}
		if a.LessonID != nil {
			out.ActiveSession.LessonID = *a.LessonID
		}
	}
	return out, nil
}

// ---- lesson view -----------------------------------------------------------

// TokenView is one passage word on a card.
type TokenView struct {
	Surface string `json:"surface"`
	After   string `json:"after"`
	Target  bool   `json:"target,omitempty"`
	Gloss   string `json:"gloss,omitempty"`
}

// PassageCard is an authentic NT passage with its teaching translation.
type PassageCard struct {
	Reference       string      `json:"reference"`
	Tokens          []TokenView `json:"tokens"`
	IsExcerpt       bool        `json:"isExcerpt"`
	Translation     string      `json:"translation"`
	TranslationNote string      `json:"translationNote,omitempty"`
	Credits         string      `json:"credits"`
}

// CountView is one corpus count with the edition it was computed from.
type CountView struct {
	Count   int    `json:"count"`
	Source  string `json:"source"`
	Edition string `json:"edition"`
	Lemma   string `json:"lemma"`
	Note    string `json:"note,omitempty"`
}

// ExceptionView explains a closest-form substitution on a card.
type ExceptionView struct {
	ShownForm     string `json:"shownForm"`
	ShownAnalysis string `json:"shownAnalysis"`
	Difference    string `json:"difference"`
	Explanation   string `json:"explanation"`
}

// PartView is one principal part.
type PartView struct {
	Kind    string `json:"kind"`
	Surface string `json:"surface"`
	// Attested is false for a regular form that does not itself occur in the NT.
	Attested bool `json:"attested"`
}

// BlockView is one labelled LEGO piece.
type BlockView struct {
	Kind  string `json:"kind"`
	Text  string `json:"text"`
	Label string `json:"label"`
	// Role says in plain English what the piece contributes to this form
	// ("meaning: release", "you (plural)"). Empty when there is nothing to add.
	Role string `json:"role"`
}

// StepLine is one transformation of a worked example.
type StepLine struct {
	Input       string `json:"input"`
	Output      string `json:"output"`
	Explanation string `json:"explanation"`
}

// WorkedView is a form's assembly: pieces, transformations, exact surface.
type WorkedView struct {
	FormID      string      `json:"formId"`
	Surface     string      `json:"surface"`
	Citation    string      `json:"citation"`
	English     string      `json:"english"`
	Description string      `json:"description"`
	Blocks      []BlockView `json:"blocks"`
	Steps       []StepLine  `json:"steps"`
	Note        string      `json:"note,omitempty"`
	WholeForm   bool        `json:"wholeForm"`
	Attested    bool        `json:"attested"`
	Refs        []string    `json:"refs"`
}

// LexemeCard is the lexical introduction card (TDD §3.4).
type LexemeCard struct {
	ID             string         `json:"id"`
	Lemma          string         `json:"lemma"`
	Glosses        []string       `json:"glosses"`
	FirstPerson    string         `json:"firstPerson"`
	HeadwordNote   string         `json:"headwordNote,omitempty"`
	SenseNote      string         `json:"senseNote,omitempty"`
	MorphClass     string         `json:"morphClass"`
	Section        int            `json:"section"`
	NT             CountView      `json:"nt"`
	LXX            CountView      `json:"lxx"`
	Passage        PassageCard    `json:"passage"`
	ExactHeadword  bool           `json:"exactHeadword"`
	Exception      *ExceptionView `json:"exception,omitempty"`
	Worked         *WorkedView    `json:"worked,omitempty"`
	PrincipalParts []PartView     `json:"principalParts"`
}

// GuidedView is an unscored try-it question; its answer may be shown.
type GuidedView struct {
	Prompt  string   `json:"prompt"`
	Options []string `json:"options"`
	Answer  int      `json:"answer"`
	Why     string   `json:"why"`
}

// StepView is one teaching step of a lesson.
type StepView struct {
	ID     string      `json:"id"`
	Kind   string      `json:"kind" enum:"lexeme,explain,worked,guided"`
	Title  string      `json:"title"`
	Seen   bool        `json:"seen"`
	Body   []string    `json:"body"`
	Lexeme *LexemeCard `json:"lexeme,omitempty"`
	Worked *WorkedView `json:"worked,omitempty"`
	Guided *GuidedView `json:"guided,omitempty"`
	// Table is the paradigm shown with an explanation that introduces
	// endings, an irregular paradigm or a contraction.
	Table *FormationTable `json:"table,omitempty"`
	// Nominal is the same for a participle, or the article as a reference.
	Nominal *NominalTable `json:"nominal,omitempty"`
}

// FormationTable is a model paradigm shown in a lesson step (ADR 0014). It
// is derived from the bundle's validated forms; no Greek is authored for it,
// and it holds only forms taught by the lesson's place in the course.
type FormationTable struct {
	// Title names the model: "λύω · present active".
	Title string `json:"title"`
	Lemma string `json:"lemma"`
	// Column names the column of pieces: "Ending" when every row adds only a
	// personal ending to the stem, "Formation" when a connecting vowel, a
	// tense marker or (for a contract verb) the stem itself is shown too. It
	// is empty for a paradigm learned as whole words, which has no such
	// column.
	Column string `json:"column,omitempty" enum:"Ending,Formation"`
	// Whole: the forms are irregular and learned as whole words.
	Whole bool           `json:"whole"`
	Rows  []FormationRow `json:"rows"`
}

// FormationRow is one person of a FormationTable.
type FormationRow struct {
	PN       string        `json:"pn"`
	Person   string        `json:"person"`
	Pronouns []PronounView `json:"pronouns"`
	// New marks a row this step introduces.
	New bool `json:"new"`
	// Pieces are the form's pieces as its validated decomposition has them:
	// what follows the stem, or every piece for a contract verb. Empty for a
	// whole-word form.
	Pieces  []BlockView `json:"pieces"`
	Surface string      `json:"surface"`
	English string      `json:"english"`
	// VoiceNote marks a form whose voice differs from its table's.
	VoiceNote string `json:"voiceNote,omitempty"`
	FormID    string `json:"formId"`
}

// LessonView is a lesson with its teaching steps for one learner.
type LessonView struct {
	ID              string     `json:"id"`
	Title           string     `json:"title"`
	Summary         string     `json:"summary"`
	Kind            string     `json:"kind"`
	Status          string     `json:"status"`
	SectionID       string     `json:"sectionId"`
	SectionTitle    string     `json:"sectionTitle"`
	SubsectionTitle string     `json:"subsectionTitle"`
	SharedNote      string     `json:"sharedNote,omitempty"`
	Steps           []StepView `json:"steps"`
	PracticeReady   bool       `json:"practiceReady"`
	PracticeItems   int        `json:"practiceItems"`
	HasCapstone     bool       `json:"hasCapstone"`
	// PassScore is the share of unaided first-attempt answers needed to pass (0.7).
	PassScore       float64 `json:"passScore"`
	ActiveSessionID string  `json:"activeSessionId,omitempty"`
}

func (s *Service) corpusName(id string) (name, edition string) {
	for _, c := range s.B.Manifest.Corpora {
		if c.ID == id {
			return c.Name, c.Edition
		}
	}
	return id, ""
}

// Worked builds the worked-example view of a form.
func (s *Service) Worked(f *content.Form) *WorkedView {
	if f == nil {
		return nil
	}
	w := &WorkedView{FormID: f.ID, Surface: f.Surface, Citation: f.Citation, English: f.English[0], Description: exercise.Describe(f),
		Note: f.Decomposition.Note, WholeForm: f.Decomposition.WholeForm, Attested: f.Provenance.Kind == "attested", Refs: f.Provenance.Refs,
		Blocks: []BlockView{}, Steps: []StepLine{}}
	if w.Refs == nil {
		w.Refs = []string{}
	}
	hasPreverb := false
	for _, b := range f.Decomposition.Blocks {
		hasPreverb = hasPreverb || b.Kind == content.BlockPreverb
	}
	for _, b := range f.Decomposition.Blocks {
		w.Blocks = append(w.Blocks, BlockView{Kind: b.Kind, Text: b.Text, Label: b.Label, Role: pieceRole(f, b, s.B.Lexeme(f.LexemeID), hasPreverb)})
	}
	for _, st := range f.Decomposition.Steps {
		w.Steps = append(w.Steps, StepLine{Input: st.Input, Output: st.Output, Explanation: st.Explanation})
	}
	return w
}

// whoOf names the subject a personal ending points to.
var whoOf = map[string]string{
	"1singular": "I", "2singular": "you (one person)", "3singular": "he, she or it",
	"1plural": "we", "2plural": "you (plural)", "3plural": "they",
}

// pieceRole is one short phrase on what a piece does in this form. It is
// built only from the form's own analysis and its verb's first gloss; it
// states nothing the lesson content does not already teach.
func pieceRole(f *content.Form, b content.Block, lx *content.Lexeme, hasPreverb bool) string {
	switch b.Kind {
	case content.BlockPreverb:
		return "prefix: part of the meaning"
	case content.BlockAugment:
		return "marks past time"
	case content.BlockReduplication:
		return "marks the perfect stem"
	case content.BlockStem:
		if hasPreverb || lx == nil || len(lx.Glosses) == 0 {
			return "the core of the verb"
		}
		return "meaning: " + strings.TrimPrefix(lx.Glosses[0], "to ")
	case content.BlockTense:
		if name := content.TenseNames[f.Features.Tense]; name != "" {
			return "marks the " + name
		}
	case content.BlockVowel:
		return "connects the pieces"
	case content.BlockEnding:
		if b.Label == "no personal ending" {
			return ""
		}
		return whoOf[fmt.Sprintf("%d%s", f.Features.Person, f.Features.Number)]
	case content.BlockParticiple:
		if b.Label == content.LabelParticipleEnding {
			return "marks a participle: " + describeCell(f)
		}
		return "marks a participle"
	case content.BlockCase:
		return describeCell(f)
	}
	return ""
}

func describeCell(f *content.Form) string {
	return content.Nominal{Gender: f.Features.Gender, Case: f.Features.Case, Number: f.Features.Number}.Describe()
}

func passageCard(p *content.Passage, target string) PassageCard {
	pc := PassageCard{Reference: p.Reference, IsExcerpt: p.IsExcerpt, Translation: p.Translation, TranslationNote: p.TranslationNote, Credits: p.Credits}
	for _, t := range p.Tokens {
		pc.Tokens = append(pc.Tokens, TokenView{Surface: t.Surface, After: content.DisplayAfter(t.After), Target: t.ID == target, Gloss: t.Gloss})
	}
	return pc
}

// Card builds the lexical card of a verb.
func (s *Service) Card(lx *content.Lexeme) *LexemeCard {
	c := &LexemeCard{ID: lx.ID, Lemma: lx.Lemma, Glosses: lx.Glosses, FirstPerson: lx.FirstPerson, HeadwordNote: lx.HeadwordNote, SenseNote: lx.SenseNote,
		MorphClass: lx.MorphClass, Section: lx.Section, ExactHeadword: lx.Intro.ExactHeadword, PrincipalParts: []PartView{}}
	name, ed := s.corpusName(lx.Frequency.NT.SourceID)
	c.NT = CountView{Count: lx.Frequency.NT.Count, Source: name, Edition: ed, Lemma: lx.Frequency.NT.Lemma}
	name, ed = s.corpusName(lx.Frequency.LXX.SourceID)
	c.LXX = CountView{Count: lx.Frequency.LXX.Count, Source: name, Edition: ed, Lemma: lx.Frequency.LXX.Lemma, Note: lx.Frequency.LXX.Note}
	if p := s.B.Passage(lx.Intro.PassageID); p != nil {
		c.Passage = passageCard(p, lx.Intro.TargetTokenID)
	}
	if e := lx.Intro.Exception; e != nil {
		c.Exception = &ExceptionView{ShownForm: e.ShownForm, ShownAnalysis: e.ShownAnalysis, Difference: e.Difference, Explanation: e.Explanation}
	}
	c.Worked = s.Worked(s.B.Form(lx.Intro.WorkedFormID))
	for _, pp := range lx.Parts {
		c.PrincipalParts = append(c.PrincipalParts, PartView{Kind: pp.Kind, Surface: pp.Surface, Attested: pp.Status == "attested"})
	}
	return c
}

func (s *Service) lessonForUser(db *gorm.DB, userID uuid.UUID, lessonID string) (*content.LessonRef, map[string]store.LessonProgress, string, error) {
	ref := s.B.Lesson(lessonID)
	if ref == nil {
		return nil, nil, "", fail(CodeNotFound, "No such lesson.")
	}
	prog, err := s.progressMap(db, userID)
	if err != nil {
		return nil, nil, "", err
	}
	status, reason := s.statusOf(ref, prog)
	if status == LessonLocked {
		return nil, nil, "", fail(CodeForbidden, "This lesson is locked. "+reason)
	}
	return ref, prog, status, nil
}

// learnerStep is a teaching step of a lesson as one learner stands to it.
type learnerStep struct {
	content.LessonStep
	Seen bool
}

// stepsFor returns the teaching steps of a lesson for one learner, and which
// of them the learner has seen: the lesson's own, after the explanation of any
// concept that an earlier, passed lesson teaches now and the learner was never
// shown. The curriculum may move a concept to an earlier lesson (ADR 0018); a
// learner past that place would otherwise never be taught it, and no form that
// needs it would ever be asked.
//
// Passing a lesson counts as having seen its steps, except the explanation of
// a concept the learner has not been taught: that one was added since. The
// lesson stays completed, and its practice waits for the step.
func (s *Service) stepsFor(db *gorm.DB, userID uuid.UUID, ref *content.LessonRef, prog map[string]store.LessonProgress) ([]learnerStep, error) {
	own := prog[ref.Lesson.ID]
	recorded := map[string]bool{}
	for _, id := range own.SeenSteps {
		recorded[id] = true
	}
	sc, err := s.scope(db, userID)
	if err != nil {
		return nil, err
	}
	untaught := func(st content.LessonStep) bool {
		return st.Kind == content.StepExplain && !sc.Concepts[st.ConceptID]
	}
	var steps []learnerStep
	for _, earlier := range s.B.Lessons()[:ref.Index] {
		if prog[earlier.Lesson.ID].Status != LessonCompleted {
			continue
		}
		for _, st := range earlier.Lesson.Steps {
			// A step caught up in this lesson stays in it once seen.
			if recorded[st.ID] || untaught(st) {
				steps = append(steps, learnerStep{st, recorded[st.ID]})
			}
		}
	}
	for _, st := range ref.Lesson.Steps {
		steps = append(steps, learnerStep{st, recorded[st.ID] || (own.Status == LessonCompleted && !untaught(st))})
	}
	return steps, nil
}

// Lesson returns an unlocked lesson with its teaching steps.
func (s *Service) Lesson(ctx context.Context, userID uuid.UUID, lessonID string) (*LessonView, error) {
	db := s.DB.WithContext(ctx)
	ref, prog, status, err := s.lessonForUser(db, userID, lessonID)
	if err != nil {
		return nil, err
	}
	l := ref.Lesson
	steps, err := s.stepsFor(db, userID, ref, prog)
	if err != nil {
		return nil, err
	}
	v := &LessonView{ID: l.ID, Title: l.Title, Summary: l.Summary, Kind: l.Kind, Status: status, SectionID: ref.Section.ID, SectionTitle: ref.Section.Title,
		SubsectionTitle: ref.Subsection.Title, SharedNote: ref.Subsection.SharedNote, PracticeItems: l.Practice.Items, HasCapstone: len(l.Practice.Capstones) > 0, PassScore: PassScore,
		PracticeReady: true, Steps: []StepView{}}
	for _, st := range steps {
		sv := StepView{ID: st.ID, Kind: st.Kind, Title: st.Title, Body: st.Body, Seen: st.Seen}
		if sv.Body == nil {
			sv.Body = []string{}
		}
		switch st.Kind {
		case content.StepLexeme:
			sv.Lexeme = s.Card(s.B.Lexeme(st.LexemeID))
		case content.StepWorked:
			sv.Worked = s.Worked(s.B.Form(st.FormID))
		case content.StepGuided:
			sv.Guided = &GuidedView{Prompt: st.Guided.Prompt, Options: st.Guided.Options, Answer: st.Guided.Answer, Why: st.Guided.Why}
		case content.StepExplain:
			sv.Table = s.FormationTable(ref, st.ConceptID)
			sv.Nominal = s.NominalTable(ref, st.ConceptID)
		}
		v.PracticeReady = v.PracticeReady && sv.Seen
		v.Steps = append(v.Steps, sv)
	}
	if a, err := s.activeSession(db, userID); err != nil {
		return nil, err
	} else if a != nil && a.LessonID != nil && *a.LessonID == l.ID {
		v.ActiveSessionID = a.ID.String()
	}
	return v, nil
}

// CompleteStep marks a teaching step as viewed. It is idempotent, refuses to
// skip ahead, and is the only way verbs and concepts become "taught".
func (s *Service) CompleteStep(ctx context.Context, userID uuid.UUID, lessonID, stepID string) (*LessonView, error) {
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialise per user so concurrent step requests cannot interleave.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&store.User{}, "id = ?", userID).Error; err != nil {
			return err
		}
		ref, prog, _, err := s.lessonForUser(tx, userID, lessonID)
		if err != nil {
			return err
		}
		l := ref.Lesson
		steps, err := s.stepsFor(tx, userID, ref, prog)
		if err != nil {
			return err
		}
		var step *learnerStep
		for i := range steps {
			if steps[i].ID == stepID {
				step = &steps[i]
				break
			}
			if !steps[i].Seen {
				return fail(CodeConflict, "Finish the earlier steps of this lesson first.")
			}
		}
		if step == nil {
			return fail(CodeNotFound, "No such step in this lesson.")
		}
		now := s.now()
		ver := s.B.Manifest.ContentVersion
		row := store.LessonProgress{UserID: userID, LessonID: l.ID, ContentVersion: ver}
		if err := tx.Where(&row).First(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			row.Status, row.StartedAt, row.SeenSteps = LessonInProgress, now, []string{}
		} else if err != nil {
			return err
		}
		step.Seen = true
		row.SeenSteps = row.SeenSteps[:0]
		for _, st := range steps {
			if st.Seen {
				row.SeenSteps = append(row.SeenSteps, st.ID)
			}
		}
		if err := tx.Save(&row).Error; err != nil {
			return err
		}
		switch step.Kind {
		case content.StepLexeme:
			return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&store.UserLexeme{UserID: userID, LexemeID: step.LexemeID, IntroducedAt: now, ContentVersion: ver}).Error
		case content.StepExplain:
			return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&store.UserConcept{UserID: userID, ConceptID: step.ConceptID, IntroducedAt: now, ContentVersion: ver}).Error
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Lesson(ctx, userID, lessonID)
}

// FormationTable builds the table shown with the explanation of a concept in
// a lesson, or nil when the concept has none. Rows are the forms of the
// concept's model paradigm that have been taught by this lesson's place in
// the course, whatever the learner has learned since: a singular step shows
// the singular, a plural step all six persons, an irregular paradigm the
// forms met so far.
func (s *Service) FormationTable(ref *content.LessonRef, conceptID string) *FormationTable {
	c := s.B.Concept(conceptID)
	if c == nil || c.ModelParadigmID == "" {
		return nil
	}
	lex, con := s.B.TaughtThrough(ref.Index)
	at := exercise.Scope{Lexemes: lex, Concepts: con}
	lexemeID, _, _ := strings.Cut(c.ModelParadigmID, ".")
	lx := s.B.Lexeme(lexemeID)
	if lx == nil {
		return nil
	}
	pattern := c.Type == "pattern"
	singularOnly := pattern && strings.HasSuffix(c.ID, ":sg")
	contract := strings.HasPrefix(c.ID, "rule:")
	t := &FormationTable{Lemma: lx.Lemma, Rows: []FormationRow{}}
	endingsOnly := true
	for _, f := range s.B.FormsOf(lexemeID) {
		if f.ParadigmID != c.ModelParadigmID || f.Features.IsParticiple() || !at.Eligible(f) || (singularOnly && f.Features.Number != "singular") {
			continue
		}
		if t.Title == "" {
			key := strings.SplitN(f.ParadigmKey(), ".", 2)
			t.Title = lx.Lemma + " · " + content.TenseNames[key[0]] + " " + content.VoiceNames[key[1]]
		}
		row := FormationRow{PN: f.Features.PN(), Person: content.PersonNumberNames[f.Features.PN()], Pronouns: s.pronounViews(f.Features.PN()),
			Pieces: []BlockView{}, Surface: f.Citation, English: f.English[0], FormID: f.ID}
		// New: the forms this step introduces. A contraction rule introduces
		// no form; it shows how forms already known are spelled.
		if !contract {
			row.New = f.VoiceConceptID == c.ID
			for _, id := range f.ConceptIDs {
				row.New = row.New || id == c.ID
			}
		}
		// As on the verb's page: marked once its voice has been taught.
		if f.OwnVoice() && (f.VoiceConceptID == "" || con[f.VoiceConceptID]) {
			row.VoiceNote = content.VoiceNames[f.Features.Voice] + " in form"
		}
		if f.Decomposition.WholeForm {
			t.Whole = true
		} else {
			afterStem := contract // a contract verb shows its stem: the stem vowel is what contracts
			for _, b := range f.Decomposition.Blocks {
				if afterStem {
					row.Pieces = append(row.Pieces, BlockView{Kind: b.Kind, Text: b.Text, Label: b.Label})
					endingsOnly = endingsOnly && b.Kind == content.BlockEnding
				}
				afterStem = afterStem || b.Kind == content.BlockStem
			}
		}
		t.Rows = append(t.Rows, row)
	}
	if len(t.Rows) == 0 {
		return nil
	}
	switch {
	case t.Whole:
		// Whole words have no pieces to show, in any row.
		for i := range t.Rows {
			t.Rows[i].Pieces = []BlockView{}
		}
	case endingsOnly:
		t.Column = "Ending"
	default:
		t.Column = "Formation"
	}
	return t
}
