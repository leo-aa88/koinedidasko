package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gombit-dev/gombit/contract"
	"go.uber.org/zap"

	"github.com/leo-aa88/koinedidasko/internal/authn"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/learning"
	"github.com/leo-aa88/koinedidasko/internal/store"
)

type data[T any] struct {
	Body contract.Data[T]
}

func ok[T any](v T) *data[T] { return &data[T]{Body: contract.Data[T]{Data: v}} }

// ---- DTOs ------------------------------------------------------------------

// UserView is the signed-in learner.
type UserView struct {
	ID                string `json:"id"`
	Email             string `json:"email"`
	Timezone          string `json:"timezone"`
	TimezoneConfirmed bool   `json:"timezoneConfirmed"`
	DailyGoal         int    `json:"dailyGoal"`
}

// MeView is the learner with a small summary.
type MeView struct {
	User  UserView       `json:"user"`
	Stats learning.Stats `json:"stats"`
	// CanDeleteNow is true while the sign-in is recent enough to delete the
	// account without a fresh link.
	CanDeleteNow   bool   `json:"canDeleteNow"`
	ContentVersion string `json:"contentVersion"`
	ReleaseStatus  string `json:"releaseStatus"`
}

// SessionState answers GET /auth/session.
type SessionState struct {
	// Me is the signed-in learner, or null when nobody is signed in.
	Me *MeView `json:"me"`
}

func userView(u store.User) UserView {
	return UserView{ID: u.ID.String(), Email: u.EmailDisplay, Timezone: u.Timezone, TimezoneConfirmed: u.TimezoneConfirmed, DailyGoal: u.DailyGoal}
}

// Accepted is the neutral answer to a link request.
type Accepted struct {
	Accepted bool `json:"accepted"`
}

// OK is a bare success.
type OK struct {
	OK bool `json:"ok"`
}

// SourceView is one corpus on the Sources page.
type SourceView struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Edition         string `json:"edition"`
	Repository      string `json:"repository"`
	Revision        string `json:"revision"`
	License         string `json:"license"`
	LicenseURL      string `json:"licenseUrl"`
	Attribution     string `json:"attribution"`
	InclusionPolicy string `json:"inclusionPolicy"`
	Modifications   string `json:"modifications"`
}

// SourcesView is the attribution and methods page.
type SourcesView struct {
	ContentVersion string       `json:"contentVersion"`
	ReleaseStatus  string       `json:"releaseStatus"`
	Hash           string       `json:"hash"`
	Sources        []SourceView `json:"sources"`
	Conventions    []string     `json:"conventions"`
	Methods        []string     `json:"methods"`
	// ReviewPending counts editorial review units not yet approved.
	ReviewPending int `json:"reviewPending"`
	ReviewTotal   int `json:"reviewTotal"`
}

// ---- registration ----------------------------------------------------------

// Register mounts every route.
func (a *API) Register(api huma.API) {
	p := a.Prefix
	auth := huma.Middlewares{a.requireUser(api)}
	public := func(id, method, path, summary string, maxBody int64) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: p + path, Summary: summary, Tags: []string{"Auth"}, MaxBodyBytes: maxBody}
	}
	private := func(id, method, path, summary, tag string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: p + path, Summary: summary, Tags: []string{tag}, Middlewares: auth, MaxBodyBytes: 16 << 10,
			Security: []map[string][]string{{"session": {}}}}
	}

	// --- auth ---
	huma.Register(api, public("csrf", http.MethodGet, "/auth/csrf", "Ensure the CSRF cookie exists", 0), func(ctx context.Context, _ *struct{}) (*data[OK], error) {
		return ok(OK{OK: true}), nil
	})

	op := public("request-link", http.MethodPost, "/auth/link", "Request a sign-in link", 2<<10)
	op.DefaultStatus = http.StatusAccepted
	type linkIn struct {
		Body struct {
			Email string `json:"email" minLength:"3" maxLength:"254" doc:"Email address to send the sign-in link to"`
		}
	}
	huma.Register(api, op, func(ctx context.Context, in *linkIn) (*data[Accepted], error) {
		ip, _ := ctx.Value(ipKey{}).(string)
		switch err := a.Auth.RequestLink(ctx, in.Body.Email, ip); {
		case errors.Is(err, authn.ErrInvalidEmail):
			return nil, contract.WithContext(ctx, contract.Validation("That does not look like an email address.", map[string][]string{"email": {"enter a valid email address"}}))
		case errors.Is(err, authn.ErrRateLimited):
			return nil, contract.WithContext(ctx, contract.RateLimited("Too many requests. Please wait a few minutes and try again."))
		case err != nil:
			return nil, a.fromDomain(ctx, err)
		}
		// Always the same answer, whether or not the address has an account.
		return ok(Accepted{Accepted: true}), nil
	})

	type confirmIn struct {
		Body struct {
			Token string `json:"token" minLength:"20" maxLength:"128" doc:"The token from the sign-in link"`
		}
	}
	type confirmOut struct {
		SetCookie http.Cookie `header:"Set-Cookie"`
		Body      contract.Data[UserView]
	}
	huma.Register(api, public("confirm-link", http.MethodPost, "/auth/confirm", "Consume a sign-in link and start a session", 2<<10), func(ctx context.Context, in *confirmIn) (*confirmOut, error) {
		ip, _ := ctx.Value(ipKey{}).(string)
		if allowed, err := a.Auth.Allow(ctx, "confirm-ip", ip, 30, 15*time.Minute); err != nil {
			return nil, a.fromDomain(ctx, err)
		} else if !allowed {
			return nil, contract.WithContext(ctx, contract.RateLimited("Too many attempts. Please wait a few minutes."))
		}
		token, user, err := a.Auth.Confirm(ctx, in.Body.Token)
		if errors.Is(err, authn.ErrInvalidToken) {
			return nil, contract.WithContext(ctx, contract.Authentication(authn.ErrInvalidToken.Error()))
		}
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return &confirmOut{SetCookie: a.sessionCookie(token, int(a.Auth.Config().SessionAbsolute.Seconds())), Body: contract.Data[UserView]{Data: userView(user)}}, nil
	})

	type logoutOut struct {
		SetCookie http.Cookie `header:"Set-Cookie"`
		Body      contract.Data[OK]
	}
	type cookieIn struct {
		Session http.Cookie `cookie:"__Host-kd_session"`
		Dev     http.Cookie `cookie:"kd_session"`
	}
	huma.Register(api, public("logout", http.MethodPost, "/auth/logout", "End the session", 1<<10), func(ctx context.Context, in *cookieIn) (*logoutOut, error) {
		for _, v := range []string{in.Session.Value, in.Dev.Value} {
			if err := a.Auth.Logout(ctx, v); err != nil {
				return nil, a.fromDomain(ctx, err)
			}
		}
		return &logoutOut{SetCookie: a.sessionCookie("", -1), Body: contract.Data[OK]{Data: OK{OK: true}}}, nil
	})

	// --- account ---
	meView := func(ctx context.Context, u store.User, sess store.AuthSession) (*MeView, error) {
		st, err := a.Learn.Stats(ctx, u)
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return &MeView{User: userView(u), Stats: st, CanDeleteNow: a.Clock.Now().Sub(sess.CreatedAt) <= a.Auth.Config().RecentAuth,
			ContentVersion: a.Bundle.Manifest.ContentVersion, ReleaseStatus: a.Bundle.Manifest.ReleaseStatus}, nil
	}
	me := func(ctx context.Context, u store.User) (*data[MeView], error) {
		v, err := meView(ctx, u, who(ctx).session)
		if err != nil {
			return nil, err
		}
		return ok(*v), nil
	}
	// "Is anyone signed in?" is a question, not a protected resource: it
	// answers 200 either way, so that a visitor's first page load makes no
	// failed request. Everything else about the learner stays behind /me.
	huma.Register(api, public("auth-session", http.MethodGet, "/auth/session", "Who is signed in, if anyone", 0), func(ctx context.Context, in *cookieIn) (*data[SessionState], error) {
		token := in.Dev.Value
		if a.Cfg.SecureCookies {
			token = in.Session.Value
		}
		if token == "" {
			return ok(SessionState{}), nil
		}
		user, sess, err := a.Auth.Authenticate(ctx, token)
		if errors.Is(err, authn.ErrNoSession) {
			return ok(SessionState{}), nil
		}
		if err != nil {
			a.Log.Error("auth: session lookup failed", zap.Error(err))
			return nil, contract.WithContext(ctx, contract.Internal("request failed"))
		}
		v, err := meView(ctx, user, sess)
		if err != nil {
			return nil, err
		}
		return ok(SessionState{Me: v}), nil
	})
	huma.Register(api, private("get-me", http.MethodGet, "/me", "The signed-in learner", "Account"), func(ctx context.Context, _ *struct{}) (*data[MeView], error) {
		return me(ctx, who(ctx).user)
	})
	type patchIn struct {
		Body struct {
			Timezone  *string `json:"timezone,omitempty" maxLength:"64" doc:"IANA time zone, e.g. America/Sao_Paulo. Applies from now on; past streak days are not recalculated."`
			DailyGoal *int    `json:"dailyGoal,omitempty" minimum:"1" maximum:"3" doc:"Sessions per day"`
		}
	}
	huma.Register(api, private("update-me", http.MethodPatch, "/me", "Change time zone or daily goal", "Account"), func(ctx context.Context, in *patchIn) (*data[MeView], error) {
		u := who(ctx).user
		upd := map[string]any{}
		if in.Body.Timezone != nil {
			if _, err := time.LoadLocation(*in.Body.Timezone); err != nil || *in.Body.Timezone == "" || *in.Body.Timezone == "Local" {
				return nil, contract.WithContext(ctx, contract.Validation("Unknown time zone.", map[string][]string{"timezone": {"use an IANA zone such as Europe/Lisbon"}}))
			}
			upd["timezone"], upd["timezone_confirmed"] = *in.Body.Timezone, true
			u.Timezone, u.TimezoneConfirmed = *in.Body.Timezone, true
		}
		if in.Body.DailyGoal != nil {
			upd["daily_goal"] = *in.Body.DailyGoal
			u.DailyGoal = *in.Body.DailyGoal
		}
		if len(upd) > 0 {
			if err := a.Learn.DB.WithContext(ctx).Model(&store.User{}).Where("id = ?", u.ID).Updates(upd).Error; err != nil {
				return nil, a.fromDomain(ctx, err)
			}
		}
		return me(ctx, u)
	})
	type deleteIn struct {
		Body struct {
			Confirm string `json:"confirm" doc:"Must be the word DELETE"`
		}
	}
	huma.Register(api, private("delete-me", http.MethodDelete, "/me", "Delete the account and all its data", "Account"), func(ctx context.Context, in *deleteIn) (*logoutOut, error) {
		if in.Body.Confirm != "DELETE" {
			return nil, contract.WithContext(ctx, contract.Validation("Type DELETE to confirm.", map[string][]string{"confirm": {"must be DELETE"}}))
		}
		pr := who(ctx)
		switch err := a.Auth.DeleteAccount(ctx, pr.user, pr.session); {
		case errors.Is(err, authn.ErrReauthNeeded):
			return nil, contract.WithContext(ctx, contract.Authorization("For your safety, sign out, request a fresh sign-in link and delete the account within 15 minutes of signing in."))
		case err != nil:
			return nil, a.fromDomain(ctx, err)
		}
		return &logoutOut{SetCookie: a.sessionCookie("", -1), Body: contract.Data[OK]{Data: OK{OK: true}}}, nil
	})

	// --- curriculum and lessons ---
	huma.Register(api, private("get-curriculum", http.MethodGet, "/curriculum", "The six-section path with lesson statuses", "Learning"), func(ctx context.Context, _ *struct{}) (*data[*learning.CurriculumView], error) {
		v, err := a.Learn.Curriculum(ctx, who(ctx).user.ID)
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return ok(v), nil
	})
	type lessonIn struct {
		ID string `path:"id" maxLength:"64"`
	}
	huma.Register(api, private("get-lesson", http.MethodGet, "/lessons/{id}", "An unlocked lesson with its teaching steps", "Learning"), func(ctx context.Context, in *lessonIn) (*data[*learning.LessonView], error) {
		v, err := a.Learn.Lesson(ctx, who(ctx).user.ID, in.ID)
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return ok(v), nil
	})
	type stepIn struct {
		ID     string `path:"id" maxLength:"64"`
		StepID string `path:"stepId" maxLength:"160"`
	}
	huma.Register(api, private("complete-step", http.MethodPost, "/lessons/{id}/steps/{stepId}/complete", "Mark a teaching step as viewed (idempotent)", "Learning"), func(ctx context.Context, in *stepIn) (*data[*learning.LessonView], error) {
		v, err := a.Learn.CompleteStep(ctx, who(ctx).user.ID, in.ID, in.StepID)
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return ok(v), nil
	})

	// --- verbs ---
	type verbsIn struct {
		Q       string `query:"q" maxLength:"60" doc:"Greek or English search text"`
		Page    int    `query:"page" minimum:"1" default:"1"`
		PerPage int    `query:"per_page" minimum:"1" maximum:"60" default:"60"`
	}
	huma.Register(api, private("list-verbs", http.MethodGet, "/verbs", "Unlocked verb cards", "Verbs"), func(ctx context.Context, in *verbsIn) (*data[*learning.VerbList], error) {
		v, err := a.Learn.Verbs(ctx, who(ctx).user.ID, in.Q, in.Page, in.PerPage)
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return ok(v), nil
	})
	type idIn struct {
		ID string `path:"id" maxLength:"96"`
	}
	huma.Register(api, private("get-verb", http.MethodGet, "/verbs/{id}", "One unlocked verb with its learned forms", "Verbs"), func(ctx context.Context, in *idIn) (*data[*learning.VerbDetail], error) {
		v, err := a.Learn.Verb(ctx, who(ctx).user.ID, in.ID)
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return ok(v), nil
	})
	huma.Register(api, private("get-form", http.MethodGet, "/forms/{id}", "The assembly of one learned form", "Verbs"), func(ctx context.Context, in *idIn) (*data[*learning.WorkedView], error) {
		v, err := a.Learn.Form(ctx, who(ctx).user.ID, in.ID)
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return ok(v), nil
	})

	// --- sessions ---
	type startIn struct {
		Body struct {
			Kind     string `json:"kind" enum:"lesson,review,practice"`
			LessonID string `json:"lessonId,omitempty" maxLength:"64"`
			Tense    string `json:"tense,omitempty" maxLength:"12" doc:"Review filter: tense code, “ptcp.” before it for participles"`
			VerbID   string `json:"verbId,omitempty" maxLength:"64" doc:"Review filter: verb id"`
		}
	}
	sess := func(v *learning.SessionView, err error, ctx context.Context) (*data[*learning.SessionView], error) {
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return ok(v), nil
	}
	huma.Register(api, private("start-session", http.MethodPost, "/sessions", "Create a session, or resume the matching active one", "Sessions"), func(ctx context.Context, in *startIn) (*data[*learning.SessionView], error) {
		v, err := a.Learn.Start(ctx, who(ctx).user.ID, learning.StartInput{Kind: in.Body.Kind, LessonID: in.Body.LessonID,
			Filter: exercise.Filter{Tense: in.Body.Tense, LexemeID: in.Body.VerbID}})
		return sess(v, err, ctx)
	})
	type sessionIn struct {
		ID string `path:"id" maxLength:"36"`
	}
	huma.Register(api, private("get-session", http.MethodGet, "/sessions/{id}", "Session state: the current question, saved feedback or the summary", "Sessions"), func(ctx context.Context, in *sessionIn) (*data[*learning.SessionView], error) {
		v, err := a.Learn.Session(ctx, who(ctx).user.ID, in.ID)
		return sess(v, err, ctx)
	})
	type itemIn struct {
		ID     string `path:"id" maxLength:"36"`
		ItemID string `path:"itemId" maxLength:"36"`
	}
	huma.Register(api, private("use-hint", http.MethodPost, "/sessions/{id}/items/{itemId}/hint", "Reveal the hint; the answer no longer counts as independent", "Sessions"), func(ctx context.Context, in *itemIn) (*data[*learning.SessionView], error) {
		v, err := a.Learn.Hint(ctx, who(ctx).user.ID, in.ID, in.ItemID)
		return sess(v, err, ctx)
	})
	type answerIn struct {
		ID     string `path:"id" maxLength:"36"`
		ItemID string `path:"itemId" maxLength:"36"`
		Body   struct {
			IdempotencyKey string `json:"idempotencyKey" minLength:"8" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
			Response       struct {
				OptionID string            `json:"optionId,omitempty" maxLength:"32"`
				PieceIDs []string          `json:"pieceIds,omitempty" maxItems:"16"`
				Text     string            `json:"text,omitempty" maxLength:"120"`
				Fields   map[string]string `json:"fields,omitempty"`
			} `json:"response"`
		}
	}
	huma.Register(api, private("answer-item", http.MethodPost, "/sessions/{id}/items/{itemId}/answer", "Submit a response; returns the grade and feedback", "Sessions"), func(ctx context.Context, in *answerIn) (*data[*learning.SessionView], error) {
		r := in.Body.Response
		if len(r.Fields) > 8 {
			return nil, contract.WithContext(ctx, contract.Validation("Too many fields.", nil))
		}
		v, err := a.Learn.Answer(ctx, who(ctx).user.ID, in.ID, in.ItemID,
			exercise.Response{OptionID: r.OptionID, PieceIDs: r.PieceIDs, Text: r.Text, Fields: r.Fields}, in.Body.IdempotencyKey)
		return sess(v, err, ctx)
	})
	huma.Register(api, private("continue-item", http.MethodPost, "/sessions/{id}/items/{itemId}/continue", "Acknowledge feedback and advance (or finish)", "Sessions"), func(ctx context.Context, in *itemIn) (*data[*learning.SessionView], error) {
		v, err := a.Learn.Continue(ctx, who(ctx).user.ID, in.ID, in.ItemID)
		return sess(v, err, ctx)
	})
	huma.Register(api, private("abandon-session", http.MethodPost, "/sessions/{id}/abandon", "End an active session, keeping its answers", "Sessions"), func(ctx context.Context, in *sessionIn) (*data[*learning.SessionView], error) {
		v, err := a.Learn.Abandon(ctx, who(ctx).user.ID, in.ID)
		return sess(v, err, ctx)
	})

	// --- review and progress ---
	type reviewIn struct {
		Tense string `query:"tense" maxLength:"12"`
		Verb  string `query:"verb" maxLength:"64"`
	}
	huma.Register(api, private("get-review", http.MethodGet, "/review", "Due and weak targets with filters", "Review"), func(ctx context.Context, in *reviewIn) (*data[*learning.ReviewView], error) {
		v, err := a.Learn.Review(ctx, who(ctx).user.ID, exercise.Filter{Tense: in.Tense, LexemeID: in.Verb})
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return ok(v), nil
	})
	huma.Register(api, private("get-progress", http.MethodGet, "/progress", "Learned, weak and retained material; XP, streak, achievements", "Review"), func(ctx context.Context, _ *struct{}) (*data[*learning.ProgressView], error) {
		v, err := a.Learn.Progress(ctx, who(ctx).user)
		if err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		return ok(v), nil
	})

	// --- sources (public) ---
	src := huma.Operation{OperationID: "get-sources", Method: http.MethodGet, Path: p + "/sources", Summary: "Corpus editions, licences, attribution and methods", Tags: []string{"Sources"}}
	huma.Register(api, src, func(ctx context.Context, _ *struct{}) (*data[SourcesView], error) {
		return ok(a.sources()), nil
	})

	if a.Cfg.TestHooks || a.DevMail != nil {
		a.registerDev(api)
	}
}

func (a *API) sources() SourcesView {
	m := a.Bundle.Manifest
	v := SourcesView{ContentVersion: m.ContentVersion, ReleaseStatus: m.ReleaseStatus, Hash: m.Hash, Conventions: m.Conventions, Sources: []SourceView{},
		Methods: []string{
			"Counts are lemma tokens: every occurrence of the verb in any inflection and mood, counted in the pinned edition only. They are not counts of distinct spellings or of word families.",
			"New Testament counts come from the lemma column of the MACULA Greek SBLGNT data and are recounted through an independent grouping before they are accepted.",
			"Septuagint counts use one text per book of Rahlfs’ edition, so that no verse is counted twice. The morphology was produced by automated analysis with corrections and may contain tagging errors; treat the numbers as edition-specific.",
			"Every Greek passage is the exact text of the pinned edition, token for token. A partial verse is marked “(excerpt)”.",
			"English translations of passages are original teaching translations written for this course to mirror the Greek closely. They are not taken from any published Bible translation.",
			"A verb form is marked “attested” when that spelling with that analysis occurs in the pinned New Testament, and “regular form” when it is a member of an attested paradigm that does not itself occur there.",
		}}
	for _, c := range m.Corpora {
		v.Sources = append(v.Sources, SourceView{ID: c.ID, Name: c.Name, Edition: c.Edition, Repository: c.Repository, Revision: c.PinnedRevision, License: c.License,
			LicenseURL: c.LicenseURL, Attribution: c.Attribution, InclusionPolicy: c.InclusionPolicy, Modifications: c.Modifications})
	}
	for _, u := range a.Bundle.Review.Units {
		v.ReviewTotal++
		if u.Status != "approved" {
			v.ReviewPending++
		}
	}
	return v
}

type ipKey struct{}

// WithClientIP makes the rate-limit client address available to handlers.
func (a *API) WithClientIP() func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		next(huma.WithValue(ctx, ipKey{}, a.clientIP(ctx)))
	}
}

var _ = content.MoodIndicative
