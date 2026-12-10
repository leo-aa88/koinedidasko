// Package store holds the GORM models of learner state (TDD §10). Static
// curriculum content never lives in the database; content ids are stored as
// immutable text references into the versioned bundle.
//
// All timestamps are UTC timestamptz. Every table that belongs to a user has
// a foreign key with ON DELETE CASCADE, so deleting the user row removes all
// personal data in one statement.
package store

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// User is a learner, created on the first successful link confirmation.
type User struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	EmailNormalized string    `gorm:"size:320;not null;uniqueIndex"`
	EmailDisplay    string    `gorm:"size:320;not null"`
	CreatedAt       time.Time `gorm:"not null"`
	// Timezone is an IANA zone used only to present dates and credit streak
	// days; TimezoneConfirmed records that the learner chose or confirmed it.
	Timezone          string `gorm:"size:64;not null;default:UTC"`
	TimezoneConfirmed bool   `gorm:"not null;default:false"`
	DailyGoal         int    `gorm:"not null;default:1;check:chk_users_daily_goal,daily_goal BETWEEN 1 AND 3"`
}

// MagicLink is a single-use sign-in token; only its SHA-256 is stored.
type MagicLink struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	EmailNormalized string    `gorm:"size:320;not null;index:idx_magic_links_email_created,priority:1"`
	TokenHash       string    `gorm:"size:64;not null;uniqueIndex"`
	CreatedAt       time.Time `gorm:"not null;index:idx_magic_links_email_created,priority:2"`
	ExpiresAt       time.Time `gorm:"not null"`
	ConsumedAt      *time.Time
}

// AuthSession is an opaque server-side session; only its token hash is stored.
type AuthSession struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index"`
	User       User      `gorm:"constraint:OnDelete:CASCADE"`
	TokenHash  string    `gorm:"size:64;not null;uniqueIndex"`
	CreatedAt  time.Time `gorm:"not null"`
	ExpiresAt  time.Time `gorm:"not null"`
	LastSeenAt time.Time `gorm:"not null"`
	RevokedAt  *time.Time
}

// AuthRateLimit is one fixed-window counter. Bucket is a keyed hash of the
// limited subject (an email or a client address), never the subject itself.
type AuthRateLimit struct {
	Bucket      string    `gorm:"size:64;primaryKey"`
	WindowStart time.Time `gorm:"primaryKey"`
	Count       int       `gorm:"not null"`
	ExpiresAt   time.Time `gorm:"not null;index"`
}

// LessonProgress tracks one lesson for one user under one content version.
type LessonProgress struct {
	UserID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	User           User      `gorm:"constraint:OnDelete:CASCADE"`
	LessonID       string    `gorm:"size:64;primaryKey"`
	ContentVersion string    `gorm:"size:64;primaryKey"`
	Status         string    `gorm:"size:16;not null;check:chk_lesson_progress_status,status IN ('in_progress','completed')"`
	SeenSteps      []string  `gorm:"type:jsonb;serializer:json;not null"`
	StartedAt      time.Time `gorm:"not null"`
	CompletedAt    *time.Time
	BestScore      float64 `gorm:"not null;default:0"`
}

// UserLexeme records that a verb's card has been introduced to the user.
type UserLexeme struct {
	UserID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	User           User      `gorm:"constraint:OnDelete:CASCADE"`
	LexemeID       string    `gorm:"size:64;primaryKey"`
	IntroducedAt   time.Time `gorm:"not null"`
	ContentVersion string    `gorm:"size:64;not null"`
}

// UserConcept records that a concept has been taught to the user.
type UserConcept struct {
	UserID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	User           User      `gorm:"constraint:OnDelete:CASCADE"`
	ConceptID      string    `gorm:"size:96;primaryKey"`
	IntroducedAt   time.Time `gorm:"not null"`
	ContentVersion string    `gorm:"size:64;not null"`
}

// Session kinds and statuses.
const (
	SessionLesson   = "lesson"
	SessionReview   = "review"
	SessionPractice = "practice"

	StatusActive    = "active"
	StatusCompleted = "completed"
	StatusAbandoned = "abandoned"
)

// LearningSession is one planned, resumable run of exercise items. The
// partial unique index allows at most one active session per user.
type LearningSession struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey"`
	UserID          uuid.UUID       `gorm:"type:uuid;not null;index;index:idx_learning_sessions_user_created,priority:1;uniqueIndex:idx_learning_sessions_one_active,where:status = 'active'"`
	User            User            `gorm:"constraint:OnDelete:CASCADE"`
	Kind            string          `gorm:"size:16;not null;check:chk_learning_sessions_kind,kind IN ('lesson','review','practice')"`
	LessonID        *string         `gorm:"size:64"`
	ContentVersion  string          `gorm:"size:64;not null"`
	Seed            int64           `gorm:"not null"`
	Status          string          `gorm:"size:16;not null;check:chk_learning_sessions_status,status IN ('active','completed','abandoned')"`
	CurrentPosition int             `gorm:"not null;default:0"`
	Filters         json.RawMessage `gorm:"type:jsonb;serializer:json"`
	// With UserID: a learner's latest sessions are read newest first without
	// touching the rest of their history (recent verses, ADR 0012).
	CreatedAt        time.Time `gorm:"not null;index:idx_learning_sessions_user_created,priority:2,sort:desc"`
	CompletedAt      *time.Time
	CheckpointResult json.RawMessage `gorm:"type:jsonb;serializer:json"`
}

// Item states.
const (
	ItemPending  = "pending"
	ItemAnswered = "answered"
	ItemDone     = "done"
)

// SessionItem is one planned item with its immutable server-side snapshot
// (prompt, options, accepted answers, evidence targets). The snapshot is
// never sent to the client as a whole.
type SessionItem struct {
	ID          uuid.UUID       `gorm:"type:uuid;primaryKey"`
	SessionID   uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_session_items_position,priority:1"`
	Session     LearningSession `gorm:"constraint:OnDelete:CASCADE"`
	Position    int             `gorm:"not null;uniqueIndex:idx_session_items_position,priority:2"`
	TemplateID  string          `gorm:"size:32;not null"`
	ItemKey     string          `gorm:"size:160;not null"`
	Snapshot    json.RawMessage `gorm:"type:jsonb;serializer:json;not null"`
	State       string          `gorm:"size:16;not null;check:chk_session_items_state,state IN ('pending','answered','done')"`
	HintUsed    bool            `gorm:"not null;default:false"`
	Remedial    bool            `gorm:"not null;default:false"`
	RemedialFor *uuid.UUID      `gorm:"type:uuid"`
}

// Attempt is the single, immutable graded response to a session item.
type Attempt struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey"`
	SessionItemID  uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex"`
	SessionItem    SessionItem     `gorm:"constraint:OnDelete:CASCADE"`
	UserID         uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_attempts_user_key,priority:1"`
	User           User            `gorm:"constraint:OnDelete:CASCADE"`
	IdempotencyKey string          `gorm:"size:64;not null;uniqueIndex:idx_attempts_user_key,priority:2"`
	ResponseHash   string          `gorm:"size:64;not null"`
	Answer         json.RawMessage `gorm:"type:jsonb;serializer:json;not null"`
	Result         json.RawMessage `gorm:"type:jsonb;serializer:json;not null"`
	HintUsed       bool            `gorm:"not null"`
	FirstAttempt   bool            `gorm:"not null"`
	Correct        bool            `gorm:"not null"`
	CreatedAt      time.Time       `gorm:"not null"`
}

// ReviewTarget is the review schedule of one knowledge target for one user.
type ReviewTarget struct {
	UserID             uuid.UUID `gorm:"type:uuid;primaryKey;index:idx_review_targets_due,priority:1"`
	User               User      `gorm:"constraint:OnDelete:CASCADE"`
	TargetID           string    `gorm:"size:96;primaryKey"`
	Stage              int       `gorm:"not null;check:chk_review_targets_stage,stage BETWEEN 0 AND 5"`
	DueAt              time.Time `gorm:"not null;index:idx_review_targets_due,priority:2"`
	LastReviewAt       *time.Time
	LastResult         string `gorm:"size:16;not null;default:''"`
	IndependentCorrect int    `gorm:"not null;default:0"`
	IndependentWrong   int    `gorm:"not null;default:0"`
	LapseCount         int    `gorm:"not null;default:0"`
	ContentVersion     string `gorm:"size:64;not null"`
}

// TargetEvidence is one immutable piece of evidence from one attempt.
type TargetEvidence struct {
	AttemptID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	Attempt     Attempt   `gorm:"constraint:OnDelete:CASCADE"`
	TargetID    string    `gorm:"size:96;primaryKey"`
	SessionID   uuid.UUID `gorm:"type:uuid;not null;index:idx_target_evidence_session,priority:1"`
	UserID      uuid.UUID `gorm:"type:uuid;not null;index"`
	Outcome     string    `gorm:"size:16;not null;check:chk_target_evidence_outcome,outcome IN ('correct','wrong')"`
	Hinted      bool      `gorm:"not null"`
	Independent bool      `gorm:"not null"`
	// StageChanged marks the evidence that moved the target's stage, so a
	// session can change a target's stage upward at most once.
	StageChanged bool      `gorm:"not null;default:false"`
	CreatedAt    time.Time `gorm:"not null"`
}

// XPEvent is one row of the XP ledger; the key makes awards idempotent.
type XPEvent struct {
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	User      User      `gorm:"constraint:OnDelete:CASCADE"`
	EventKey  string    `gorm:"size:128;primaryKey"`
	Amount    int       `gorm:"not null"`
	Source    string    `gorm:"size:32;not null"`
	CreatedAt time.Time `gorm:"not null"`
}

// ActivityDay credits one local calendar day toward the streak.
type ActivityDay struct {
	UserID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	User             User      `gorm:"constraint:OnDelete:CASCADE"`
	LocalDate        string    `gorm:"type:date;primaryKey"`
	TimezoneAtCredit string    `gorm:"size:64;not null"`
	CreditedAt       time.Time `gorm:"not null"`
	SessionCount     int       `gorm:"not null;default:1"`
}

// Achievement is one earned achievement.
type Achievement struct {
	UserID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	User          User      `gorm:"constraint:OnDelete:CASCADE"`
	AchievementID string    `gorm:"size:64;primaryKey"`
	EarnedAt      time.Time `gorm:"not null"`
}

// Models lists every model, in dependency order, for migrations and tests.
func Models() []any {
	return []any{
		&User{}, &MagicLink{}, &AuthSession{}, &AuthRateLimit{}, &LessonProgress{}, &UserLexeme{}, &UserConcept{},
		&LearningSession{}, &SessionItem{}, &Attempt{}, &ReviewTarget{}, &TargetEvidence{}, &XPEvent{}, &ActivityDay{}, &Achievement{},
	}
}
