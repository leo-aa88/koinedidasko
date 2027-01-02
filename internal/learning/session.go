package learning

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/gamify"
	"github.com/leo-aa88/koinedidasko/internal/mastery"
	"github.com/leo-aa88/koinedidasko/internal/store"
)

// FeedbackView is what a learner sees after answering. It is stored with the
// attempt so that a reload shows exactly the same feedback until Continue.
type FeedbackView struct {
	Correct         bool            `json:"correct"`
	AccentOnly      bool            `json:"accentOnly"`
	Fields          map[string]bool `json:"fields,omitempty"`
	CorrectAnswer   string          `json:"correctAnswer"`
	Explanation     string          `json:"explanation"`
	Diagnostic      string          `json:"diagnostic,omitempty"`
	Worked          *WorkedView     `json:"worked,omitempty"`
	Translation     string          `json:"translation,omitempty"`
	TranslationNote string          `json:"translationNote,omitempty"`
	Independent     bool            `json:"independent"`
	XPAwarded       int             `json:"xpAwarded"`
	RetryLater      bool            `json:"retryLater"`
}

// ItemView is the current item as the client may see it.
type ItemView struct {
	ID       string          `json:"id"`
	Position int             `json:"position"`
	Remedial bool            `json:"remedial"`
	Prompt   exercise.Prompt `json:"prompt"`
	HintUsed bool            `json:"hintUsed"`
	Hint     string          `json:"hint,omitempty"`
	Feedback *FeedbackView   `json:"feedback,omitempty"`
}

// SummaryView closes a session.
type SummaryView struct {
	Scored             int     `json:"scored"`
	IndependentCorrect int     `json:"independentCorrect"`
	Score              float64 `json:"score"`
	XPEarned           int     `json:"xpEarned"`
	// AccuracyBonus is the XP this session added for 90% or more (0 if none,
	// or if the lesson's bonus was already paid). It is part of XPEarned.
	AccuracyBonus   int             `json:"accuracyBonus"`
	Checkpoint      *CheckpointView `json:"checkpoint,omitempty"`
	LessonCompleted bool            `json:"lessonCompleted"`
	NextLessonID    string          `json:"nextLessonId,omitempty"`
	StreakCredited  bool            `json:"streakCredited"`
	Streak          int             `json:"streak"`
	NewAchievements []string        `json:"newAchievements"`
}

// SessionView is the authoritative state of a session.
type SessionView struct {
	ID          string       `json:"id"`
	Kind        string       `json:"kind" enum:"lesson,review,practice"`
	Status      string       `json:"status" enum:"active,completed,abandoned"`
	LessonID    string       `json:"lessonId,omitempty"`
	LessonTitle string       `json:"lessonTitle,omitempty"`
	Position    int          `json:"position"`
	Total       int          `json:"total"`
	Item        *ItemView    `json:"item,omitempty"`
	Summary     *SummaryView `json:"summary,omitempty"`
	// Stale: the session was planned under an earlier content version. Its
	// snapshots still grade correctly; the client may offer a restart.
	Stale bool `json:"stale"`
}

// StartInput requests a session.
type StartInput struct {
	Kind     string
	LessonID string
	Filter   exercise.Filter
}

var idemKeyRE = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

func (s *Service) lockUser(tx *gorm.DB, userID uuid.UUID) error {
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&store.User{}, "id = ?", userID).Error
}

// dueTargets returns the learner's due targets, then weak ones, most urgent first.
func (s *Service) dueTargets(db *gorm.DB, userID uuid.UUID, includeWeak bool) ([]string, error) {
	var rows []store.ReviewTarget
	q := db.Where("user_id = ?", userID)
	if includeWeak {
		q = q.Where("due_at <= ? OR stage <= 1 OR last_result = ?", s.now(), mastery.ResultWrong)
	} else {
		q = q.Where("due_at <= ?", s.now())
	}
	if err := q.Order("due_at, lapse_count DESC, target_id").Limit(60).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.TargetID)
	}
	return out, nil
}

// Start creates a session, or resumes the active one when it is the same
// kind and lesson. A learner has at most one active session.
func (s *Service) Start(ctx context.Context, userID uuid.UUID, in StartInput) (*SessionView, error) {
	if ok, err := s.Limit(ctx, "session", userID.String(), 40, 15*time.Minute); err != nil {
		return nil, err
	} else if !ok {
		return nil, fail(CodeRateLimited, "Too many sessions started. Please wait a few minutes.")
	}
	var id uuid.UUID
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.lockUser(tx, userID); err != nil {
			return err
		}
		if a, err := s.activeSession(tx, userID); err != nil {
			return err
		} else if a != nil {
			same := a.Kind == in.Kind && ((a.LessonID == nil && in.LessonID == "") || (a.LessonID != nil && *a.LessonID == in.LessonID))
			if !same {
				return fail(CodeConflict, "You have an unfinished session. Resume it or end it first.")
			}
			id = a.ID
			return nil
		}
		sc, err := s.scope(tx, userID)
		if err != nil {
			return err
		}
		pin := exercise.PlanInput{Scope: sc, Seed: s.Seed(), Filter: in.Filter}
		sess := store.LearningSession{ID: uuid.New(), UserID: userID, Kind: in.Kind, ContentVersion: s.B.Manifest.ContentVersion,
			Seed: pin.Seed, Status: store.StatusActive, CreatedAt: s.now()}
		switch in.Kind {
		case store.SessionLesson:
			ref, prog, _, err := s.lessonForUser(tx, userID, in.LessonID)
			if err != nil {
				return err
			}
			steps, err := s.stepsFor(tx, userID, ref, prog)
			if err != nil {
				return err
			}
			for _, st := range steps {
				if !st.Seen {
					return fail(CodeForbidden, "Work through the lesson’s steps before practising.")
				}
			}
			var n int64
			if err := tx.Model(&store.LearningSession{}).Where("user_id = ? AND lesson_id = ?", userID, ref.Lesson.ID).Count(&n).Error; err != nil {
				return err
			}
			pin.Lesson, pin.Attempt = ref, int(n)
			if pin.Due, err = s.dueTargets(tx, userID, false); err != nil {
				return err
			}
			if pin.Focus, err = s.strugglingTargets(tx, userID); err != nil {
				return err
			}
			sess.LessonID = &ref.Lesson.ID
		case store.SessionReview, store.SessionPractice:
			if in.Filter.Tense != "" && !content.KnownPoolTense(in.Filter.Tense) {
				return fail(CodeInvalid, "Unknown tense filter.")
			}
			if in.Filter.LexemeID != "" && !sc.Lexemes[in.Filter.LexemeID] {
				return fail(CodeForbidden, "You have not learned that verb yet.")
			}
			if pin.Due, err = s.dueTargets(tx, userID, true); err != nil {
				return err
			}
			if in.Kind == store.SessionReview && len(s.filterTargets(pin.Due, in.Filter)) == 0 {
				return fail(CodeInvalid, "Nothing is due for review right now. You can start an optional practice session instead.")
			}
			pin.Due = s.filterTargets(pin.Due, in.Filter)
			if pin.Focus, err = s.strugglingTargets(tx, userID); err != nil {
				return err
			}
			pin.Focus = s.filterTargets(pin.Focus, in.Filter)
			sess.Filters, _ = json.Marshal(in.Filter)
		default:
			return fail(CodeInvalid, "Unknown session kind.")
		}
		// The verses this learner met lately, so that verse questions prefer
		// ones they have not seen. A regular lesson shows at most its own
		// fixed verse and has no use for the list.
		if ref := pin.Lesson; ref == nil || ref.Lesson.Kind == content.LessonCapstone || ref.Lesson.Kind == content.LessonChallenge {
			if pin.Seen, err = s.recentVerses(tx, userID); err != nil {
				return err
			}
		}
		plan, err := s.Eng.Plan(pin)
		if err != nil {
			return fail(CodeInvalid, "No practice is available yet: "+err.Error())
		}
		if err := tx.Create(&sess).Error; err != nil {
			return err
		}
		for i, pl := range plan {
			if err := s.insertItem(tx, sess.ID, i, pl.Item, nil); err != nil {
				return err
			}
		}
		if in.Kind == store.SessionLesson {
			row := store.LessonProgress{UserID: userID, LessonID: in.LessonID, ContentVersion: sess.ContentVersion, Status: LessonInProgress, SeenSteps: []string{}, StartedAt: s.now()}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
				return err
			}
		}
		id = sess.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Session(ctx, userID, id.String())
}

// strugglingTargets returns the dimensions the learner is having trouble
// with: a kind of piece, a person and number, a tense, a voice, or a
// participle's gender, case or number (ADR 0019), whose last
// unaided answer was a miss, or that has lapsed repeatedly and is still at
// the bottom of the ladder. These span verbs, so the planner can practise
// each on several verbs; a verb or a single ending cell is not a dimension.
func (s *Service) strugglingTargets(db *gorm.DB, userID uuid.UUID) ([]string, error) {
	var ids []string
	err := db.Model(&store.ReviewTarget{}).
		Where("user_id = ?", userID).
		Where("target_id LIKE 'piece:%' OR target_id LIKE 'pn:%' OR target_id LIKE 'tense:%' OR target_id LIKE 'voice:%' "+
			"OR target_id LIKE 'mood:%' OR target_id LIKE 'gender:%' OR target_id LIKE 'case:%' OR target_id LIKE 'num:%'").
		Where("last_result = ? OR (lapse_count >= 2 AND stage <= 1)", mastery.ResultWrong).
		Order("lapse_count DESC, due_at, target_id").Limit(3).Pluck("target_id", &ids).Error
	return ids, err
}

// filterTargets keeps the targets a review filter allows.
func (s *Service) filterTargets(targets []string, f exercise.Filter) []string {
	if f.Tense == "" && f.LexemeID == "" {
		return targets
	}
	var out []string
	for _, t := range targets {
		kind, rest, _ := strings.Cut(t, ":")
		switch kind {
		case "lex":
			if f.Tense == "" && rest == f.LexemeID {
				out = append(out, t)
			}
		case "cell", "tense":
			if f.Tense != "" && strings.HasPrefix(rest, f.Tense) {
				out = append(out, t)
			} else if f.Tense == "" {
				out = append(out, t)
			}
		case "mood", "gender", "case", "num", "pn":
			// A dimension of one kind of form only.
			if f.Tense == "" || strings.HasPrefix(f.Tense, content.PtcpPrefix) == (kind != "pn" && rest != content.MoodIndicative) {
				out = append(out, t)
			}
		default:
			out = append(out, t)
		}
	}
	return out
}

func (s *Service) insertItem(tx *gorm.DB, sessionID uuid.UUID, pos int, it *exercise.Item, remedialFor *uuid.UUID) error {
	raw, err := json.Marshal(it)
	if err != nil {
		return err
	}
	return tx.Create(&store.SessionItem{ID: uuid.New(), SessionID: sessionID, Position: pos, TemplateID: it.Kind, ItemKey: it.Key,
		Snapshot: raw, State: store.ItemPending, Remedial: remedialFor != nil, RemedialFor: remedialFor}).Error
}

// loadSession fetches a session the user owns; a foreign or unknown id is
// indistinguishable (404). With lock it takes the row lock that serialises
// every state change of the session.
func (s *Service) loadSession(tx *gorm.DB, userID uuid.UUID, id string, lock bool) (*store.LearningSession, error) {
	sid, err := uuid.Parse(id)
	if err != nil {
		return nil, fail(CodeNotFound, "No such session.")
	}
	q := tx.Where("id = ? AND user_id = ?", sid, userID)
	if lock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var sess store.LearningSession
	if err := q.First(&sess).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fail(CodeNotFound, "No such session.")
	} else if err != nil {
		return nil, err
	}
	return &sess, nil
}

func (s *Service) loadItem(tx *gorm.DB, sess *store.LearningSession, itemID string) (*store.SessionItem, *exercise.Item, error) {
	iid, err := uuid.Parse(itemID)
	if err != nil {
		return nil, nil, fail(CodeNotFound, "No such item.")
	}
	var row store.SessionItem
	if err := tx.Where("id = ? AND session_id = ?", iid, sess.ID).First(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, fail(CodeNotFound, "No such item.")
	} else if err != nil {
		return nil, nil, err
	}
	var it exercise.Item
	if err := json.Unmarshal(row.Snapshot, &it); err != nil {
		return nil, nil, err
	}
	return &row, &it, nil
}

// Session returns the authoritative state: the current safe prompt, or the
// saved feedback awaiting Continue, or the final summary.
func (s *Service) Session(ctx context.Context, userID uuid.UUID, id string) (*SessionView, error) {
	return s.view(s.DB.WithContext(ctx), userID, id)
}

func (s *Service) view(db *gorm.DB, userID uuid.UUID, id string) (*SessionView, error) {
	sess, err := s.loadSession(db, userID, id, false)
	if err != nil {
		return nil, err
	}
	var total int64
	if err := db.Model(&store.SessionItem{}).Where("session_id = ?", sess.ID).Count(&total).Error; err != nil {
		return nil, err
	}
	v := &SessionView{ID: sess.ID.String(), Kind: sess.Kind, Status: sess.Status, Position: sess.CurrentPosition, Total: int(total),
		Stale: sess.ContentVersion != s.B.Manifest.ContentVersion}
	if sess.LessonID != nil {
		v.LessonID = *sess.LessonID
		if ref := s.B.Lesson(*sess.LessonID); ref != nil {
			v.LessonTitle = ref.Lesson.Title
		}
	}
	switch sess.Status {
	case store.StatusCompleted:
		var sum SummaryView
		if len(sess.CheckpointResult) > 0 && json.Unmarshal(sess.CheckpointResult, &sum) == nil {
			v.Summary = &sum
		}
	case store.StatusActive:
		var row store.SessionItem
		if err := db.Where("session_id = ? AND position = ?", sess.ID, sess.CurrentPosition).First(&row).Error; err != nil {
			return nil, err
		}
		var it exercise.Item
		if err := json.Unmarshal(row.Snapshot, &it); err != nil {
			return nil, err
		}
		iv := &ItemView{ID: row.ID.String(), Position: row.Position, Remedial: row.Remedial, Prompt: it.Prompt, HintUsed: row.HintUsed}
		if row.HintUsed {
			iv.Hint = it.Hint
		}
		if row.State == store.ItemAnswered {
			var att store.Attempt
			if err := db.Where("session_item_id = ?", row.ID).First(&att).Error; err != nil {
				return nil, err
			}
			var fb FeedbackView
			if err := json.Unmarshal(att.Result, &fb); err != nil {
				return nil, err
			}
			iv.Feedback = &fb
		}
		v.Item = iv
	}
	return v, nil
}

// Hint reveals the item's scaffold and records that it was used: a hinted
// answer is never independent evidence. Idempotent.
func (s *Service) Hint(ctx context.Context, userID uuid.UUID, sessionID, itemID string) (*SessionView, error) {
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sess, err := s.loadSession(tx, userID, sessionID, true)
		if err != nil {
			return err
		}
		row, _, err := s.loadItem(tx, sess, itemID)
		if err != nil {
			return err
		}
		if sess.Status != store.StatusActive || row.Position != sess.CurrentPosition {
			return fail(CodeConflict, "This is no longer the current question.")
		}
		if row.State != store.ItemPending {
			return nil // already answered: the hint changes nothing
		}
		return tx.Model(row).Update("hint_used", true).Error
	})
	if err != nil {
		return nil, err
	}
	return s.Session(ctx, userID, sessionID)
}

func responseHash(r exercise.Response) string {
	raw, _ := json.Marshal(r) // struct order and sorted map keys: canonical
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// Answer grades a response against the server-side snapshot and, in the
// same transaction, appends the immutable attempt and evidence, updates the
// review schedule, awards XP and schedules a later remedial item after a
// miss. Repeating the same response is idempotent; a different response to
// an answered item, or a reused idempotency key, is a conflict.
func (s *Service) Answer(ctx context.Context, userID uuid.UUID, sessionID, itemID string, resp exercise.Response, idemKey string) (*SessionView, error) {
	if !idemKeyRE.MatchString(idemKey) {
		return nil, fail(CodeInvalid, "A valid idempotency key is required.")
	}
	if ok, err := s.Limit(ctx, "answer", userID.String(), 900, 15*time.Minute); err != nil {
		return nil, err
	} else if !ok {
		return nil, fail(CodeRateLimited, "Too many answers in a short time. Please wait a moment.")
	}
	hash := responseHash(resp)
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sess, err := s.loadSession(tx, userID, sessionID, true)
		if err != nil {
			return err
		}
		row, it, err := s.loadItem(tx, sess, itemID)
		if err != nil {
			return err
		}
		var prior store.Attempt
		switch err := tx.Where("session_item_id = ?", row.ID).First(&prior).Error; {
		case err == nil:
			if prior.ResponseHash == hash {
				return nil // same answer again: return the saved state
			}
			return fail(CodeConflict, "This question was already answered with a different response.")
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		}
		if sess.Status != store.StatusActive {
			return fail(CodeConflict, "This session is no longer active.")
		}
		if row.Position != sess.CurrentPosition {
			return fail(CodeConflict, "This is no longer the current question.")
		}
		var reused int64
		if err := tx.Model(&store.Attempt{}).Where("user_id = ? AND idempotency_key = ?", userID, idemKey).Count(&reused).Error; err != nil {
			return err
		} else if reused > 0 {
			return fail(CodeConflict, "This idempotency key was already used for another answer.")
		}
		if err := exercise.Validate(it, resp); err != nil {
			return fail(CodeInvalid, err.Error())
		}
		res := exercise.Grade(it, resp)
		now := s.now()
		independent := res.Correct && !row.HintUsed && !row.Remedial
		fb := FeedbackView{Correct: res.Correct, AccentOnly: res.AccentOnly, Fields: res.Fields, CorrectAnswer: it.Feedback.Correct,
			Explanation: it.Feedback.Explanation, Diagnostic: res.Diagnostic, Translation: it.Feedback.Translation, TranslationNote: it.Feedback.Note,
			Independent: independent, Worked: s.Worked(s.B.Form(it.FormID))}
		att := store.Attempt{ID: uuid.New(), SessionItemID: row.ID, UserID: userID, IdempotencyKey: idemKey, ResponseHash: hash,
			HintUsed: row.HintUsed, FirstAttempt: !row.Remedial, Correct: res.Correct, CreatedAt: now}
		att.Answer, _ = json.Marshal(resp)

		// XP: only distinct first-attempt items earn anything; a remedial
		// retry never does.
		if !row.Remedial {
			fb.XPAwarded = gamify.XPScoredOther
			if independent {
				fb.XPAwarded = gamify.XPIndependentCorrect
			}
			if _, err := s.awardXP(tx, userID, "item:"+row.ID.String(), fb.XPAwarded, "item", now); err != nil {
				return err
			}
		}
		// A miss schedules one guided retry later in the session.
		if !res.Correct && !row.Remedial {
			added, err := s.addRemedial(tx, sess, row, it, res)
			if err != nil {
				return err
			}
			fb.RetryLater = added
		}
		if att.Result, err = json.Marshal(fb); err != nil {
			return err
		}
		if err := tx.Create(&att).Error; err != nil {
			return err
		}
		if err := s.applyEvidence(tx, sess, row, &att, res, now); err != nil {
			return err
		}
		return tx.Model(row).Update("state", store.ItemAnswered).Error
	})
	if err != nil {
		return nil, err
	}
	return s.Session(ctx, userID, sessionID)
}

// awardXP records an XP event once per key. It reports whether this call
// created it: an award already made (the lesson XP of an earlier pass) is
// left alone and is not something the current session earned.
func (s *Service) awardXP(tx *gorm.DB, userID uuid.UUID, key string, amount int, source string, now time.Time) (bool, error) {
	res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&store.XPEvent{UserID: userID, EventKey: key, Amount: amount, Source: source, CreatedAt: now})
	return res.Error == nil && res.RowsAffected == 1, res.Error
}

const maxRemedial = 4

// Recency of verses is read from the learner's latest sessions only: a fixed
// number of session rows, found newest first through the index on (user,
// created), and the verse questions of those sessions. The cost does not
// grow with the learner's history.
const (
	recentVerseSessions = 40
	recentVerseLimit    = 400
)

// recentVerses returns the canonical references ("ROM 1:9") of the verses
// the learner met in their latest sessions, newest first, without
// repetition. A verse question records its passage in its item key, so
// nothing is stored for this and no snapshot is opened.
func (s *Service) recentVerses(tx *gorm.DB, userID uuid.UUID) ([]string, error) {
	var sessions []uuid.UUID
	if err := tx.Model(&store.LearningSession{}).Where("user_id = ?", userID).Order("created_at DESC").Limit(recentVerseSessions).Pluck("id", &sessions).Error; err != nil {
		return nil, err
	}
	if len(sessions) == 0 {
		return nil, nil
	}
	var items []store.SessionItem
	if err := tx.Select("session_id", "position", "item_key").Where("session_id IN ? AND item_key LIKE ?", sessions, "nt%").Find(&items).Error; err != nil {
		return nil, err
	}
	age := map[uuid.UUID]int{}
	for i, id := range sessions {
		age[id] = i
	}
	sort.Slice(items, func(i, j int) bool {
		if a, b := age[items[i].SessionID], age[items[j].SessionID]; a != b {
			return a < b
		}
		return items[i].Position > items[j].Position
	})
	var out []string
	seen := map[string]bool{}
	for _, it := range items {
		ps := s.B.Passage(exercise.PassageOfKey(it.ItemKey))
		if ps == nil {
			continue
		}
		for _, ref := range ps.Verses {
			if !seen[ref] && len(out) < recentVerseLimit {
				seen[ref] = true
				out = append(out, ref)
			}
		}
	}
	return out, nil
}

func (s *Service) addRemedial(tx *gorm.DB, sess *store.LearningSession, row *store.SessionItem, it *exercise.Item, res exercise.Result) (bool, error) {
	var items []store.SessionItem
	if err := tx.Select("id", "item_key", "position", "remedial").Where("session_id = ?", sess.ID).Find(&items).Error; err != nil {
		return false, err
	}
	var keys []string
	n, last := 0, 0
	for _, x := range items {
		keys = append(keys, x.ItemKey)
		if x.Remedial {
			n++
		}
		if x.Position > last {
			last = x.Position
		}
	}
	if n >= maxRemedial {
		return false, nil
	}
	var wrong []string
	for _, o := range res.Outcomes {
		if !o.Correct {
			wrong = append(wrong, o.Target)
		}
	}
	sc, err := s.scope(tx, sess.UserID)
	if err != nil {
		return false, err
	}
	var seen []string
	if it.PassageID != "" { // only a verse question is retried on another verse
		if seen, err = s.recentVerses(tx, sess.UserID); err != nil {
			return false, err
		}
	}
	// The retry belongs to the session: for a lesson it stays inside the
	// lesson's grammatical scope, whatever else the learner knows.
	var lesson *content.LessonRef
	if sess.LessonID != nil {
		lesson = s.B.Lesson(*sess.LessonID)
	}
	// A review's retry stays inside the filter the learner chose for it.
	var filter exercise.Filter
	if len(sess.Filters) > 0 {
		if err := json.Unmarshal(sess.Filters, &filter); err != nil {
			return false, err
		}
	}
	rem, ok := s.Eng.Remedial(it, wrong, sc, lesson, filter, sess.Seed+int64(row.Position)+1, keys, seen)
	if !ok {
		return false, nil
	}
	return true, s.insertItem(tx, sess.ID, last+1, rem, &row.ID)
}

// applyEvidence records one immutable evidence row per tested target and
// moves the review schedule (TDD §7.1). Only targets the item actually
// tested receive evidence; remedial items never move the schedule.
func (s *Service) applyEvidence(tx *gorm.DB, sess *store.LearningSession, row *store.SessionItem, att *store.Attempt, res exercise.Result, now time.Time) error {
	done := map[string]bool{}
	for _, o := range res.Outcomes {
		if done[o.Target] {
			continue
		}
		done[o.Target] = true
		ev := store.TargetEvidence{AttemptID: att.ID, TargetID: o.Target, SessionID: sess.ID, UserID: sess.UserID,
			Outcome: map[bool]string{true: "correct", false: "wrong"}[o.Correct], Hinted: row.HintUsed, Independent: !row.HintUsed && !row.Remedial, CreatedAt: now}
		if !row.Remedial {
			var seen, wrong int64
			base := tx.Model(&store.TargetEvidence{}).Where("session_id = ? AND target_id = ?", sess.ID, o.Target)
			if err := base.Count(&seen).Error; err != nil {
				return err
			}
			if err := tx.Model(&store.TargetEvidence{}).Where("session_id = ? AND target_id = ? AND outcome = 'wrong'", sess.ID, o.Target).Count(&wrong).Error; err != nil {
				return err
			}
			var rt store.ReviewTarget
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ? AND target_id = ?", sess.UserID, o.Target).First(&rt).Error
			st := mastery.New(now)
			if err == nil {
				st = mastery.State{Stage: rt.Stage, DueAt: rt.DueAt, LastReviewAt: rt.LastReviewAt, LastResult: rt.LastResult,
					IndependentCorrect: rt.IndependentCorrect, IndependentWrong: rt.IndependentWrong, LapseCount: rt.LapseCount}
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			next, promoted := mastery.Apply(st, mastery.Event{Correct: o.Correct, Independent: ev.Independent, SeenInSession: seen > 0, WrongInSession: wrong > 0}, now)
			ev.StageChanged = promoted
			rt = store.ReviewTarget{UserID: sess.UserID, TargetID: o.Target, Stage: next.Stage, DueAt: next.DueAt, LastReviewAt: next.LastReviewAt,
				LastResult: next.LastResult, IndependentCorrect: next.IndependentCorrect, IndependentWrong: next.IndependentWrong,
				LapseCount: next.LapseCount, ContentVersion: s.B.Manifest.ContentVersion}
			if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "target_id"}}, UpdateAll: true}).
				Omit("User").Create(&rt).Error; err != nil {
				return err
			}
		}
		if err := tx.Omit("Attempt").Create(&ev).Error; err != nil {
			return err
		}
	}
	return nil
}

// Continue acknowledges the feedback of the current item and advances. On
// the last item it finalises the session atomically. Repeating it returns
// the resulting state and can never skip an item.
func (s *Service) Continue(ctx context.Context, userID uuid.UUID, sessionID, itemID string) (*SessionView, error) {
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sess, err := s.loadSession(tx, userID, sessionID, true)
		if err != nil {
			return err
		}
		row, _, err := s.loadItem(tx, sess, itemID)
		if err != nil {
			return err
		}
		if row.State == store.ItemDone {
			return nil // already advanced: idempotent
		}
		if sess.Status != store.StatusActive || row.Position != sess.CurrentPosition {
			return fail(CodeConflict, "This is no longer the current question.")
		}
		if row.State != store.ItemAnswered {
			return fail(CodeConflict, "Answer the question before continuing.")
		}
		if err := tx.Model(row).Update("state", store.ItemDone).Error; err != nil {
			return err
		}
		var total int64
		if err := tx.Model(&store.SessionItem{}).Where("session_id = ?", sess.ID).Count(&total).Error; err != nil {
			return err
		}
		sess.CurrentPosition++
		if int64(sess.CurrentPosition) < total {
			return tx.Model(sess).Update("current_position", sess.CurrentPosition).Error
		}
		return s.finalize(tx, sess)
	})
	if err != nil {
		return nil, err
	}
	return s.Session(ctx, userID, sessionID)
}

// Abandon ends an active session explicitly. Completed attempts and their
// evidence are kept.
func (s *Service) Abandon(ctx context.Context, userID uuid.UUID, sessionID string) (*SessionView, error) {
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sess, err := s.loadSession(tx, userID, sessionID, true)
		if err != nil {
			return err
		}
		if sess.Status != store.StatusActive {
			return nil
		}
		now := s.now()
		return tx.Model(sess).Updates(map[string]any{"status": store.StatusAbandoned, "completed_at": now}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.Session(ctx, userID, sessionID)
}

func (s *Service) finalize(tx *gorm.DB, sess *store.LearningSession) error {
	now := s.now()
	var rows []store.SessionItem
	if err := tx.Where("session_id = ?", sess.ID).Order("position").Find(&rows).Error; err != nil {
		return err
	}
	var atts []store.Attempt
	if err := tx.Where("session_item_id IN (?)", tx.Model(&store.SessionItem{}).Select("id").Where("session_id = ?", sess.ID)).Find(&atts).Error; err != nil {
		return err
	}
	attBy := map[uuid.UUID]store.Attempt{}
	for _, a := range atts {
		attBy[a.SessionItemID] = a
	}
	var outcomes []ItemOutcome
	sum := SummaryView{NewAchievements: []string{}}
	unhinted := 0
	var xpKeys []string
	for _, r := range rows {
		var it exercise.Item
		if err := json.Unmarshal(r.Snapshot, &it); err != nil {
			return err
		}
		a := attBy[r.ID]
		o := ItemOutcome{Kind: it.Kind, Mode: it.Mode, ConceptIDs: it.ConceptIDs, Remedial: r.Remedial, Hinted: a.HintUsed, Correct: a.Correct}
		if a.Correct {
			for _, ev := range it.Evidence {
				o.Targets = append(o.Targets, ev.Target)
			}
		}
		outcomes = append(outcomes, o)
		if !r.Remedial {
			sum.Scored++
			xpKeys = append(xpKeys, "item:"+r.ID.String())
			if !a.HintUsed {
				unhinted++
			}
			if o.Independent() {
				sum.IndependentCorrect++
			}
		}
	}
	if sum.Scored > 0 {
		sum.Score = float64(sum.IndependentCorrect) / float64(sum.Scored)
	}
	grant := func(id string) error {
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&store.Achievement{UserID: sess.UserID, AchievementID: id, EarnedAt: now})
		if res.Error == nil && res.RowsAffected == 1 {
			sum.NewAchievements = append(sum.NewAchievements, gamify.AchievementTitles[id])
		}
		return res.Error
	}
	if sess.Kind == store.SessionLesson && sess.LessonID != nil {
		ref := s.B.Lesson(*sess.LessonID)
		if ref != nil {
			cp := Evaluate(s.B, ref.Lesson, outcomes)
			sum.Checkpoint = &cp
			row := store.LessonProgress{UserID: sess.UserID, LessonID: ref.Lesson.ID, ContentVersion: sess.ContentVersion}
			if err := tx.Where(&row).First(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
				row.Status, row.StartedAt, row.SeenSteps = LessonInProgress, now, []string{}
			} else if err != nil {
				return err
			}
			if sum.Score > row.BestScore {
				row.BestScore = sum.Score
			}
			if cp.Passed {
				sum.LessonCompleted = true
				if row.Status != LessonCompleted {
					row.Status, row.CompletedAt = LessonCompleted, &now
				}
				// Lesson and accuracy XP are paid once per lesson. They count
				// towards this session's "XP earned" only when paid now.
				key := "lesson:" + ref.Lesson.ID
				if fresh, err := s.awardXP(tx, sess.UserID, key, gamify.XPLessonPassed, "lesson", now); err != nil {
					return err
				} else if fresh {
					xpKeys = append(xpKeys, key)
				}
				if cp.Outcome == OutcomeExcellent {
					bonus := "excellent:" + ref.Lesson.ID
					if fresh, err := s.awardXP(tx, sess.UserID, bonus, gamify.XPLessonExcellent, "accuracy", now); err != nil {
						return err
					} else if fresh {
						sum.AccuracyBonus = gamify.XPLessonExcellent
						xpKeys = append(xpKeys, bonus)
					}
				}
				if ref.Index+1 < len(s.B.Lessons()) {
					sum.NextLessonID = s.B.Lessons()[ref.Index+1].Lesson.ID
				}
			}
			if err := tx.Omit("User").Save(&row).Error; err != nil {
				return err
			}
			if cp.Passed {
				if err := grant(gamify.AchFirstLesson); err != nil {
					return err
				}
				prog, err := s.progressMap(tx, sess.UserID)
				if err != nil {
					return err
				}
				// “All six tenses” is the indicative; the participles that
				// follow do not put it off.
				all, tenses := true, 0
				for _, sec := range s.B.Sections {
					secDone := true
					for _, sub := range sec.Subsections {
						for _, l := range sub.Lessons {
							secDone = secDone && prog[l.ID].Status == LessonCompleted
						}
					}
					if !sec.Participial() {
						all = all && secDone
						tenses++
					}
					// A section still being written cannot be completed.
					if secDone && sec.ID == ref.Section.ID && !sec.Draft {
						if err := grant(gamify.AchSection(sec.Order)); err != nil {
							return err
						}
					}
				}
				if all && tenses == len(content.Tenses) {
					if err := grant(gamify.AchAllSections); err != nil {
						return err
					}
				}
			}
		}
	}
	if sess.Kind == store.SessionReview {
		if err := grant(gamify.AchFirstReview); err != nil {
			return err
		}
	}
	// Streak: one credit per local day for a completed session with at
	// least one independent (unhinted, first-attempt) response.
	var user store.User
	if err := tx.First(&user, "id = ?", sess.UserID).Error; err != nil {
		return err
	}
	today := gamify.LocalDate(now, user.Timezone)
	if unhinted > 0 {
		res := tx.Exec(`INSERT INTO activity_days (user_id, local_date, timezone_at_credit, credited_at, session_count) VALUES (?, ?, ?, ?, 1)
			ON CONFLICT (user_id, local_date) DO UPDATE SET session_count = activity_days.session_count + 1`, sess.UserID, today, user.Timezone, now)
		if res.Error != nil {
			return res.Error
		}
		sum.StreakCredited = true
	}
	var dates []string
	if err := tx.Model(&store.ActivityDay{}).Where("user_id = ?", sess.UserID).Pluck("to_char(local_date, 'YYYY-MM-DD')", &dates).Error; err != nil {
		return err
	}
	sum.Streak, _ = gamify.Streak(dates, today)
	if sum.Streak >= 7 {
		if err := grant(gamify.AchStreak7); err != nil {
			return err
		}
	}
	if len(xpKeys) > 0 {
		if err := tx.Model(&store.XPEvent{}).Where("user_id = ? AND event_key IN ?", sess.UserID, xpKeys).Select("COALESCE(SUM(amount), 0)").Scan(&sum.XPEarned).Error; err != nil {
			return err
		}
	}
	raw, err := json.Marshal(sum)
	if err != nil {
		return err
	}
	return tx.Model(sess).Updates(map[string]any{"status": store.StatusCompleted, "completed_at": now, "current_position": sess.CurrentPosition, "checkpoint_result": string(raw)}).Error
}
