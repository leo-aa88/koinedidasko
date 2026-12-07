package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gombit-dev/gombit/contract"
	"github.com/google/uuid"

	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/store"
)

// DevLink is the newest sign-in link in the local mail sink.
type DevLink struct {
	Link string `json:"link"`
}

// DevClock is the test clock.
type DevClock struct {
	Now time.Time `json:"now"`
}

// DevKey is the answer key of the current item of a session.
type DevKey struct {
	ItemID   string            `json:"itemId"`
	Kind     string            `json:"kind"`
	Correct  exercise.Response `json:"correct"`
	Wrong    exercise.Response `json:"wrong"`
	Typed    string            `json:"typed,omitempty"`
	OptionOK string            `json:"optionText,omitempty"`
}

// registerDev mounts development-only routes. The mail sink exists only with
// MAIL_DRIVER=dev and the clock and answer key only with KOINE_TEST_HOOKS=1;
// the configuration check refuses both in production.
func (a *API) registerDev(api huma.API) {
	p := a.Prefix
	dev := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: p + path, Summary: summary, Tags: []string{"Development"}, Hidden: true, MaxBodyBytes: 1 << 10}
	}
	if a.DevMail != nil {
		type in struct {
			Email string `query:"email" maxLength:"254"`
		}
		huma.Register(api, dev("dev-mailbox", http.MethodGet, "/dev/mailbox", "Read the local fake mailbox"), func(ctx context.Context, in *in) (*data[DevLink], error) {
			link, found := a.DevMail.Link(in.Email)
			if !found {
				return nil, contract.WithContext(ctx, contract.NotFound("no message for that address"))
			}
			return ok(DevLink{Link: link}), nil
		})
	}
	if !a.Cfg.TestHooks {
		return
	}
	type clockIn struct {
		Body struct {
			AdvanceSeconds int64 `json:"advanceSeconds" minimum:"0" maximum:"31536000"`
		}
	}
	huma.Register(api, dev("dev-clock", http.MethodPost, "/dev/clock", "Advance the test clock"), func(ctx context.Context, in *clockIn) (*data[DevClock], error) {
		a.Clock.Advance(time.Duration(in.Body.AdvanceSeconds) * time.Second)
		return ok(DevClock{Now: a.Clock.Now()}), nil
	})
	type keyIn struct {
		ID string `path:"id" maxLength:"36"`
	}
	op := dev("dev-session-key", http.MethodGet, "/dev/sessions/{id}/key", "Answer key of the current item (tests only)")
	op.Middlewares = huma.Middlewares{a.requireUser(api)}
	huma.Register(api, op, func(ctx context.Context, in *keyIn) (*data[DevKey], error) {
		sid, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, contract.WithContext(ctx, contract.NotFound("no such session"))
		}
		db := a.Learn.DB.WithContext(ctx)
		var sess store.LearningSession
		if err := db.Where("id = ? AND user_id = ?", sid, who(ctx).user.ID).First(&sess).Error; err != nil {
			return nil, contract.WithContext(ctx, contract.NotFound("no such session"))
		}
		var row store.SessionItem
		if err := db.Where("session_id = ? AND position = ?", sess.ID, sess.CurrentPosition).First(&row).Error; err != nil {
			return nil, contract.WithContext(ctx, contract.NotFound("no current item"))
		}
		var it exercise.Item
		if err := json.Unmarshal(row.Snapshot, &it); err != nil {
			return nil, a.fromDomain(ctx, err)
		}
		k := DevKey{ItemID: row.ID.String(), Kind: it.Kind}
		switch {
		case len(it.Answer.Sequence) > 0:
			k.Correct.PieceIDs = it.Answer.Sequence
			k.Wrong.PieceIDs = []string{it.Answer.Sequence[len(it.Answer.Sequence)-1]}
		case it.Prompt.TypedInput:
			k.Correct.Text, k.Typed = it.Answer.Texts[0], it.Answer.Texts[0]
			k.Wrong.Text = "ααα"
		case len(it.Answer.Analyses) > 0:
			k.Correct.Fields = it.Answer.Analyses[0]
			k.Wrong.Fields = map[string]string{}
			for _, f := range it.Prompt.Fields {
				k.Wrong.Fields[f.Name] = it.Answer.Analyses[0][f.Name]
			}
			// Flip the person field: always has three options.
			for _, f := range it.Prompt.Fields {
				if f.Name == "person" {
					for _, o := range f.Options {
						if o.ID != k.Correct.Fields["person"] {
							k.Wrong.Fields["person"] = o.ID
						}
					}
				}
			}
		default:
			k.Correct.OptionID = it.Answer.Options[0]
			for _, o := range it.Prompt.Options {
				if o.ID == k.Correct.OptionID {
					k.OptionOK = o.Text
				} else {
					k.Wrong.OptionID = o.ID
				}
			}
		}
		return ok(k), nil
	})
}
