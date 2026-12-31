package app_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/leo-aa88/koinedidasko/internal/api"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/learning"
	"github.com/leo-aa88/koinedidasko/internal/store"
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
	failed := c.run(c.start("lesson", first()), map[int]bool{0: true, 1: true, 2: true, 3: true})
	cp := failed.Summary.Checkpoint
	if cp == nil || cp.Passed || len(cp.Reasons) == 0 || len(cp.Recommendations) == 0 || failed.Summary.LessonCompleted {
		t.Fatalf("four misses should fail the checkpoint with reasons: %+v", failed.Summary)
	}
	if st := lessonStatus(t, c); st[first()] == "completed" || st[second()] != "locked" {
		t.Fatalf("a failed checkpoint changed progression: %v %v", st[first()], st[second()])
	}
	if n := count(t, "SELECT count(*) FROM xp_events WHERE user_id = ? AND source = 'lesson'", uid); n != 0 {
		t.Fatal("lesson XP awarded for a failed checkpoint")
	}
	// The remedial retries were guided: no XP, and they never erase the miss.
	// Each miss gets at most one later retry (none when no parallel item exists).
	if n := count(t, "SELECT count(*) FROM session_items WHERE session_id = ? AND remedial", failed.ID); n < 1 || n > 4 {
		t.Fatalf("%d remedial items for 4 misses", n)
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
	// Passing again never pays the lesson bonus twice, and the summary of the
	// repeat shows only what that session earned: its answers, not the lesson
	// and accuracy XP paid the first time.
	before := decode[learning.ProgressView](t, want(t, c.do("GET", "/api/v1/progress", nil), 200)).XP
	again := c.run(c.start("lesson", first()), nil)
	if n := count(t, "SELECT count(*) FROM xp_events WHERE user_id = ? AND source = 'lesson'", uid); n != 1 {
		t.Fatalf("lesson bonus awarded %d times", n)
	}
	after := decode[learning.ProgressView](t, want(t, c.do("GET", "/api/v1/progress", nil), 200)).XP
	if again.Summary.XPEarned != after-before || again.Summary.XPEarned != again.Summary.Scored*10 {
		t.Fatalf("the repeat's summary shows %d XP; the total rose by %d (%d answers)", again.Summary.XPEarned, after-before, again.Summary.Scored)
	}
	// Reading the finished session again shows the same figure.
	reread := decode[learning.SessionView](t, want(t, c.do("GET", "/api/v1/sessions/"+again.ID, nil), 200))
	if reread.Summary == nil || reread.Summary.XPEarned != again.Summary.XPEarned {
		t.Fatalf("rereading the session changed XP earned: %+v", reread.Summary)
	}
}

func TestXPStreakAndAchievements(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	want(t, c.do("PATCH", "/api/v1/me", map[string]any{"timezone": "Pacific/Auckland"}), 200)
	s := passLesson(t, c, first())
	scored := s.Summary.Scored
	// Every answer right: 10 each, 20 for passing, 10 more for 90% or better.
	if s.Summary.XPEarned != scored*10+20+10 || s.Summary.Checkpoint.Outcome != learning.OutcomeExcellent || !s.Summary.StreakCredited || s.Summary.Streak != 1 {
		t.Fatalf("summary: %+v (scored %d)", s.Summary, scored)
	}
	if len(s.Summary.NewAchievements) != 1 || s.Summary.NewAchievements[0] != "First lesson passed" {
		t.Fatalf("achievements: %v", s.Summary.NewAchievements)
	}
	p := decode[learning.ProgressView](t, want(t, c.do("GET", "/api/v1/progress", nil), 200))
	if p.XP != scored*10+20+10 || p.Streak != 1 || p.VerbsIntroduced != 2 || p.LessonsCompleted != 1 || p.SessionsToday != 1 || len(p.Achievements) != 1 {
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
	readingLessons := 0
	for i, ref := range bundle.Lessons() {
		if i%25 == 24 {
			// Nobody starts 40 sessions in a quarter of an hour; let the
			// per-learner session limit window roll over as it would in real use.
			env.app.Clock.Advance(16 * time.Minute)
		}
		c.completeSteps(ref.Lesson.ID)
		s := c.start("lesson", ref.Lesson.ID)
		last := ""
		reading := ref.Lesson.Kind == content.LessonCapstone
		verses := map[string]bool{}
		questions := 0
		for s.Status == "active" {
			kinds[s.Item.Prompt.Kind] = true
			last = s.Item.Prompt.Kind
			questions++
			// A "Reading … in the New Testament" lesson: every question
			// shows a real verse, and no verse twice.
			if reading {
				ps := s.Item.Prompt.Passage
				if ps == nil || len(ps.Tokens) == 0 {
					t.Fatalf("lesson %s: question %d (%s) shows no New Testament verse", ref.Lesson.ID, questions, s.Item.Prompt.Kind)
				}
				if verses[ps.Reference] {
					t.Fatalf("lesson %s: %s is shown twice", ref.Lesson.ID, ps.Reference)
				}
				verses[ps.Reference] = true
			}
			s = c.cont(c.answer(s, true))
		}
		if reading {
			readingLessons++
			if questions < ref.Lesson.Practice.Items {
				t.Fatalf("lesson %s: %d verse questions, %d planned", ref.Lesson.ID, questions, ref.Lesson.Practice.Items)
			}
		}
		if !s.Summary.Checkpoint.Passed {
			t.Fatalf("lesson %s: %+v", ref.Lesson.ID, s.Summary.Checkpoint)
		}
		if len(ref.Lesson.Practice.Capstones) > 0 && last != exercise.KindNTParse {
			t.Fatalf("lesson %s did not end with its New Testament capstone (ended with %s)", ref.Lesson.ID, last)
		}
	}
	if readingLessons != 14 {
		t.Errorf("%d New Testament reading lessons were checked, want 14 (one per voice subsection)", readingLessons)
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

// A worked example says what each piece contributes, from the form's own
// analysis: the stem carries the verb's meaning, the ending says who.
func TestWorkedPiecesCarryTheirRole(t *testing.T) {
	c, _ := signedIn(t)
	lesson := decode[learning.LessonView](t, want(t, c.do("GET", "/api/v1/lessons/"+first(), nil), 200))
	for _, step := range lesson.Steps {
		if step.Lexeme == nil || step.Lexeme.Exception == nil || step.Lexeme.Worked == nil {
			continue
		}
		// λύω: the card shows λύετε, the form that occurs in the New Testament.
		var got []string
		for _, b := range step.Lexeme.Worked.Blocks {
			got = append(got, b.Kind+"="+b.Role)
		}
		want := "stem=meaning: release | vowel=connects the pieces | ending=you (plural)"
		if strings.Join(got, " | ") != want {
			t.Fatalf("roles of %s: %q, want %q", step.Lexeme.Worked.Surface, strings.Join(got, " | "), want)
		}
		return
	}
	t.Fatal("the first lesson has no closest-form verb card with a worked example")
}

// Progression has one gate, 70% or more, and it only ever opens.
func TestSeventyPercentIsTheOnlyGateAndIsNeverRevoked(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	// The second lesson has ten questions: three misses is exactly 70%.
	passLesson(t, c, first())
	c.completeSteps(second())
	// (About one session in ten has an eleventh question: when no question
	// that builds a form was drawn, the planner adds one. Exactly 70% needs
	// ten, so such a session is set aside and another started.)
	started := c.start("lesson", second())
	for i := 0; i < 20 && started.Total != 10; i++ {
		want(t, c.do("POST", "/api/v1/sessions/"+started.ID+"/abandon", nil), 200)
		started = c.start("lesson", second())
	}
	s := c.run(started, map[int]bool{0: true, 1: true, 2: true})
	cp := s.Summary.Checkpoint
	if s.Summary.Scored != 10 || s.Summary.IndependentCorrect != 7 {
		t.Fatalf("expected 7 of 10, got %d of %d", s.Summary.IndependentCorrect, s.Summary.Scored)
	}
	if !cp.Passed || cp.Outcome != learning.OutcomePassed || len(cp.Reasons) != 0 || !s.Summary.LessonCompleted {
		t.Fatalf("exactly 70%% must pass whatever was missed: %+v", cp)
	}
	// Passed, not excellent: the lesson XP without the accuracy bonus.
	if n := count(t, "SELECT count(*) FROM xp_events WHERE user_id = ? AND event_key = ?", uid, "excellent:"+second()); n != 0 {
		t.Fatal("the accuracy bonus was paid at 70%")
	}
	// What was missed is due for review at once, not held against the learner.
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND last_result = 'wrong' AND due_at <= ?", uid, env.app.Clock.Now()); n == 0 {
		t.Fatal("the missed targets are not due for review")
	}
	third := bundle.Lessons()[2].Lesson.ID
	if st := lessonStatus(t, c); st[second()] != "completed" || st[third] == "locked" {
		t.Fatalf("70%% did not open the next lesson: %v %v", st[second()], st[third])
	}
	// A later poor session on a passed lesson, and time passing, revoke nothing.
	again := c.run(c.start("lesson", second()), map[int]bool{0: true, 1: true, 2: true, 3: true, 4: true, 5: true})
	if again.Summary.Checkpoint.Passed || again.Summary.Checkpoint.Outcome != learning.OutcomeReinforcement {
		t.Fatalf("6 of 10 missed should need reinforcement: %+v", again.Summary.Checkpoint)
	}
	env.app.Clock.Advance(60 * 24 * time.Hour)
	c2 := newClient(t)
	c2.signIn(email)
	if st := lessonStatus(t, c2); st[first()] != "completed" || st[second()] != "completed" || st[third] == "locked" {
		t.Fatalf("progress was revoked: %v %v %v", st[first()], st[second()], st[third])
	}
}

// Component mastery lives in the same review engine as everything else: the
// same targets table, the same sessions, no new gate (TDD §7.4).
func TestComponentMasteryUsesTheOneReviewEngine(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	passLesson(t, c, first())
	passLesson(t, c, second())
	// Which questions a session asks is random, and now and then two sessions
	// pass without one about the ending or the stem (about one run in
	// fifteen). Practise the second lesson again until both have come up.
	for i := 0; i < 8 && count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND target_id IN ('piece:ending', 'piece:stem')", uid) < 2; i++ {
		c.run(c.start("lesson", second()), nil)
	}
	// Ordinary lesson answers created targets for the pieces and the persons
	// practised, next to the verbs, tense and voice.
	for _, target := range []string{"piece:ending", "piece:stem", "tense:pres", "voice:act", "lex:pisteuo"} {
		if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND target_id = ?", uid, target); n != 1 {
			t.Fatalf("no mastery target for %s after two lessons", target)
		}
	}
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND target_id LIKE 'pn:%'", uid); n == 0 {
		t.Fatal("no person-and-number target after two lessons")
	}
	// Only what has been introduced: no augment, reduplication or tense marker yet.
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND target_id IN ('piece:augment', 'piece:reduplication', 'piece:tense', 'piece:preverb')", uid); n != 0 {
		t.Fatal("a piece that has not been taught is being tracked")
	}
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND (target_id LIKE 'tense:%' AND target_id <> 'tense:pres')", uid); n != 0 {
		t.Fatal("a tense that has not been taught is being tracked")
	}
	// The learner sees them named in plain words on the ordinary review page.
	rv := decode[learning.ReviewView](t, want(t, c.do("GET", "/api/v1/review", nil), 200))
	labels := map[string]string{}
	for _, tv := range rv.Targets {
		labels[tv.ID] = tv.Label
	}
	if labels["piece:ending"] != "The personal ending" || labels["piece:stem"] != "Finding the stem" {
		t.Fatalf("labels: %q %q", labels["piece:ending"], labels["piece:stem"])
	}
	// The learner starts to struggle with the personal ending.
	now := env.app.Clock.Now()
	if err := env.db.Exec("UPDATE review_targets SET last_result = 'wrong', lapse_count = 2, stage = 0, due_at = ? WHERE user_id = ? AND target_id = 'piece:ending'", now, uid).Error; err != nil {
		t.Fatal(err)
	}
	// An ordinary review now practises the ending on more than one verb.
	s := c.start("review", "")
	var snaps []string
	if err := env.db.Raw("SELECT snapshot::text FROM session_items WHERE session_id = ?", s.ID).Scan(&snaps).Error; err != nil {
		t.Fatal(err)
	}
	verbs := map[string]bool{}
	for _, raw := range snaps {
		var it struct {
			LexemeID string `json:"lexemeId"`
			Evidence []struct {
				Target string `json:"target"`
			} `json:"evidence"`
		}
		if err := json.Unmarshal([]byte(raw), &it); err != nil {
			t.Fatal(err)
		}
		for _, ev := range it.Evidence {
			if ev.Target == "piece:ending" {
				verbs[it.LexemeID] = true
			}
		}
	}
	if len(verbs) < 2 {
		t.Fatalf("the weak ending is practised on %d verb(s), want at least 2 (of %d questions)", len(verbs), len(snaps))
	}
	// Nothing else changed: both lessons stay passed, the third is open, and
	// the session is an ordinary review.
	if s.Kind != "review" {
		t.Fatalf("session kind %q", s.Kind)
	}
	third := bundle.Lessons()[2].Lesson.ID
	if st := lessonStatus(t, c); st[first()] != "completed" || st[second()] != "completed" || st[third] == "locked" {
		t.Fatalf("component mastery changed progression: %v", st)
	}
	// Answering the review well repairs the ending like any other target.
	done := c.run(s, nil)
	if done.Status != "completed" {
		t.Fatalf("review did not complete: %s", done.Status)
	}
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND target_id = 'piece:ending' AND last_result = 'correct' AND stage >= 1", uid); n != 1 {
		t.Fatal("a good review did not repair the ending target")
	}
}

// A verb's forms table carries the Greek subject pronoun of each row, taken
// from the pinned New Testament and never typed: one for the first and second
// persons, one per attested gender for the third.
func TestFormsTableCarriesSubjectPronounsFromTheCorpus(t *testing.T) {
	c, _ := signedIn(t)
	passLesson(t, c, first())
	passLesson(t, c, second())
	d := decode[learning.VerbDetail](t, want(t, c.do("GET", "/api/v1/verbs/pisteuo", nil), 200))
	got := map[string]string{}
	for _, p := range d.Paradigms {
		for _, f := range p.Forms {
			var forms []string
			for _, pr := range f.Pronouns {
				form := pr.Form
				if !pr.Attested {
					form += "*" // a regular form the New Testament does not have as a subject
					if pr.Note == "" {
						t.Errorf("%s is unattested without a note", pr.Form)
					}
				}
				forms = append(forms, form)
			}
			got[f.PN] = strings.Join(forms, " ")
		}
	}
	want := map[string]string{"1sg": "ἐγώ", "2sg": "σύ", "3sg": "αὐτός αὐτή αὐτό", "1pl": "ἡμεῖς", "2pl": "ὑμεῖς", "3pl": "αὐτοί αὐταί* αὐτά"}
	for pn, pronouns := range want {
		if got[pn] != pronouns {
			t.Errorf("%s: pronouns %q, want %q", pn, got[pn], pronouns)
		}
	}
	// Nine are counted, referenced subject forms of the corpus extract; the
	// tenth (αὐταί) is authored, marked unattested, and carries no count.
	if len(bundle.Pronouns) != 10 {
		t.Fatalf("%d pronouns in the bundle", len(bundle.Pronouns))
	}
	unattested := 0
	for _, p := range bundle.Pronouns {
		if p.Lemma != "ἐγώ" && p.Lemma != "σύ" && p.Lemma != "αὐτός" {
			t.Errorf("pronoun %+v is not a personal pronoun", p)
		}
		if p.Attested && (p.Count < 1 || p.Ref == "") {
			t.Errorf("pronoun %+v is not anchored in the corpus", p)
		}
		if !p.Attested {
			unattested++
			if p.Count != 0 || p.Ref != "" || p.Note == "" || p.Form != "αὐταί" {
				t.Errorf("unattested pronoun %+v", p)
			}
		}
	}
	if unattested != 1 {
		t.Errorf("%d unattested pronouns, want only the feminine plural", unattested)
	}
}

// A content update may add a lesson in front of one a learner has already
// opened. The opened lesson stays open; the new one becomes available beside
// it; and nothing else about the order is relaxed: a lesson never opened
// still waits for its predecessor, and a locked lesson cannot be opened to
// get around that.
func TestAStartedLessonStaysOpenWhenALessonIsAddedBeforeIt(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	lessons := bundle.Lessons()
	one, two, three := lessons[0].Lesson.ID, lessons[1].Lesson.ID, lessons[2].Lesson.ID
	passLesson(t, c, one)
	// The learner opens the second lesson and reads its first step.
	l := decode[learning.LessonView](t, want(t, c.do("GET", "/api/v1/lessons/"+two, nil), 200))
	want(t, c.do("POST", "/api/v1/lessons/"+two+"/steps/"+url.PathEscape(l.Steps[0].ID)+"/complete", nil), 200)
	if st := lessonStatus(t, c); st[two] != "in_progress" || st[three] != "locked" {
		t.Fatalf("before the update: %v %v", st[two], st[three])
	}
	// A lesson is added in front of it. For the learner that is the state
	// "the lesson before mine is not passed": produce exactly that.
	if err := env.db.Exec("UPDATE lesson_progresses SET status = 'in_progress', completed_at = NULL WHERE user_id = ? AND lesson_id = ?", uid, one).Error; err != nil {
		t.Fatal(err)
	}
	st := lessonStatus(t, c)
	if st[one] != "in_progress" {
		t.Fatalf("the lesson in front is %q, want open", st[one])
	}
	if st[two] != "in_progress" {
		t.Fatalf("the lesson the learner had opened is now %q", st[two])
	}
	want(t, c.do("GET", "/api/v1/lessons/"+two, nil), 200)
	// Nothing else is relaxed. The third lesson was never opened: it is still
	// locked, cannot be read, and cannot be opened by posting to it.
	if st[three] != "locked" {
		t.Fatalf("a lesson never opened is %q behind an unpassed one", st[three])
	}
	want(t, c.do("GET", "/api/v1/lessons/"+three, nil), 403)
	l3 := bundle.Lesson(three).Lesson
	want(t, c.do("POST", "/api/v1/lessons/"+three+"/steps/"+url.PathEscape(l3.Steps[0].ID)+"/complete", nil), 403)
	want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "lesson", "lessonId": three}), 403)
	if n := count(t, "SELECT count(*) FROM lesson_progresses WHERE user_id = ? AND lesson_id = ?", uid, three); n != 0 {
		t.Fatal("a locked lesson acquired a progress row")
	}
	// A learner who never opened the second lesson gets no such favour.
	other, _ := signedIn(t)
	if st := lessonStatus(t, other); st[two] != "locked" {
		t.Fatalf("for a new learner the second lesson is %q", st[two])
	}
	// The opened lesson can be finished and passed; only then does the third open.
	c.completeSteps(two)
	s := c.run(c.start("lesson", two), nil)
	if !s.Summary.Checkpoint.Passed {
		t.Fatalf("the opened lesson could not be passed: %+v", s.Summary.Checkpoint)
	}
	if st := lessonStatus(t, c); st[two] != "completed" || st[three] == "locked" || st[one] != "in_progress" {
		t.Fatalf("after passing it: %v %v %v", st[one], st[two], st[three])
	}
}

// εἰμί's imperfect on the verb page: one table, not two. After the imperfect
// active lesson it lists the six persons as words. After the lesson in the
// imperfect middle/passive subsection ἤμεθα joins it and the two middle forms
// are marked as such; nothing is labelled passive.
func TestEimiImperfectIsOneTableOnTheVerbPage(t *testing.T) {
	c, _ := signedIn(t)
	passThrough := func(last string) {
		for _, ref := range bundle.Lessons() {
			if st := lessonStatus(t, c); st[ref.Lesson.ID] != "completed" {
				passLesson(t, c, ref.Lesson.ID)
			}
			if ref.Lesson.ID == last {
				return
			}
		}
		t.Fatalf("no lesson %s", last)
	}
	imperfect := func() (tables int, rows []string) {
		d := decode[learning.VerbDetail](t, want(t, c.do("GET", "/api/v1/verbs/eimi", nil), 200))
		for _, p := range d.Paradigms {
			if !strings.HasPrefix(p.Key, "impf.") {
				continue
			}
			tables++
			if p.Key != "impf.act" || p.Title != "imperfect active" {
				t.Errorf("imperfect table %q titled %q", p.Key, p.Title)
			}
			for _, f := range p.Forms {
				rows = append(rows, strings.TrimSpace(f.PN+" "+f.Surface+" "+f.VoiceNote))
			}
		}
		return tables, rows
	}
	passThrough("s2-act-9")
	if n, rows := imperfect(); n != 1 || strings.Join(rows, " | ") != "1sg ἤμην | 2sg ἦς | 3sg ἦν | 1pl ἦμεν | 2pl ἦτε | 3pl ἦσαν" {
		t.Fatalf("after the imperfect active lesson: %d table(s), %v", n, rows)
	}
	passThrough("s2-mp-eimi")
	if n, rows := imperfect(); n != 1 || strings.Join(rows, " | ") != "1sg ἤμην middle in form | 2sg ἦς | 3sg ἦν | 1pl ἦμεν | 1pl ἤμεθα middle in form | 2pl ἦτε | 3pl ἦσαν" {
		t.Fatalf("after the εἰμί lesson: %d table(s), %v", n, rows)
	}
}

// Reading a shared middle/passive form in its verse is a competence of its
// own (ADR 0011). A learner who misreads a verse is marked on that, in the
// one review engine, and nothing they know about the form is touched: not
// the voice, not the cell, not the verb.
func TestAContextualMisreadingIsTrackedApartFromMorphology(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	const lessonID = "s2-mp-3" // Reading the imperfect middle/passive in the New Testament
	for _, ref := range bundle.Lessons() {
		if ref.Lesson.ID == lessonID {
			break
		}
		passLesson(t, c, ref.Lesson.ID)
	}
	type state struct {
		Stage      int
		LastResult string
		LapseCount int
	}
	stateOf := func(target string) (st state) {
		if err := env.db.Raw("SELECT stage, last_result, lapse_count FROM review_targets WHERE user_id = ? AND target_id = ?", uid, target).Scan(&st).Error; err != nil {
			t.Fatal(err)
		}
		return st
	}
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND last_result = 'wrong'", uid); n != 0 {
		t.Fatalf("%d target(s) are marked wrong after an all-correct run", n)
	}
	c.completeSteps(lessonID)
	misread := false
	for attempt := 0; attempt < 5 && !misread; attempt++ {
		s := c.start("lesson", lessonID)
		for s.Status == "active" {
			about := s.Item.Prompt.Kind == exercise.KindGrammar && strings.Contains(s.Item.Prompt.Instruction, "is its meaning middle or passive")
			if !about || misread {
				s = c.cont(c.answer(s, true))
				continue
			}
			if s.Item.Prompt.Passage == nil || len(s.Item.Prompt.Options) != 2 {
				t.Fatalf("the question about meaning: %+v", s.Item.Prompt)
			}
			before := stateOf("voice:mp")
			s = c.answer(s, false)
			misread = true
			if fb := s.Item.Feedback; fb == nil || fb.Correct || fb.Diagnostic == "" || fb.Translation == "" {
				t.Fatalf("feedback after a misreading: %+v", fb)
			}
			// Exactly one thing is now marked wrong: reading in context.
			var wrong []string
			if err := env.db.Raw("SELECT target_id FROM review_targets WHERE user_id = ? AND last_result = 'wrong'", uid).Scan(&wrong).Error; err != nil {
				t.Fatal(err)
			}
			if len(wrong) != 1 || wrong[0] != exercise.TargetContextVoice {
				t.Fatalf("marked wrong after a contextual misreading: %v", wrong)
			}
			if after := stateOf("voice:mp"); after != before || before.Stage == 0 {
				t.Fatalf("the middle/passive voice target moved: %+v → %+v", before, after)
			}
			s = c.cont(s)
		}
		// One misreading among a dozen verses does not fail the lesson.
		if misread && !s.Summary.Checkpoint.Passed {
			t.Fatalf("the lesson was failed: %+v", s.Summary.Checkpoint)
		}
	}
	if !misread {
		t.Fatal("no question about contextual meaning in five sessions of the reading lesson")
	}
	// It is named in plain words on the review page and practised by an
	// ordinary review, on a verse.
	if err := env.db.Exec("UPDATE review_targets SET last_result = 'wrong', stage = 0, due_at = ? WHERE user_id = ? AND target_id = ?", env.app.Clock.Now(), uid, exercise.TargetContextVoice).Error; err != nil {
		t.Fatal(err)
	}
	rv := decode[learning.ReviewView](t, want(t, c.do("GET", "/api/v1/review", nil), 200))
	label := ""
	for _, tv := range rv.Targets {
		if tv.ID == exercise.TargetContextVoice {
			label = tv.Label
		}
	}
	if label != "Middle or passive? Reading a shared form in its verse" {
		t.Fatalf("label of the contextual target: %q", label)
	}
	s := c.start("review", "")
	var snaps []string
	if err := env.db.Raw("SELECT snapshot::text FROM session_items WHERE session_id = ?", s.ID).Scan(&snaps).Error; err != nil {
		t.Fatal(err)
	}
	practised := false
	for _, raw := range snaps {
		practised = practised || (strings.Contains(raw, `"target": "ctx:voice"`) || strings.Contains(raw, `"target":"ctx:voice"`))
	}
	if !practised {
		t.Fatalf("a review with the contextual target due does not practise it (%d questions)", len(snaps))
	}
	if done := c.run(s, nil); done.Status != "completed" {
		t.Fatalf("review did not complete: %s", done.Status)
	}
}

// Verse questions prefer verses the learner has not met lately (ADR 0012).
// What "lately" means is read from the learner's own latest sessions, a
// bounded list, newest first, of canonical verse references; the session is
// then exactly what the planner gives for that list and the session's seed.
func TestVerseQuestionsKnowWhatTheLearnerMetLately(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	var reading *content.LessonRef
	for _, ref := range bundle.Lessons() {
		if ref.Lesson.Kind == content.LessonCapstone {
			reading = ref
			break
		}
		passLesson(t, c, ref.Lesson.ID)
	}
	eng := &exercise.Engine{B: bundle}
	lex, con := bundle.TaughtThrough(reading.Index)
	sc := exercise.Scope{Lexemes: lex, Concepts: con}
	type stored struct {
		ID   string
		Seed int64
	}
	keysOf := func(sessionID string) (keys []string) {
		if err := env.db.Raw("SELECT item_key FROM session_items WHERE session_id = ? AND NOT remedial ORDER BY position", sessionID).Scan(&keys).Error; err != nil {
			t.Fatal(err)
		}
		return keys
	}
	planned := func(seed int64, seen []string) (keys []string) {
		plan, err := eng.Plan(exercise.PlanInput{Lesson: reading, Scope: sc, Seed: seed, Seen: seen})
		if err != nil {
			t.Fatal(err)
		}
		for _, pl := range plan {
			keys = append(keys, pl.Item.Key)
		}
		return keys
	}
	c.completeSteps(reading.Lesson.ID)
	var seen []string // newest first
	for round := 1; round <= 3; round++ {
		s := c.start("lesson", reading.Lesson.ID)
		var row stored
		if err := env.db.Raw("SELECT id::text AS id, seed FROM learning_sessions WHERE id = ?", s.ID).Scan(&row).Error; err != nil {
			t.Fatal(err)
		}
		got := keysOf(s.ID)
		if want := planned(row.Seed, seen); strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Fatalf("round %d: the session is not the plan for its seed and the %d verses met before:\n got %v\nwant %v", round, len(seen), got, want)
		}
		if round > 1 {
			if same := planned(row.Seed, nil); strings.Join(got, "\n") == strings.Join(same, "\n") {
				t.Logf("round %d: with so few verses in scope the list changed nothing", round)
			}
		}
		// This session's verses become the newest of what was met, last question first.
		var latest []string
		in := map[string]bool{}
		for i := len(got) - 1; i >= 0; i-- {
			ps := bundle.Passage(exercise.PassageOfKey(got[i]))
			if ps == nil {
				t.Fatalf("round %d: %s shows no verse", round, got[i])
			}
			for _, ref := range ps.Verses {
				if in[ref] {
					t.Fatalf("round %d: %s twice in one session", round, ref)
				}
				in[ref] = true
				latest = append(latest, ref)
			}
		}
		for _, ref := range seen {
			if !in[ref] {
				in[ref] = true
				latest = append(latest, ref)
			}
		}
		seen = latest
		c.run(s, nil)
	}
	// The lookup is bounded: it reads the latest sessions through the index
	// on (user, created) and nothing older.
	var plan []string
	if err := env.db.Raw("EXPLAIN SELECT id FROM learning_sessions WHERE user_id = ? ORDER BY created_at DESC LIMIT 40", uid).Scan(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if n := count(t, "SELECT count(*) FROM pg_indexes WHERE tablename = 'learning_sessions' AND indexname = 'idx_learning_sessions_user_created'"); n != 1 {
		t.Fatalf("the index for a learner's latest sessions is missing (plan: %v)", plan)
	}
}

// A lesson revisited keeps to its own grammatical scope, whatever the
// learner has learned since (ADR 0013). The reported case: someone who has
// started the imperfect goes back to the present challenge and is asked
// about ἐλάλει. Every question of the revisited session, the retry of a
// missed one included, must be a present.
func TestARevisitedLessonKeepsToItsScope(t *testing.T) {
	c, email := signedIn(t)
	uid := userID(t, email)
	var challenge, next *content.LessonRef
	for _, ref := range bundle.Lessons() {
		if challenge != nil {
			next = ref
			break
		}
		passLesson(t, c, ref.Lesson.ID)
		if ref.Lesson.Kind == content.LessonChallenge {
			challenge = ref
		}
	}
	if challenge.Lesson.ID != "s1-challenge" || next.Section.Tense != "impf" {
		t.Fatalf("challenge %s, next %s", challenge.Lesson.ID, next.Lesson.ID)
	}
	// On into the imperfect: the learner now knows imperfect forms, and has
	// review targets for them.
	passLesson(t, c, next.Lesson.ID)
	if n := count(t, "SELECT count(*) FROM review_targets WHERE user_id = ? AND target_id = 'tense:impf'", uid); n != 1 {
		t.Fatal("the learner has not met the imperfect")
	}
	// Everything they know about the imperfect is weak and due right now.
	if err := env.db.Exec("UPDATE review_targets SET last_result = 'wrong', lapse_count = 2, stage = 0, due_at = ? WHERE user_id = ?", env.app.Clock.Now(), uid).Error; err != nil {
		t.Fatal(err)
	}
	tenses := func(sessionID, want string) map[string]int {
		var snaps []string
		if err := env.db.Raw("SELECT snapshot::text FROM session_items WHERE session_id = ? ORDER BY position", sessionID).Scan(&snaps).Error; err != nil {
			t.Fatal(err)
		}
		out := map[string]int{}
		for _, raw := range snaps {
			var it struct {
				FormID string `json:"formId"`
				Prompt struct {
					Options []struct {
						Text string `json:"text"`
						Lang string `json:"lang"`
					} `json:"options"`
				} `json:"prompt"`
			}
			if err := json.Unmarshal([]byte(raw), &it); err != nil {
				t.Fatal(err)
			}
			if f := bundle.Form(it.FormID); f != nil {
				out[f.Features.Tense]++
			}
			// Greek choices too: no form of another tense is offered either.
			for _, o := range it.Prompt.Options {
				if o.Lang != "grc" {
					continue
				}
				for _, h := range bundle.Homographs(o.Text) {
					if h.Features.Tense != want {
						out["choice:"+h.Features.Tense]++
					}
				}
			}
		}
		return out
	}
	for round := 0; round < 3; round++ {
		s := c.start("lesson", challenge.Lesson.ID)
		if got := tenses(s.ID, "pres"); len(got) != 1 || got["pres"] == 0 {
			t.Fatalf("round %d: the present challenge, revisited, asks about %v", round, got)
		}
		// Miss the first two questions: their retries stay in the present too.
		s = c.run(s, map[int]bool{0: true, 1: true})
		if got := tenses(s.ID, "pres"); len(got) != 1 || got["pres"] == 0 {
			t.Fatalf("round %d: after two misses the session holds %v", round, got)
		}
		if n := count(t, "SELECT count(*) FROM session_items WHERE session_id = ? AND remedial", s.ID); n == 0 {
			t.Fatalf("round %d: no retry was added", round)
		}
	}
	// The imperfect lesson itself, revisited: imperfects only, since its
	// focus is the imperfect active and nothing in it is compared.
	s := c.start("lesson", next.Lesson.ID)
	if got := tenses(s.ID, "impf"); len(got) != 1 || got["impf"] == 0 {
		t.Fatalf("%s asks about %v", next.Lesson.ID, got)
	}
	c.run(s, nil)
	// What is due from elsewhere is not lost: a review still ranges over both tenses.
	seen := map[string]int{}
	for i := 0; i < 4 && len(seen) < 2; i++ {
		r := c.start("review", "")
		for k, v := range tenses(r.ID, "") {
			if strings.HasPrefix(k, "choice:") {
				continue
			}
			seen[k] += v
		}
		c.run(r, nil)
		if err := env.db.Exec("UPDATE review_targets SET last_result = 'wrong', stage = 0, due_at = ? WHERE user_id = ?", env.app.Clock.Now(), uid).Error; err != nil {
			t.Fatal(err)
		}
	}
	if seen["pres"] == 0 || seen["impf"] == 0 {
		t.Fatalf("review sessions cover %v; want present and imperfect", seen)
	}
}

// The retry of a missed question in a filtered practice session stays inside
// the filter the learner chose: the session stores it, and the retry is
// planned with it.
func TestARetryKeepsThePracticeFilter(t *testing.T) {
	c, _ := signedIn(t)
	passLesson(t, c, first())
	for round := 0; round < 3; round++ {
		s := decode[learning.SessionView](t, want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "practice", "verbId": "pisteuo"}), 200))
		wrong := map[int]bool{}
		for i := 0; i < 20; i++ {
			wrong[i] = true
		}
		s = c.run(s, wrong)
		var snaps []string
		if err := env.db.Raw("SELECT snapshot::text FROM session_items WHERE session_id = ? AND remedial", s.ID).Scan(&snaps).Error; err != nil {
			t.Fatal(err)
		}
		if len(snaps) == 0 {
			t.Fatalf("round %d: no retry was added", round)
		}
		for _, raw := range snaps {
			var it struct {
				Key      string `json:"key"`
				LexemeID string `json:"lexemeId"`
			}
			if err := json.Unmarshal([]byte(raw), &it); err != nil {
				t.Fatal(err)
			}
			if it.LexemeID != "pisteuo" {
				t.Errorf("round %d: a practice session filtered to πιστεύω retried with %s", round, it.Key)
			}
		}
	}
}

// learnerAfter signs in a learner who passed every lesson through the given
// one under an earlier content version, and was never shown one verb or concept
// (none, if missing is empty).
func learnerAfter(t *testing.T, passed, missing string) (*client, string) {
	t.Helper()
	c, email := signedIn(t)
	uid := userID(t, email)
	id, now := uuid.MustParse(uid), env.app.Clock.Now()
	lex, con := bundle.TaughtThrough(bundle.Lesson(passed).Index)
	delete(lex, missing)
	delete(con, missing)
	var rows []any
	for _, ref := range bundle.Lessons()[:bundle.Lesson(passed).Index+1] {
		rows = append(rows, &store.LessonProgress{UserID: id, LessonID: ref.Lesson.ID, ContentVersion: "earlier", Status: learning.LessonCompleted, SeenSteps: []string{}, StartedAt: now, CompletedAt: &now})
	}
	for v := range lex {
		rows = append(rows, &store.UserLexeme{UserID: id, LexemeID: v, IntroducedAt: now, ContentVersion: "earlier"})
	}
	for v := range con {
		rows = append(rows, &store.UserConcept{UserID: id, ConceptID: v, IntroducedAt: now, ContentVersion: "earlier"})
	}
	for _, row := range rows {
		if err := env.db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	return c, uid
}

func getLesson(t *testing.T, c *client, id string) learning.LessonView {
	t.Helper()
	return decode[learning.LessonView](t, want(t, c.do("GET", "/api/v1/lessons/"+id, nil), 200))
}

// unseenSteps lists the steps a learner still has to read, in order.
func unseenSteps(l learning.LessonView) []string {
	var out []string
	for _, st := range l.Steps {
		if !st.Seen {
			out = append(out, st.ID)
		}
	}
	return out
}

func TestAVerbAddedToAPassedLessonIsStillTaught(t *testing.T) {
	var verb content.LessonStep
	for _, step := range bundle.Lesson(first()).Lesson.Steps {
		if step.Kind == content.StepLexeme {
			verb = step
			break
		}
	}
	if verb.LexemeID == "" {
		t.Fatal("the first lesson needs a verb for this test")
	}
	c, uid := learnerAfter(t, first(), verb.LexemeID)
	path := "/api/v1/verbs/" + url.PathEscape(verb.LexemeID)
	want(t, c.do("GET", path, nil), 404)
	l := getLesson(t, c, first())
	if u := unseenSteps(l); l.Status != learning.LessonCompleted || l.PracticeReady || len(u) != 1 || u[0] != verb.ID {
		t.Fatalf("passed lesson: status %s, practice ready %v, still to read %v", l.Status, l.PracticeReady, u)
	}
	next := getLesson(t, c, second())
	if next.Status != learning.LessonAvailable || len(next.Steps) == 0 || next.Steps[0].ID != verb.ID || next.Steps[0].Seen {
		t.Fatal("the next lesson should stay open and start with the missing verb")
	}
	complete := "/api/v1/lessons/" + first() + "/steps/" + url.PathEscape(verb.ID) + "/complete"
	want(t, c.do("POST", complete, nil), 200)
	want(t, c.do("POST", complete, nil), 200)
	want(t, c.do("GET", path, nil), 200)
	if n := count(t, "SELECT count(*) FROM user_lexemes WHERE user_id = ? AND lexeme_id = ?", uid, verb.LexemeID); n != 1 {
		t.Fatalf("verb recorded %d times", n)
	}
	if l := getLesson(t, c, first()); l.Status != learning.LessonCompleted || !l.PracticeReady {
		t.Fatal("the lesson should still be completed and ready for practice")
	}
	if next := getLesson(t, c, second()); len(next.Steps) != len(bundle.Lesson(second()).Lesson.Steps) {
		t.Fatal("the verb should not be taught twice")
	}
}

// A content update may also move a concept into a lesson the learner has
// already passed (ADR 0018: the rule of ψ and ξ went from s3-act-2 to
// s3-act-1). Nobody is left without it: a learner who had passed the first
// lesson and not reached the rule is shown its step at the head of the next
// lesson, and only then asked γράψομεν.
func TestAConceptMovedIntoAPassedLessonIsStillTaught(t *testing.T) {
	const passed, next, rule = "s3-act-1", "s3-act-2", "rule:stop-sigma"
	step := passed + ":concept:" + rule
	own := len(bundle.Lesson(next).Lesson.Steps)

	c, uid := learnerAfter(t, passed, rule)
	l := getLesson(t, c, next)
	if len(l.Steps) != own+1 || l.Steps[0].ID != step || l.Steps[0].Seen || l.PracticeReady {
		t.Fatalf("%s opens with %s (seen %v), %d steps for %d of its own", next, l.Steps[0].ID, l.Steps[0].Seen, len(l.Steps), own)
	}
	// It is a step like any other: it comes first, and practice waits for it.
	want(t, c.do("POST", "/api/v1/lessons/"+next+"/steps/"+url.PathEscape(l.Steps[1].ID)+"/complete", nil), 409)
	want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "lesson", "lessonId": next}), 403)
	for i, st := range l.Steps {
		after := decode[learning.LessonView](t, want(t, c.do("POST", "/api/v1/lessons/"+next+"/steps/"+url.PathEscape(st.ID)+"/complete", nil), 200))
		if len(after.Steps) != own+1 || !after.Steps[i].Seen {
			t.Fatalf("after step %s the lesson has %d steps", st.ID, len(after.Steps))
		}
	}
	if n := count(t, "SELECT count(*) FROM user_concepts WHERE user_id = ? AND concept_id = ?", uid, rule); n != 1 {
		t.Fatal("the rule was shown and not recorded as taught")
	}
	s := c.start("lesson", next)
	if n := count(t, "SELECT count(*) FROM session_items WHERE session_id = ? AND snapshot->>'formId' ~ '^(grapho|blepo|pempo|doxazo|didasko|echo)[.]'", s.ID); n == 0 {
		t.Error("the practice still leaves out every verb that needs the rule")
	}

	// A learner who was taught it sees the lesson as it is written.
	c, _ = learnerAfter(t, passed, "")
	if l := getLesson(t, c, next); len(l.Steps) != own || l.Steps[0].ID == step {
		t.Fatalf("a learner who knows the rule is shown it again: %d steps for %d", len(l.Steps), own)
	}
}

// The same learner may go back to the passed lesson instead of on to the next
// one. The step added to it is new to them although the lesson is completed:
// it is shown before the lesson is practised again, and that practice then
// covers the verbs that need it. The lesson stays completed throughout.
func TestAPassedLessonTeachesWhatWasAddedBeforeItIsPractisedAgain(t *testing.T) {
	const passed, next, rule = "s3-act-1", "s3-act-2", "rule:stop-sigma"
	step := passed + ":concept:" + rule
	complete := func(c *client, lesson string) learning.LessonView {
		return decode[learning.LessonView](t, want(t, c.do("POST", "/api/v1/lessons/"+lesson+"/steps/"+url.PathEscape(step)+"/complete", nil), 200))
	}
	waits := func(c *client, lesson string) {
		t.Helper()
		l := getLesson(t, c, lesson)
		if u := unseenSteps(l); l.Status != learning.LessonCompleted || l.PracticeReady || len(u) != 1 || u[0] != step {
			t.Fatalf("%s is %s, practice ready %v, still to read %v; want only %s", lesson, l.Status, l.PracticeReady, u, step)
		}
		want(t, c.do("POST", "/api/v1/sessions", map[string]string{"kind": "lesson", "lessonId": lesson}), 403)
	}
	ready := func(l learning.LessonView) {
		t.Helper()
		if u := unseenSteps(l); l.Status != learning.LessonCompleted || !l.PracticeReady || len(u) != 0 {
			t.Fatalf("%s is %s, practice ready %v, still to read %v", l.ID, l.Status, l.PracticeReady, u)
		}
	}

	c, uid := learnerAfter(t, passed, rule)
	waits(c, passed)
	ready(complete(c, passed))
	complete(c, passed) // idempotent
	if n := count(t, "SELECT count(*) FROM user_concepts WHERE user_id = ? AND concept_id = ?", uid, rule); n != 1 {
		t.Fatal("the rule was shown and not recorded as taught")
	}
	// Taught here, it is not taught a second time in the next lesson, which
	// is as open as it was.
	if l := getLesson(t, c, next); l.Status != learning.LessonAvailable || len(l.Steps) != len(bundle.Lesson(next).Lesson.Steps) {
		t.Fatalf("%s is %s with %d steps", next, l.Status, len(l.Steps))
	}
	s := c.start("lesson", passed)
	if n := count(t, "SELECT count(*) FROM session_items WHERE session_id = ? AND snapshot->>'formId' ~ '^(grapho|blepo|pempo|doxazo)[.]'", s.ID); n == 0 {
		t.Error("practised again, the lesson still leaves out every verb that needs the rule")
	}

	// A later lesson passed without the rule waits for it too.
	c, _ = learnerAfter(t, next, rule)
	waits(c, next)
	ready(complete(c, next))
	ready(getLesson(t, c, passed))

	// A learner who was taught it reads nothing twice.
	c, _ = learnerAfter(t, next, "")
	ready(getLesson(t, c, passed))
	ready(getLesson(t, c, next))
	c.start("lesson", passed)
}
