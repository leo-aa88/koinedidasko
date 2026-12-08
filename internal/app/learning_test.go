package app_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/leo-aa88/koinedidasko/internal/api"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/learning"
)

type answerBody struct {
	IdempotencyKey string            `json:"idempotencyKey"`
	Response       exercise.Response `json:"response"`
}

func newKey() string { return strings.ReplaceAll(uuid.NewString(), "-", "") }

func (c *client) completeSteps(lessonID string) {
	c.t.Helper()
	l := decode[learning.LessonView](c.t, want(c.t, c.do("GET", "/api/v1/lessons/"+lessonID, nil), 200))
	for _, st := range l.Steps {
		want(c.t, c.do("POST", "/api/v1/lessons/"+lessonID+"/steps/"+st.ID+"/complete", nil), 200)
	}
}

func (c *client) start(kind, lessonID string) learning.SessionView {
	c.t.Helper()
	return decode[learning.SessionView](c.t, want(c.t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": kind, "lessonId": lessonID}), 200))
}

func (c *client) key(sessionID string) api.DevKey {
	c.t.Helper()
	return decode[api.DevKey](c.t, want(c.t, c.do("GET", "/api/v1/dev/sessions/"+sessionID+"/key", nil), 200))
}

func (c *client) answer(s learning.SessionView, correct bool) learning.SessionView {
	c.t.Helper()
	k := c.key(s.ID)
	r := k.Correct
	if !correct {
		r = k.Wrong
	}
	path := fmt.Sprintf("/api/v1/sessions/%s/items/%s/answer", s.ID, k.ItemID)
	return decode[learning.SessionView](c.t, want(c.t, c.do("POST", path, answerBody{IdempotencyKey: newKey(), Response: r}), 200))
}

func (c *client) cont(s learning.SessionView) learning.SessionView {
	c.t.Helper()
	path := fmt.Sprintf("/api/v1/sessions/%s/items/%s/continue", s.ID, s.Item.ID)
	return decode[learning.SessionView](c.t, want(c.t, c.do("POST", path, nil), 200))
}

// run answers every item of a session; wrong lists positions to miss.
func (c *client) run(s learning.SessionView, wrong map[int]bool) learning.SessionView {
	c.t.Helper()
	for i := 0; s.Status == "active"; i++ {
		if i > 60 {
			c.t.Fatal("session does not terminate")
		}
		s = c.answer(s, !wrong[s.Position])
		s = c.cont(s)
	}
	return s
}

func passLesson(t *testing.T, c *client, lessonID string) learning.SessionView {
	t.Helper()
	c.completeSteps(lessonID)
	s := c.run(c.start("lesson", lessonID), nil)
	if s.Summary == nil || s.Summary.Checkpoint == nil || !s.Summary.Checkpoint.Passed {
		t.Fatalf("lesson %s not passed with all-correct answers: %+v", lessonID, s.Summary)
	}
	return s
}

func lessonStatus(t *testing.T, c *client) map[string]string {
	t.Helper()
	cur := decode[learning.CurriculumView](t, want(t, c.do("GET", "/api/v1/curriculum", nil), 200))
	out := map[string]string{}
	for _, s := range cur.Sections {
		for _, u := range s.Subsections {
			for _, l := range u.Lessons {
				out[l.ID] = l.Status
			}
		}
	}
	return out
}

var (
	first  = func() string { return bundle.Lessons()[0].Lesson.ID }
	second = func() string { return bundle.Lessons()[1].Lesson.ID }
)

func TestProgressionIsGatedAndLinear(t *testing.T) {
	c, _ := signedIn(t)
	st := lessonStatus(t, c)
	if st[first()] != "available" || st[second()] != "locked" {
		t.Fatalf("fresh learner: first=%s second=%s", st[first()], st[second()])
	}
	// No unlock ahead: a locked lesson can be neither read, stepped nor practised.
	want(t, c.do("GET", "/api/v1/lessons/"+second(), nil), 403)
	want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "lesson", "lessonId": second()}), 403)
	l2 := bundle.Lesson(second()).Lesson
	want(t, c.do("POST", "/api/v1/lessons/"+second()+"/steps/"+l2.Steps[0].ID+"/complete", nil), 403)
	want(t, c.do("GET", "/api/v1/lessons/nope", nil), 404)

	// Practice needs the teaching steps, in order.
	want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "lesson", "lessonId": first()}), 403)
	l1 := bundle.Lesson(first()).Lesson
	want(t, c.do("POST", "/api/v1/lessons/"+first()+"/steps/"+l1.Steps[len(l1.Steps)-1].ID+"/complete", nil), 409)
	want(t, c.do("POST", "/api/v1/lessons/"+first()+"/steps/nope/complete", nil), 409)
	c.completeSteps(first())
	c.completeSteps(first()) // idempotent
	if n := count(t, "SELECT count(*) FROM user_lexemes ul JOIN users u ON u.id = ul.user_id WHERE u.id IN (SELECT user_id FROM lesson_progresses WHERE lesson_id = ?) AND ul.lexeme_id = 'pisteuo'", first()); n == 0 {
		t.Fatal("viewing the card did not introduce the verb")
	}
	// Verbs and forms are visible only once taught.
	want(t, c.do("GET", "/api/v1/verbs/pisteuo", nil), 200)
	want(t, c.do("GET", "/api/v1/verbs/eimi", nil), 404)
	want(t, c.do("GET", "/api/v1/forms/pisteuo.pres.act.1sg", nil), 200)
	want(t, c.do("GET", "/api/v1/forms/pisteuo.pres.act.1pl", nil), 404)

	passLesson(t, c, first())
	st = lessonStatus(t, c)
	if st[first()] != "completed" || st[second()] == "locked" {
		t.Fatalf("after passing: first=%s second=%s", st[first()], st[second()])
	}
}

func TestQuestionPayloadHidesTheAnswerKey(t *testing.T) {
	c, _ := signedIn(t)
	c.completeSteps(first())
	s := c.start("lesson", first())
	for s.Status == "active" {
		raw := c.do("GET", "/api/v1/sessions/"+s.ID, nil).Raw
		var generic map[string]any
		_ = json.Unmarshal(raw, &generic)
		text := string(raw)
		for _, secret := range []string{`"answer"`, `"diagnostics"`, `"analyses"`, `"sequence"`, `"texts"`, `"evidence"`, `"explanation"`, `"correctAnswer"`, `"feedback"`} {
			if strings.Contains(text, secret) {
				t.Fatalf("pre-answer payload of a %s item contains %s: %s", s.Item.Prompt.Kind, secret, text)
			}
		}
		if s.Item.Hint != "" || s.Item.Feedback != nil {
			t.Fatal("hint or feedback present before it was requested")
		}
		k := c.key(s.ID)
		// The correct option is not distinguishable by position or id shape.
		for _, o := range s.Item.Prompt.Options {
			if len(o.ID) != 10 {
				t.Fatalf("option id %q is not an opaque 10-character id", o.ID)
			}
		}
		if k.Typed != "" && strings.Contains(text, k.Typed) {
			t.Fatalf("typed answer %q appears in the prompt", k.Typed)
		}
		s = c.cont(c.answer(s, true))
	}
}

func TestAnswerIsIdempotentAndConflictsOnDifferentReplay(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	c.completeSteps(first())
	s := c.start("lesson", first())
	k := c.key(s.ID)
	path := fmt.Sprintf("/api/v1/sessions/%s/items/%s/answer", s.ID, k.ItemID)
	body := answerBody{IdempotencyKey: newKey(), Response: k.Wrong}

	a := decode[learning.SessionView](t, want(t, c.do("POST", path, body), 200))
	if a.Item.Feedback == nil || a.Item.Feedback.Correct || !a.Item.Feedback.RetryLater || a.Total != s.Total+1 {
		t.Fatalf("a miss should give feedback and schedule one later retry: %+v total %d→%d", a.Item.Feedback, s.Total, a.Total)
	}
	if a.Item.Feedback.XPAwarded != 3 || a.Item.Feedback.CorrectAnswer == "" || a.Item.Feedback.Explanation == "" {
		t.Fatalf("feedback incomplete: %+v", a.Item.Feedback)
	}
	// Same request again (same key, same body): same feedback, nothing new.
	b := want(t, c.do("POST", path, body), 200)
	if string(b.Raw) != string(want(t, c.do("GET", "/api/v1/sessions/"+s.ID, nil), 200).Raw) {
		t.Fatal("replay did not return the saved authoritative state")
	}
	// Same body under a new key: still the saved result.
	want(t, c.do("POST", path, answerBody{IdempotencyKey: newKey(), Response: k.Wrong}), 200)
	// A different body for an answered item is a conflict, whatever the key.
	want(t, c.do("POST", path, answerBody{IdempotencyKey: body.IdempotencyKey, Response: k.Correct}), 409)
	want(t, c.do("POST", path, answerBody{IdempotencyKey: newKey(), Response: k.Correct}), 409)
	if n := count(t, "SELECT count(*) FROM attempts WHERE user_id = ?", uid); n != 1 {
		t.Fatalf("%d attempts stored, want 1", n)
	}
	if xp := count(t, "SELECT COALESCE(SUM(amount),0) FROM xp_events WHERE user_id = ?", uid); xp != 3 {
		t.Fatalf("xp = %d after replays, want 3", xp)
	}
	if n := count(t, "SELECT count(*) FROM session_items WHERE session_id = ? AND remedial", s.ID); n != 1 {
		t.Fatalf("%d remedial items, want 1", n)
	}
	// Malformed responses are 422 and change nothing.
	next := c.cont(a)
	k2 := c.key(next.ID)
	p2 := fmt.Sprintf("/api/v1/sessions/%s/items/%s/answer", s.ID, k2.ItemID)
	want(t, c.do("POST", p2, answerBody{IdempotencyKey: newKey(), Response: exercise.Response{OptionID: "not-an-option", Text: "x", PieceIDs: []string{"y"}}}), 422)
	want(t, c.do("POST", p2, answerBody{IdempotencyKey: "short", Response: k2.Correct}), 422)
	// An idempotency key cannot be reused for another item.
	want(t, c.do("POST", p2, answerBody{IdempotencyKey: body.IdempotencyKey, Response: k2.Correct}), 409)
	// The old item is stale: answering or continuing it cannot move the session.
	want(t, c.do("POST", path, answerBody{IdempotencyKey: newKey(), Response: k.Wrong}), 200) // idempotent echo of the saved answer
	stale := decode[learning.SessionView](t, want(t, c.do("POST", fmt.Sprintf("/api/v1/sessions/%s/items/%s/continue", s.ID, k.ItemID), nil), 200))
	if stale.Position != next.Position {
		t.Fatalf("repeating continue skipped an item: %d → %d", next.Position, stale.Position)
	}
	// Continuing an unanswered item is refused.
	want(t, c.do("POST", fmt.Sprintf("/api/v1/sessions/%s/items/%s/continue", s.ID, k2.ItemID), nil), 409)
}

func TestConcurrentSubmissionsGradeOnce(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	c.completeSteps(first())
	s := c.start("lesson", first())
	k := c.key(s.ID)
	path := fmt.Sprintf("/api/v1/sessions/%s/items/%s/answer", s.ID, k.ItemID)
	c.do("GET", "/api/v1/auth/csrf", nil)

	// Twelve identical submissions and twelve conflicting ones, all at once.
	var wg sync.WaitGroup
	codes := make([]int, 24)
	same := answerBody{IdempotencyKey: newKey(), Response: k.Correct}
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			body := same
			if i%2 == 1 {
				body = answerBody{IdempotencyKey: newKey(), Response: k.Wrong}
			}
			codes[i] = c.do("POST", path, body).Status
		}(i)
	}
	wg.Wait()
	okN, conflictN := 0, 0
	for _, code := range codes {
		switch code {
		case 200:
			okN++
		case 409:
			conflictN++
		default:
			t.Fatalf("unexpected status %d in %v", code, codes)
		}
	}
	if okN != 12 && conflictN != 12 {
		t.Fatalf("exactly one response must win: %d ok, %d conflict", okN, conflictN)
	}
	if n := count(t, "SELECT count(*) FROM attempts WHERE user_id = ?", uid); n != 1 {
		t.Fatalf("%d attempts after the race, want exactly 1", n)
	}
	if n := count(t, "SELECT count(*) FROM xp_events WHERE user_id = ?", uid); n != 1 {
		t.Fatalf("%d xp events after the race, want exactly 1", n)
	}
	// Concurrent continues advance exactly one position.
	cur := decode[learning.SessionView](t, c.do("GET", "/api/v1/sessions/"+s.ID, nil))
	cp := fmt.Sprintf("/api/v1/sessions/%s/items/%s/continue", s.ID, cur.Item.ID)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c.do("POST", cp, nil) }()
	}
	wg.Wait()
	after := decode[learning.SessionView](t, c.do("GET", "/api/v1/sessions/"+s.ID, nil))
	if after.Position != cur.Position+1 {
		t.Fatalf("position %d → %d after concurrent continues", cur.Position, after.Position)
	}
	// Concurrent starts never create a second active session.
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.do("POST", "/api/v1/sessions", map[string]string{"kind": "lesson", "lessonId": first()})
		}()
	}
	wg.Wait()
	if n := count(t, "SELECT count(*) FROM learning_sessions WHERE user_id = ? AND status = 'active'", uid); n != 1 {
		t.Fatalf("%d active sessions, want 1", n)
	}
}

func TestSessionsAreOwnedResumableAndSharedAcrossTabs(t *testing.T) {
	c, email := signedIn(t)
	c.completeSteps(first())
	s := c.cont(c.answer(c.start("lesson", first()), true))

	// Another learner cannot see or touch it, and cannot tell it exists.
	other, _ := signedIn(t)
	want(t, other.do("GET", "/api/v1/sessions/"+s.ID, nil), 404)
	want(t, other.do("POST", fmt.Sprintf("/api/v1/sessions/%s/items/%s/answer", s.ID, s.Item.ID), answerBody{IdempotencyKey: newKey(), Response: exercise.Response{OptionID: "x"}}), 404)
	want(t, other.do("POST", fmt.Sprintf("/api/v1/sessions/%s/items/%s/hint", s.ID, s.Item.ID), nil), 404)
	want(t, other.do("POST", "/api/v1/sessions/"+s.ID+"/abandon", nil), 404)
	want(t, other.do("GET", "/api/v1/dev/sessions/"+s.ID+"/key", nil), 404)
	want(t, other.do("GET", "/api/v1/sessions/not-a-uuid", nil), 404)

	// A second tab (new sign-in, same account) resumes the same session and
	// sees feedback saved by the first tab until it is continued.
	answered := c.answer(s, false)
	tab := newClient(t)
	tab.signIn(email)
	cur := decode[learning.CurriculumView](t, tab.do("GET", "/api/v1/curriculum", nil))
	if cur.ActiveSession == nil || cur.ActiveSession.ID != s.ID {
		t.Fatalf("active session not offered after re-login: %+v", cur.ActiveSession)
	}
	resumed := tab.start("lesson", first())
	if resumed.ID != s.ID || resumed.Position != answered.Position || resumed.Item.Feedback == nil || resumed.Item.Feedback.Correct {
		t.Fatalf("second tab did not resume the saved feedback state: %+v", resumed)
	}
	// One active session at a time: another kind conflicts until it is ended.
	want(t, tab.do("POST", "/api/v1/sessions", map[string]string{"kind": "practice"}), 409)
	ab := decode[learning.SessionView](t, want(t, tab.do("POST", "/api/v1/sessions/"+s.ID+"/abandon", nil), 200))
	if ab.Status != "abandoned" {
		t.Fatalf("status %s", ab.Status)
	}
	if n := count(t, "SELECT count(*) FROM attempts a JOIN session_items i ON i.id = a.session_item_id WHERE i.session_id = ?", s.ID); n != 2 {
		t.Fatalf("abandon lost attempts: %d", n)
	}
	want(t, c.do("POST", fmt.Sprintf("/api/v1/sessions/%s/items/%s/continue", s.ID, answered.Item.ID), nil), 409)
}

func TestHintMakesTheAnswerNonIndependent(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	c.completeSteps(first())
	s := c.start("lesson", first())
	h := decode[learning.SessionView](t, want(t, c.do("POST", fmt.Sprintf("/api/v1/sessions/%s/items/%s/hint", s.ID, s.Item.ID), nil), 200))
	if !h.Item.HintUsed || h.Item.Hint == "" {
		t.Fatal("hint not revealed")
	}
	a := c.answer(h, true)
	if !a.Item.Feedback.Correct || a.Item.Feedback.Independent || a.Item.Feedback.XPAwarded != 3 {
		t.Fatalf("hinted correct answer must not be independent: %+v", a.Item.Feedback)
	}
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND (stage > 0 OR independent_correct > 0)", uid); n != 0 {
		t.Fatalf("a hinted answer promoted %d target(s)", n)
	}
	if n := count(t, "SELECT count(*) FROM target_evidences WHERE user_id = ? AND hinted AND NOT independent", uid); n == 0 {
		t.Fatal("hinted evidence was not recorded as such")
	}
}

func TestFailedCheckpointDoesNotUnlockAndAllowsFreshRetry(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	c.completeSteps(first())
	failed := c.run(c.start("lesson", first()), map[int]bool{0: true, 1: true, 2: true})
	cp := failed.Summary.Checkpoint
	if cp == nil || cp.Passed || len(cp.Reasons) == 0 || len(cp.Recommendations) == 0 || failed.Summary.LessonCompleted {
		t.Fatalf("three misses should fail the checkpoint with reasons: %+v", failed.Summary)
	}
	if st := lessonStatus(t, c); st[first()] == "completed" || st[second()] != "locked" {
		t.Fatalf("a failed checkpoint changed progression: %v %v", st[first()], st[second()])
	}
	if n := count(t, "SELECT count(*) FROM xp_events WHERE user_id = ? AND source = 'lesson'", uid); n != 0 {
		t.Fatal("lesson XP awarded for a failed checkpoint")
	}
	// The remedial retries were guided: no XP, and they never erase the miss.
	// Each miss gets at most one later retry (none when no parallel item exists).
	if n := count(t, "SELECT count(*) FROM session_items WHERE session_id = ? AND remedial", failed.ID); n < 1 || n > 3 {
		t.Fatalf("%d remedial items for 3 misses", n)
	}
	if n := count(t, "SELECT count(*) FROM session_items a JOIN session_items b ON a.remedial_for = b.id WHERE a.session_id = ? AND a.item_key = b.item_key", failed.ID); n != 0 {
		t.Fatal("a remedial retry repeated the identical question")
	}
	if n := count(t, "SELECT count(*) FROM xp_events x JOIN session_items i ON x.event_key = 'item:' || i.id WHERE i.session_id = ? AND i.remedial", failed.ID); n != 0 {
		t.Fatal("a remedial item earned XP")
	}
	// Immediately retry with a fresh session and pass.
	retry := c.start("lesson", first())
	if retry.ID == failed.ID {
		t.Fatal("retry reused the finished session")
	}
	passed := c.run(retry, nil)
	if !passed.Summary.Checkpoint.Passed || passed.Summary.NextLessonID != second() {
		t.Fatalf("retry did not pass: %+v", passed.Summary)
	}
	if st := lessonStatus(t, c); st[second()] == "locked" {
		t.Fatal("passing did not unlock the next lesson")
	}
	// Passing again never pays the lesson bonus twice.
	c.run(c.start("lesson", first()), nil)
	if n := count(t, "SELECT count(*) FROM xp_events WHERE user_id = ? AND source = 'lesson'", uid); n != 1 {
		t.Fatalf("lesson bonus awarded %d times", n)
	}
}

func TestXPStreakAndAchievements(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	want(t, c.do("PATCH", "/api/v1/me", map[string]any{"timezone": "Pacific/Auckland"}), 200)
	s := passLesson(t, c, first())
	scored := s.Summary.Scored
	if s.Summary.XPEarned != scored*10+20 || !s.Summary.StreakCredited || s.Summary.Streak != 1 {
		t.Fatalf("summary: %+v (scored %d)", s.Summary, scored)
	}
	if len(s.Summary.NewAchievements) != 1 || s.Summary.NewAchievements[0] != "First lesson passed" {
		t.Fatalf("achievements: %v", s.Summary.NewAchievements)
	}
	p := decode[learning.ProgressView](t, want(t, c.do("GET", "/api/v1/progress", nil), 200))
	if p.XP != scored*10+20 || p.Streak != 1 || p.VerbsIntroduced != 2 || p.LessonsCompleted != 1 || p.SessionsToday != 1 || len(p.Achievements) != 1 {
		t.Fatalf("progress: %+v", p)
	}
	// A second session the same local day adds no streak day.
	c.run(c.start("lesson", first()), nil)
	if n := count(t, "SELECT count(*) FROM activity_days WHERE user_id = ?", uid); n != 1 {
		t.Fatalf("%d activity days for one local day", n)
	}
	if tz := count(t, "SELECT count(*) FROM activity_days WHERE user_id = ? AND timezone_at_credit = 'Pacific/Auckland'", uid); tz != 1 {
		t.Fatal("the day was not credited in the learner's time zone")
	}
	env.app.Clock.Advance(24 * time.Hour)
	c2 := newClient(t)
	c2.signIn(email)
	day2 := c2.run(c2.start("lesson", first()), nil)
	if day2.Summary.Streak != 2 {
		t.Fatalf("streak after two consecutive days = %d", day2.Summary.Streak)
	}
	env.app.Clock.Advance(3 * 24 * time.Hour)
	c3 := newClient(t)
	c3.signIn(email)
	p = decode[learning.ProgressView](t, c3.do("GET", "/api/v1/progress", nil))
	if p.Streak != 0 || p.LongestStreak != 2 {
		t.Fatalf("after a gap: streak %d longest %d", p.Streak, p.LongestStreak)
	}
}

func TestReviewSchedulesDelayedRecall(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	passLesson(t, c, first())
	stageOf := func(target string) (stage int) {
		env.db.Raw("SELECT stage FROM review_targets WHERE user_id = ? AND target_id = ?", uid, target).Scan(&stage)
		return
	}
	// Right after the lesson everything tested independently is at stage 1,
	// due tomorrow: nothing is due now.
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND stage = 1", uid); n == 0 {
		t.Fatal("no target reached stage 1")
	}
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND stage > 1", uid); n != 0 {
		t.Fatalf("%d target(s) were promoted more than once in a single session", n)
	}
	rv := decode[learning.ReviewView](t, want(t, c.do("GET", "/api/v1/review", nil), 200))
	if rv.Due != 0 || rv.Tracked == 0 || rv.NextDueAt == nil {
		t.Fatalf("review right after a lesson: %+v", rv)
	}
	// Early rehearsal the same day records evidence but does not promote or postpone.
	var dueBefore time.Time
	env.db.Raw("SELECT due_at FROM review_targets WHERE user_id = ? AND target_id = 'lex:pisteuo'", uid).Scan(&dueBefore)
	c.run(decode[learning.SessionView](t, want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "practice"}), 200)), nil)
	var dueAfter time.Time
	env.db.Raw("SELECT due_at FROM review_targets WHERE user_id = ? AND target_id = 'lex:pisteuo'", uid).Scan(&dueAfter)
	if !dueAfter.Equal(dueBefore) || stageOf("lex:pisteuo") != 1 {
		t.Fatalf("early rehearsal changed the schedule: %v → %v, stage %d", dueBefore, dueAfter, stageOf("lex:pisteuo"))
	}

	// A day later the targets are due.
	env.app.Clock.Advance(25 * time.Hour)
	c = newClient(t)
	c.signIn(email)
	rv = decode[learning.ReviewView](t, want(t, c.do("GET", "/api/v1/review", nil), 200))
	if rv.Due == 0 || len(rv.Targets) == 0 || len(rv.Tenses) != 1 || len(rv.Verbs) != 2 {
		t.Fatalf("a day later: %+v", rv)
	}
	// Filters intersect with what was learned.
	fv := decode[learning.ReviewView](t, want(t, c.do("GET", "/api/v1/review?verb=lyo", nil), 200))
	for _, tg := range fv.Targets {
		if tg.LexemeID != "lyo" {
			t.Fatalf("verb filter leaked %s", tg.ID)
		}
	}
	want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "review", "verbId": "eimi"}), 403)
	want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "review", "tense": "zzz"}), 422)

	s := decode[learning.SessionView](t, want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "review"}), 200))
	// Miss the first item, get the rest right.
	done := c.run(s, map[int]bool{0: true})
	if done.Summary == nil || done.Summary.Checkpoint != nil {
		t.Fatalf("a review has a summary but no checkpoint: %+v", done.Summary)
	}
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND stage = 2", uid); n == 0 {
		t.Fatal("a correct delayed review did not promote any target to stage 2")
	}
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND stage = 2 AND due_at < ?", uid, env.app.Clock.Now().Add(71*time.Hour)); n != 0 {
		t.Fatal("stage 2 must be scheduled three days out")
	}
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND last_result = 'wrong' AND stage = 0 AND lapse_count = 1 AND due_at <= ?", uid, env.app.Clock.Now()); n == 0 {
		t.Fatal("the missed target was not demoted and made due now")
	}
	p := decode[learning.ProgressView](t, c.do("GET", "/api/v1/progress", nil))
	if p.Weak == 0 || p.Retained != 0 {
		t.Fatalf("progress after review: weak %d retained %d", p.Weak, p.Retained)
	}
	// Three days later the stage-2 targets come due again and reach "retained".
	env.app.Clock.Advance(73 * time.Hour)
	c = newClient(t)
	c.signIn(email)
	c.run(decode[learning.SessionView](t, want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "review"}), 200)), nil)
	p = decode[learning.ProgressView](t, c.do("GET", "/api/v1/progress", nil))
	if p.Retained == 0 {
		t.Fatalf("no target labelled retained after the 3-day review: %+v", p)
	}
	// With nothing due, a review is refused in favour of optional practice.
	c.run(decode[learning.SessionView](t, want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "practice"}), 200)), nil)
	rv = decode[learning.ReviewView](t, c.do("GET", "/api/v1/review", nil))
	if rv.Due == 0 && rv.Weak == 0 {
		want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "review"}), 422)
	}
}

func TestStaleContentVersionKeepsTheSessionAnswerable(t *testing.T) {
	c, _ := signedIn(t)
	c.completeSteps(first())
	s := c.start("lesson", first())
	if err := env.db.Exec("UPDATE learning_sessions SET content_version = 'older' WHERE id = ?", s.ID).Error; err != nil {
		t.Fatal(err)
	}
	v := decode[learning.SessionView](t, want(t, c.do("GET", "/api/v1/sessions/"+s.ID, nil), 200))
	if !v.Stale {
		t.Fatal("session planned under another content version is not marked stale")
	}
	if a := c.answer(v, true); a.Item.Feedback == nil || !a.Item.Feedback.Correct {
		t.Fatal("the stored snapshot must still grade")
	}
}

func TestGradingIsOneTransaction(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	c.completeSteps(first())
	s := c.start("lesson", first())
	k := c.key(s.ID)
	// Make the last write of the grading transaction fail for this user.
	fn := `CREATE OR REPLACE FUNCTION test_boom() RETURNS trigger AS $$ BEGIN IF NEW.user_id = '` + uid + `' THEN RAISE EXCEPTION 'boom'; END IF; RETURN NEW; END $$ LANGUAGE plpgsql`
	for _, q := range []string{fn, `CREATE TRIGGER test_boom BEFORE INSERT ON target_evidences FOR EACH ROW EXECUTE FUNCTION test_boom()`} {
		if err := env.db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	path := fmt.Sprintf("/api/v1/sessions/%s/items/%s/answer", s.ID, k.ItemID)
	body := answerBody{IdempotencyKey: newKey(), Response: k.Correct}
	r := c.do("POST", path, body)
	if err := env.db.Exec(`DROP TRIGGER test_boom ON target_evidences`).Error; err != nil {
		t.Fatal(err)
	}
	if r.Status != 500 || strings.Contains(string(r.Raw), "boom") {
		t.Fatalf("want a generic 500, got %d %s", r.Status, r.Raw)
	}
	for _, table := range []string{"attempts", "xp_events", "review_targets", "target_evidences"} {
		if n := count(t, "SELECT count(*) FROM "+table+" WHERE user_id = ?", uid); n != 0 {
			t.Fatalf("%d row(s) in %s survived a failed grading transaction", n, table)
		}
	}
	if st := decode[learning.SessionView](t, c.do("GET", "/api/v1/sessions/"+s.ID, nil)); st.Item.Feedback != nil || st.Position != 0 {
		t.Fatal("session state moved despite the rollback")
	}
	// The same request then succeeds exactly once.
	want(t, c.do("POST", path, body), 200)
	if n := count(t, "SELECT count(*) FROM attempts WHERE user_id = ?", uid); n != 1 {
		t.Fatalf("%d attempts after retry", n)
	}
}

// TestWholeCourse walks every lesson of the embedded bundle in order as one
// learner: all steps, an all-correct session, the capstones and challenges.
func TestWholeCourse(t *testing.T) {
	c, _ := signedIn(t)
	kinds := map[string]bool{}
	for i, ref := range bundle.Lessons() {
		if i%25 == 24 {
			// Nobody starts 40 sessions in a quarter of an hour; let the
			// per-learner session limit window roll over as it would in real use.
			env.app.Clock.Advance(16 * time.Minute)
		}
		c.completeSteps(ref.Lesson.ID)
		s := c.start("lesson", ref.Lesson.ID)
		last := ""
		for s.Status == "active" {
			kinds[s.Item.Prompt.Kind] = true
			last = s.Item.Prompt.Kind
			s = c.cont(c.answer(s, true))
		}
		if !s.Summary.Checkpoint.Passed {
			t.Fatalf("lesson %s: %+v", ref.Lesson.ID, s.Summary.Checkpoint)
		}
		if len(ref.Lesson.Practice.Capstones) > 0 && last != exercise.KindNTParse {
			t.Fatalf("lesson %s did not end with its New Testament capstone (ended with %s)", ref.Lesson.ID, last)
		}
	}
	cur := decode[learning.CurriculumView](t, c.do("GET", "/api/v1/curriculum", nil))
	for _, s := range cur.Sections {
		if s.Status != "completed" || s.VerbsIntroduced != 10 {
			t.Errorf("section %s: status %s, %d verbs", s.ID, s.Status, s.VerbsIntroduced)
		}
	}
	if cur.VerbsIntroduced != len(bundle.Lexemes) {
		t.Errorf("%d of %d verbs introduced", cur.VerbsIntroduced, len(bundle.Lexemes))
	}
	for _, tpl := range bundle.Templates {
		if !kinds[tpl.Kind] {
			t.Errorf("exercise kind %s never appeared in the course", tpl.Kind)
		}
	}
	// At the end of the course every kind of piece has been met.
	me := decode[api.MeView](t, want(t, c.do("GET", "/api/v1/me", nil), 200))
	if got := strings.Join(me.Stats.PieceKinds, " "); got != "preverb augment reduplication stem tense vowel ending" {
		t.Errorf("piece kinds at the end of the course: %q", got)
	}
	t.Logf("walked %d lessons, %d sections, %d verbs", len(bundle.Lessons()), len(cur.Sections), cur.VerbsIntroduced)
}

// The colour key grows with the learner: a beginner is shown only the pieces
// of the lesson they are on.
func TestPieceKindsFollowTheCourse(t *testing.T) {
	c, _ := signedIn(t)
	kinds := func() string {
		me := decode[api.MeView](t, want(t, c.do("GET", "/api/v1/me", nil), 200))
		if me.Stats.PieceKinds == nil {
			t.Fatal("pieceKinds must be a list, never null")
		}
		return strings.Join(me.Stats.PieceKinds, " ")
	}
	if got := kinds(); got != "stem ending" {
		t.Fatalf("a new learner sees %q, want only stem and ending", got)
	}
	passLesson(t, c, first())
	// The second lesson adds the plural endings, where the connecting vowel shows.
	if got := kinds(); got != "stem vowel ending" {
		t.Fatalf("on the second lesson: %q", got)
	}
}
