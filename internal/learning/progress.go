package learning

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/gamify"
	"github.com/leo-aa88/koinedidasko/internal/greek"
	"github.com/leo-aa88/koinedidasko/internal/mastery"
	"github.com/leo-aa88/koinedidasko/internal/store"
)

// TargetView is one tracked knowledge target.
type TargetView struct {
	ID       string    `json:"id"`
	Label    string    `json:"label"`
	Stage    int       `json:"stage"`
	Due      bool      `json:"due"`
	Weak     bool      `json:"weak"`
	Retained bool      `json:"retained"`
	DueAt    time.Time `json:"dueAt"`
	Tense    string    `json:"tense,omitempty"`
	LexemeID string    `json:"lexemeId,omitempty"`
}

// FilterOption is one review filter choice with its due/weak count.
type FilterOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// ReviewView is the review page: what is due, what is weak, and filters.
type ReviewView struct {
	Tracked       int            `json:"tracked"`
	Due           int            `json:"due"`
	Weak          int            `json:"weak"`
	Retained      int            `json:"retained"`
	Targets       []TargetView   `json:"targets"`
	Tenses        []FilterOption `json:"tenses"`
	Verbs         []FilterOption `json:"verbs"`
	CanPractice   bool           `json:"canPractice"`
	NextDueAt     *time.Time     `json:"nextDueAt,omitempty"`
	ActiveSession *ActiveSession `json:"activeSession,omitempty"`
}

// pieceTargetNames are the learner-facing names of the piece targets.
var pieceTargetNames = map[string]string{
	content.BlockPreverb: "The prefix", content.BlockAugment: "The augment", content.BlockReduplication: "Reduplication",
	content.BlockStem: "Finding the stem", content.BlockTense: "The tense marker", content.BlockVowel: "The connecting vowel",
	content.BlockEnding: "The personal ending", content.BlockParticiple: "The participle marker", content.BlockCase: "The case ending",
}

// tenseLabel names a tense of a review filter: "present", "present participle".
func tenseLabel(t string) string {
	bare, participle := strings.CutPrefix(t, content.PtcpPrefix)
	if participle {
		return content.TenseNames[bare] + " participle"
	}
	return content.TenseNames[bare]
}

func (s *Service) describeTarget(id string) (label, tense, lexeme string) {
	kind, rest, _ := strings.Cut(id, ":")
	switch kind {
	case "lex":
		if lx := s.B.Lexeme(rest); lx != nil {
			return "Meaning of " + lx.Lemma, "", rest
		}
	case "cell":
		if mood, t, _, ok := content.SplitKey(rest); ok && mood == content.MoodParticiple {
			return content.ParadigmTitle(rest) + " — gender, case and number together", content.PoolTense(mood, t), ""
		}
		p := strings.Split(rest, ".")
		if len(p) == 3 {
			return content.TenseNames[p[0]] + " " + content.VoiceNames[p[1]] + " — " + content.PersonNumberNames[p[2]], p[0], ""
		}
	case "tense":
		return "Recognising the " + content.TenseNames[rest], rest, ""
	case "mood":
		if name := content.MoodNames[rest]; name != "" {
			return "Recognising a " + name, "", ""
		}
	case "gender", "case":
		return "Recognising the " + rest + " of a participle", "", ""
	case "num":
		return "Recognising the " + rest + " of a participle", "", ""
	case "voice":
		return "Recognising the " + content.VoiceNames[rest] + " voice", "", ""
	case "ctx":
		if id == exercise.TargetContextVoice {
			return "Middle or passive? Reading a shared form in its verse", "", ""
		}
	case "pn":
		if name := content.PersonNumberNames[rest]; name != "" {
			return "Person and number: " + name, "", ""
		}
	case "piece":
		if name := pieceTargetNames[rest]; name != "" {
			return name, "", ""
		}
	}
	if c := s.B.Concept(id); c != nil {
		return c.Title, "", ""
	}
	return id, "", ""
}

func (s *Service) targets(ctx context.Context, userID uuid.UUID) ([]TargetView, error) {
	var rows []store.ReviewTarget
	if err := s.DB.WithContext(ctx).Where("user_id = ?", userID).Order("due_at, lapse_count DESC, target_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]TargetView, 0, len(rows))
	for _, r := range rows {
		st := mastery.State{Stage: r.Stage, DueAt: r.DueAt, LastReviewAt: r.LastReviewAt, LastResult: r.LastResult}
		tv := TargetView{ID: r.TargetID, Stage: r.Stage, Due: st.Due(now), Weak: st.Weak(), Retained: st.Retained(), DueAt: r.DueAt}
		tv.Label, tv.Tense, tv.LexemeID = s.describeTarget(r.TargetID)
		out = append(out, tv)
	}
	return out, nil
}

// Review returns due and weak targets with filter counts, optionally
// restricted by a filter (always intersected with what has been taught).
func (s *Service) Review(ctx context.Context, userID uuid.UUID, f exercise.Filter) (*ReviewView, error) {
	all, err := s.targets(ctx, userID)
	if err != nil {
		return nil, err
	}
	sc, err := s.scope(s.DB.WithContext(ctx), userID)
	if err != nil {
		return nil, err
	}
	v := &ReviewView{Targets: []TargetView{}, Tenses: []FilterOption{}, Verbs: []FilterOption{}}
	byTense, byVerb := map[string]int{}, map[string]int{}
	for _, t := range all {
		v.Tracked++
		if t.Retained {
			v.Retained++
		}
		if !t.Due && (v.NextDueAt == nil || t.DueAt.Before(*v.NextDueAt)) {
			due := t.DueAt
			v.NextDueAt = &due
		}
		if !t.Due && !t.Weak {
			continue
		}
		if t.Due {
			v.Due++
		}
		if t.Weak {
			v.Weak++
		}
		if t.Tense != "" {
			byTense[t.Tense]++
		}
		if t.LexemeID != "" {
			byVerb[t.LexemeID]++
		}
		if (f.Tense == "" || t.Tense == f.Tense) && (f.LexemeID == "" || t.LexemeID == f.LexemeID) && len(v.Targets) < 60 {
			v.Targets = append(v.Targets, t)
		}
	}
	for _, t := range s.Eng.Tenses(sc) {
		v.Tenses = append(v.Tenses, FilterOption{ID: t, Label: tenseLabel(t), Count: byTense[t]})
	}
	for i := range s.B.Lexemes {
		if lx := &s.B.Lexemes[i]; sc.Lexemes[lx.ID] {
			v.Verbs = append(v.Verbs, FilterOption{ID: lx.ID, Label: lx.Lemma, Count: byVerb[lx.ID]})
		}
	}
	v.CanPractice = len(s.Eng.EligibleForms(sc)) > 0
	if a, err := s.activeSession(s.DB.WithContext(ctx), userID); err != nil {
		return nil, err
	} else if a != nil {
		v.ActiveSession = &ActiveSession{ID: a.ID.String(), Kind: a.Kind}
		if a.LessonID != nil {
			v.ActiveSession.LessonID = *a.LessonID
		}
	}
	return v, nil
}

// SectionProgress separates exposure (verbs, lessons) from demonstrated
// retention (targets at stage 3 or above) for one section.
type SectionProgress struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	LessonsCompleted int    `json:"lessonsCompleted"`
	LessonsTotal     int    `json:"lessonsTotal"`
	VerbsIntroduced  int    `json:"verbsIntroduced"`
	VerbsTotal       int    `json:"verbsTotal"`
	Tracked          int    `json:"tracked"`
	Weak             int    `json:"weak"`
	Retained         int    `json:"retained"`
}

// AchievementView is one earned achievement.
type AchievementView struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	EarnedAt time.Time `json:"earnedAt"`
}

// ProgressView is the progress page.
type ProgressView struct {
	VerbsIntroduced  int               `json:"verbsIntroduced"`
	VerbsTotal       int               `json:"verbsTotal"`
	LessonsCompleted int               `json:"lessonsCompleted"`
	LessonsTotal     int               `json:"lessonsTotal"`
	Sections         []SectionProgress `json:"sections"`
	Tracked          int               `json:"tracked"`
	Due              int               `json:"due"`
	Weak             int               `json:"weak"`
	Retained         int               `json:"retained"`
	XP               int               `json:"xp"`
	Streak           int               `json:"streak"`
	LongestStreak    int               `json:"longestStreak"`
	SessionsToday    int               `json:"sessionsToday"`
	DailyGoal        int               `json:"dailyGoal"`
	Achievements     []AchievementView `json:"achievements"`
}

// Stats is the small summary shown with the account.
type Stats struct {
	XP            int `json:"xp"`
	Streak        int `json:"streak"`
	LongestStreak int `json:"longestStreak"`
	SessionsToday int `json:"sessionsToday"`
	Due           int `json:"due"`
	// PieceKinds lists, in display order, the kinds of verb piece (stem,
	// ending, augment …) that occur in what the learner has been taught up to
	// and including the lesson they are on. The interface shows its colour key
	// for these only, so a beginner is not shown pieces they have not met.
	PieceKinds []string `json:"pieceKinds"`
}

// pieceOrder is the order of the pieces in a Greek verb, left to right.
var pieceOrder = []string{"preverb", "augment", "reduplication", "stem", "tense", "vowel", "ending", "participle", "case"}

// pieceKinds returns the kinds of piece taught through the learner's current
// lesson: the first lesson not yet completed, or the last one when the course
// is finished. The answer depends only on that lesson's position, so it is
// computed once per position.
func (s *Service) pieceKinds(prog map[string]store.LessonProgress) []string {
	lessons := s.B.Lessons()
	if len(lessons) == 0 {
		return []string{}
	}
	at := len(lessons) - 1
	for i, ref := range lessons {
		if p, ok := prog[ref.Lesson.ID]; !ok || p.Status != LessonCompleted {
			at = i
			break
		}
	}
	if cached, ok := s.kindsAt.Load(at); ok {
		return cached.([]string)
	}
	lex, con := s.B.TaughtThrough(at)
	seen := map[string]bool{}
	for _, f := range s.Eng.EligibleForms(exercise.Scope{Lexemes: lex, Concepts: con}) {
		for _, b := range f.Decomposition.Blocks {
			seen[b.Kind] = true
		}
	}
	kinds := []string{}
	for _, k := range pieceOrder {
		if seen[k] {
			kinds = append(kinds, k)
		}
	}
	s.kindsAt.Store(at, kinds)
	return kinds
}

// Stats computes XP, streak and due count.
func (s *Service) Stats(ctx context.Context, user store.User) (Stats, error) {
	var st Stats
	db := s.DB.WithContext(ctx)
	if err := db.Model(&store.XPEvent{}).Where("user_id = ?", user.ID).Select("COALESCE(SUM(amount), 0)").Scan(&st.XP).Error; err != nil {
		return st, err
	}
	type day struct {
		D string
		N int
	}
	var days []day
	if err := db.Model(&store.ActivityDay{}).Where("user_id = ?", user.ID).Select("to_char(local_date, 'YYYY-MM-DD') AS d, session_count AS n").Scan(&days).Error; err != nil {
		return st, err
	}
	today := gamify.LocalDate(s.now(), user.Timezone)
	var dates []string
	for _, d := range days {
		dates = append(dates, d.D)
		if d.D == today {
			st.SessionsToday = d.N
		}
	}
	st.Streak, st.LongestStreak = gamify.Streak(dates, today)
	var due int64
	if err := db.Model(&store.ReviewTarget{}).Where("user_id = ? AND due_at <= ?", user.ID, s.now()).Count(&due).Error; err != nil {
		return st, err
	}
	st.Due = int(due)
	prog, err := s.progressMap(db, user.ID)
	if err != nil {
		return st, err
	}
	st.PieceKinds = s.pieceKinds(prog)
	return st, nil
}

// Progress returns the progress page for a learner.
func (s *Service) Progress(ctx context.Context, user store.User) (*ProgressView, error) {
	cur, err := s.Curriculum(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	all, err := s.targets(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	st, err := s.Stats(ctx, user)
	if err != nil {
		return nil, err
	}
	v := &ProgressView{VerbsIntroduced: cur.VerbsIntroduced, VerbsTotal: cur.VerbsTotal, XP: st.XP, Streak: st.Streak, LongestStreak: st.LongestStreak,
		SessionsToday: st.SessionsToday, DailyGoal: user.DailyGoal, Sections: []SectionProgress{}, Achievements: []AchievementView{}}
	bySection := map[string]*SectionProgress{}
	tenseSection := map[string]string{}
	for _, sec := range cur.Sections {
		v.LessonsCompleted += sec.LessonsCompleted
		v.LessonsTotal += sec.LessonsTotal
		v.Sections = append(v.Sections, SectionProgress{ID: sec.ID, Title: sec.Title, LessonsCompleted: sec.LessonsCompleted, LessonsTotal: sec.LessonsTotal,
			VerbsIntroduced: sec.VerbsIntroduced, VerbsTotal: sec.VerbsTotal})
		tenseSection[content.PoolTense(sec.Mood, sec.Tense)] = sec.ID
	}
	for i := range v.Sections {
		bySection[v.Sections[i].ID] = &v.Sections[i]
	}
	for _, t := range all {
		v.Tracked++
		if t.Due {
			v.Due++
		}
		if t.Weak {
			v.Weak++
		}
		if t.Retained {
			v.Retained++
		}
		secID := tenseSection[t.Tense]
		if lx := s.B.Lexeme(t.LexemeID); lx != nil && lx.Section-1 < len(s.B.Sections) {
			secID = s.B.Sections[lx.Section-1].ID
		}
		if sp := bySection[secID]; sp != nil {
			sp.Tracked++
			if t.Weak {
				sp.Weak++
			}
			if t.Retained {
				sp.Retained++
			}
		}
	}
	var ach []store.Achievement
	if err := s.DB.WithContext(ctx).Where("user_id = ?", user.ID).Order("earned_at").Find(&ach).Error; err != nil {
		return nil, err
	}
	for _, a := range ach {
		v.Achievements = append(v.Achievements, AchievementView{ID: a.AchievementID, Title: gamify.AchievementTitles[a.AchievementID], EarnedAt: a.EarnedAt})
	}
	return v, nil
}

// ---- verbs -----------------------------------------------------------------

// VerbSummary is one unlocked verb in the list.
type VerbSummary struct {
	ID      string `json:"id"`
	Lemma   string `json:"lemma"`
	Gloss   string `json:"gloss"`
	Section int    `json:"section"`
	NT      int    `json:"nt"`
}

// VerbList is a page of unlocked verbs.
type VerbList struct {
	Verbs []VerbSummary `json:"verbs"`
	Total int           `json:"total"`
}

// FormRow is one learned form in a paradigm table.
type FormRow struct {
	PN     string `json:"pn"`
	Person string `json:"person"`
	// Pronouns are the Greek nominative pronouns for this person and number
	// (third person: masculine, feminine, neuter).
	Pronouns []PronounView `json:"pronouns"`
	Surface  string        `json:"surface"`
	// VoiceNote marks a form whose voice differs from its table's
	// ("middle in form"), once the learner has been taught it.
	VoiceNote string `json:"voiceNote,omitempty"`
	English   string `json:"english"`
	Attested  bool   `json:"attested"`
	FormID    string `json:"formId"`
}

// PronounView is one subject pronoun of a forms-table row.
type PronounView struct {
	Form string `json:"form"`
	// Attested is false for a regular form that never occurs as a subject in
	// the pinned New Testament (αὐταί); Note then says so.
	Attested bool   `json:"attested"`
	Note     string `json:"note,omitempty"`
}

func (s *Service) pronounViews(pn string) []PronounView {
	out := []PronounView{}
	for _, p := range s.B.SubjectPronouns(pn) {
		out = append(out, PronounView{Form: p.Form, Attested: p.Attested, Note: p.Note})
	}
	return out
}

// ParadigmView is one learned paradigm of a verb.
type ParadigmView struct {
	Key   string    `json:"key"`
	Title string    `json:"title"`
	Note  string    `json:"note,omitempty"`
	Forms []FormRow `json:"forms"`
	// Nominal holds the forms of a participle, which have no persons; Forms
	// is then empty.
	Nominal *NominalTable `json:"nominal,omitempty"`
}

// VerbDetail is a verb's card with the forms taught so far, and only those.
type VerbDetail struct {
	Card      *LexemeCard    `json:"card"`
	Paradigms []ParadigmView `json:"paradigms"`
	// Hidden counts paradigms that exist but are not yet taught.
	Hidden int `json:"hidden"`
}

// Verbs lists introduced verbs, filtered by a Greek or English query.
func (s *Service) Verbs(ctx context.Context, userID uuid.UUID, query string, page, perPage int) (*VerbList, error) {
	sc, err := s.scope(s.DB.WithContext(ctx), userID)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	qg := greek.LetterKey(q)
	var all []VerbSummary
	for i := range s.B.Lexemes {
		lx := &s.B.Lexemes[i]
		if !sc.Lexemes[lx.ID] {
			continue
		}
		match := q == "" || strings.Contains(greek.LetterKey(lx.Lemma), qg)
		for _, g := range lx.Glosses {
			match = match || strings.Contains(strings.ToLower(g), q)
		}
		if match {
			all = append(all, VerbSummary{ID: lx.ID, Lemma: lx.Lemma, Gloss: lx.Glosses[0], Section: lx.Section, NT: lx.Frequency.NT.Count})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Section < all[j].Section })
	out := &VerbList{Total: len(all), Verbs: []VerbSummary{}}
	if start := (page - 1) * perPage; start < len(all) {
		end := start + perPage
		if end > len(all) {
			end = len(all)
		}
		out.Verbs = all[start:end]
	}
	return out, nil
}

// Verb returns one unlocked verb with its learned forms. A verb that has
// not been introduced is reported as not found.
func (s *Service) Verb(ctx context.Context, userID uuid.UUID, id string) (*VerbDetail, error) {
	sc, err := s.scope(s.DB.WithContext(ctx), userID)
	if err != nil {
		return nil, err
	}
	lx := s.B.Lexeme(id)
	if lx == nil || !sc.Lexemes[id] {
		return nil, fail(CodeNotFound, "No such verb in your vocabulary yet.")
	}
	d := &VerbDetail{Card: s.Card(lx), Paradigms: []ParadigmView{}}
	seen := map[string]int{}
	hidden := map[string]bool{}
	participles := map[int]map[content.Nominal]NominalCellView{}
	for _, f := range s.B.FormsOf(id) {
		if !sc.Eligible(f) {
			hidden[f.ParadigmID] = true
			continue
		}
		idx, ok := seen[f.ParadigmID]
		if !ok {
			idx = len(d.Paradigms)
			seen[f.ParadigmID] = idx
			// A paradigm is one table under its own tense and voice, even when a
			// form or two inside it has a voice of its own (εἰμί's imperfect).
			d.Paradigms = append(d.Paradigms, ParadigmView{Key: f.ParadigmKey(), Title: content.ParadigmTitle(f.ParadigmKey()),
				Note: f.Decomposition.Note, Forms: []FormRow{}})
		}
		if f.Features.IsParticiple() {
			if participles[idx] == nil {
				participles[idx] = map[content.Nominal]NominalCellView{}
			}
			n, cell := nominalCell(f)
			participles[idx][n] = cell
			continue
		}
		row := FormRow{PN: f.Features.PN(), Person: content.PersonNumberNames[f.Features.PN()], Pronouns: s.pronounViews(f.Features.PN()), Surface: f.Citation,
			English: f.English[0], Attested: f.Provenance.Kind == "attested", FormID: f.ID}
		// Such a form is marked once its voice has been taught.
		if f.OwnVoice() && (f.VoiceConceptID == "" || sc.Concepts[f.VoiceConceptID]) {
			row.VoiceNote = content.VoiceNames[f.Features.Voice] + " in form"
		}
		d.Paradigms[idx].Forms = append(d.Paradigms[idx].Forms, row)
	}
	for idx, cells := range participles {
		d.Paradigms[idx].Nominal = newNominalTable(d.Paradigms[idx].Title, cells)
	}
	for p := range hidden {
		if _, ok := seen[p]; !ok {
			d.Hidden++
		}
	}
	return d, nil
}

// Form returns the worked view of one learned form.
func (s *Service) Form(ctx context.Context, userID uuid.UUID, formID string) (*WorkedView, error) {
	sc, err := s.scope(s.DB.WithContext(ctx), userID)
	if err != nil {
		return nil, err
	}
	f := s.B.Form(formID)
	if f == nil || !sc.Eligible(f) {
		return nil, fail(CodeNotFound, "No such form among those you have learned.")
	}
	return s.Worked(f), nil
}
