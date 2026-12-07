// Package authn is passwordless email sign-in (TDD §12): single-use, expiring
// magic links and opaque, server-side sessions. Gombit v0.10.0 ships password
// + JWT auth only, so this is a thin DB-backed adapter (see docs/adr/0002).
//
// Secrets never reach the database or the logs: only SHA-256 hashes of link
// and session tokens are stored, and rate-limit buckets are keyed HMACs.
package authn

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/leo-aa88/koinedidasko/internal/store"
)

// Errors returned to handlers. Messages are deliberately generic.
var (
	ErrInvalidEmail = errors.New("invalid email address")
	ErrRateLimited  = errors.New("too many requests")
	ErrInvalidToken = errors.New("this sign-in link is invalid, expired or already used")
	ErrNoSession    = errors.New("not signed in")
	ErrReauthNeeded = errors.New("recent sign-in required")
)

// Config holds every tunable of the auth flow.
type Config struct {
	// Origin is the configured public HTTPS origin used to build links. The
	// request's Host header is never used.
	Origin string
	// Secret keys the rate-limit bucket HMAC.
	Secret          []byte
	LinkTTL         time.Duration
	SessionAbsolute time.Duration
	SessionIdle     time.Duration
	// RecentAuth is how fresh a session must be for account deletion.
	RecentAuth    time.Duration
	RateWindow    time.Duration
	EmailLimit    int
	IPLimit       int
	SecureCookies bool
}

// DefaultConfig returns the TDD defaults.
func DefaultConfig() Config {
	return Config{LinkTTL: 15 * time.Minute, SessionAbsolute: 30 * 24 * time.Hour, SessionIdle: 7 * 24 * time.Hour,
		RecentAuth: 15 * time.Minute, RateWindow: 15 * time.Minute, EmailLimit: 3, IPLimit: 10, SecureCookies: true}
}

// Mailer delivers a sign-in link. Implementations must not log the link.
type Mailer interface {
	SendMagicLink(ctx context.Context, to, link string) error
}

// Service implements the auth flow.
type Service struct {
	db     *gorm.DB
	cfg    Config
	mailer Mailer
	now    func() time.Time
	log    *zap.Logger
}

// New builds a Service. now is injectable for tests.
func New(db *gorm.DB, cfg Config, mailer Mailer, now func() time.Time, log *zap.Logger) *Service {
	if now == nil {
		now = time.Now
	}
	if log == nil {
		log = zap.NewNop()
	}
	return &Service{db: db, cfg: cfg, mailer: mailer, now: func() time.Time { return now().UTC() }, log: log}
}

// Config returns the service configuration.
func (s *Service) Config() Config { return s.cfg }

// NormalizeEmail validates an address and returns its display and
// normalized (lower-cased) forms.
func NormalizeEmail(raw string) (display, normalized string, err error) {
	display = strings.TrimSpace(raw)
	if len(display) < 3 || len(display) > 254 {
		return "", "", ErrInvalidEmail
	}
	for _, r := range display {
		if unicode.IsSpace(r) || unicode.IsControl(r) || r == '<' || r == '>' || r == ',' {
			return "", "", ErrInvalidEmail
		}
	}
	addr, perr := mail.ParseAddress(display)
	if perr != nil || addr.Address != display {
		return "", "", ErrInvalidEmail
	}
	local, domain, ok := strings.Cut(display, "@")
	if !ok || local == "" || !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", "", ErrInvalidEmail
	}
	return display, strings.ToLower(display), nil
}

func newToken() (token, hash string, err error) {
	buf := make([]byte, 32) // 256 bits
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	token = base64.RawURLEncoding.EncodeToString(buf)
	return token, HashToken(token), nil
}

// HashToken is the stored form of a link or session token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *Service) bucket(kind, subject string) string {
	m := hmac.New(sha256.New, s.cfg.Secret)
	m.Write([]byte(kind + ":" + subject))
	return hex.EncodeToString(m.Sum(nil))
}

// Allow atomically counts one event in the current fixed window and reports
// whether the subject is still within limit.
func (s *Service) Allow(ctx context.Context, kind, subject string, limit int, window time.Duration) (bool, error) {
	now := s.now()
	row := store.AuthRateLimit{Bucket: s.bucket(kind, subject), WindowStart: now.Truncate(window), Count: 1, ExpiresAt: now.Truncate(window).Add(2 * window)}
	var count int
	err := s.db.WithContext(ctx).Raw(
		`INSERT INTO auth_rate_limits (bucket, window_start, count, expires_at) VALUES (?, ?, 1, ?)
		 ON CONFLICT (bucket, window_start) DO UPDATE SET count = auth_rate_limits.count + 1 RETURNING count`,
		row.Bucket, row.WindowStart, row.ExpiresAt).Scan(&count).Error
	if err != nil {
		return false, err
	}
	return count <= limit, nil
}

// RequestLink handles POST /auth/link. It returns ErrInvalidEmail for a
// malformed address and ErrRateLimited when the client address is throttled.
// In every other case, including an email-level throttle or a mail failure,
// it returns nil so the response never reveals whether an account exists.
func (s *Service) RequestLink(ctx context.Context, rawEmail, clientIP string) error {
	display, email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	if ok, err := s.Allow(ctx, "link-ip", clientIP, s.cfg.IPLimit, s.cfg.RateWindow); err != nil {
		return err
	} else if !ok {
		s.log.Warn("auth: link request throttled by client address")
		return ErrRateLimited
	}
	if ok, err := s.Allow(ctx, "link-email", email, s.cfg.EmailLimit, s.cfg.RateWindow); err != nil {
		return err
	} else if !ok {
		s.log.Warn("auth: link request throttled by email")
		return nil
	}
	token, hash, err := newToken()
	if err != nil {
		return err
	}
	now := s.now()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// A new request invalidates earlier unused links: only the newest works.
		if err := tx.Model(&store.MagicLink{}).Where("email_normalized = ? AND consumed_at IS NULL", email).Update("consumed_at", now).Error; err != nil {
			return err
		}
		return tx.Create(&store.MagicLink{ID: uuid.New(), EmailNormalized: email, TokenHash: hash, CreatedAt: now, ExpiresAt: now.Add(s.cfg.LinkTTL)}).Error
	})
	if err != nil {
		return err
	}
	// The token travels in the URL fragment, which browsers never send to a
	// server or include in a Referer header.
	link := strings.TrimRight(s.cfg.Origin, "/") + "/auth/confirm#token=" + token
	if err := s.mailer.SendMagicLink(ctx, display, link); err != nil {
		s.log.Error("auth: sending the sign-in email failed", zap.String("reason", safeReason(err)))
	}
	return nil
}

func safeReason(err error) string {
	var se interface{ SafeReason() string }
	if errors.As(err, &se) {
		return se.SafeReason()
	}
	return "delivery error"
}

// Confirm consumes a link token exactly once and mints a fresh session. The
// user row is created here, on the first successful confirmation.
func (s *Service) Confirm(ctx context.Context, token string) (sessionToken string, user store.User, err error) {
	if len(token) < 20 || len(token) > 128 {
		return "", user, ErrInvalidToken
	}
	now := s.now()
	sessionToken, sessionHash, err := newToken()
	if err != nil {
		return "", user, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var email string
		res := tx.Raw(`UPDATE magic_links SET consumed_at = ? WHERE token_hash = ? AND consumed_at IS NULL AND expires_at > ? RETURNING email_normalized`,
			now, HashToken(token), now).Scan(&email)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 || email == "" {
			return ErrInvalidToken
		}
		fresh := store.User{ID: uuid.New(), EmailNormalized: email, EmailDisplay: email, CreatedAt: now, Timezone: "UTC", DailyGoal: 1}
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email_normalized"}}, DoNothing: true}).Create(&fresh).Error; err != nil {
			return err
		}
		if err := tx.Where("email_normalized = ?", email).First(&user).Error; err != nil {
			return err
		}
		return tx.Create(&store.AuthSession{ID: uuid.New(), UserID: user.ID, TokenHash: sessionHash, CreatedAt: now,
			ExpiresAt: now.Add(s.cfg.SessionAbsolute), LastSeenAt: now}).Error
	})
	if err != nil {
		return "", store.User{}, err
	}
	return sessionToken, user, nil
}

// Authenticate resolves a session cookie value to its user. Absolute and
// idle expiry are both enforced server-side.
func (s *Service) Authenticate(ctx context.Context, sessionToken string) (store.User, store.AuthSession, error) {
	var sess store.AuthSession
	var user store.User
	if sessionToken == "" || len(sessionToken) > 128 {
		return user, sess, ErrNoSession
	}
	now := s.now()
	err := s.db.WithContext(ctx).Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ? AND last_seen_at > ?",
		HashToken(sessionToken), now, now.Add(-s.cfg.SessionIdle)).First(&sess).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user, sess, ErrNoSession
	}
	if err != nil {
		return user, sess, err
	}
	if err := s.db.WithContext(ctx).First(&user, "id = ?", sess.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return user, sess, ErrNoSession
		}
		return user, sess, err
	}
	if now.Sub(sess.LastSeenAt) > time.Minute {
		_ = s.db.WithContext(ctx).Model(&store.AuthSession{}).Where("id = ?", sess.ID).Update("last_seen_at", now).Error
	}
	return user, sess, nil
}

// Logout revokes one session. It is idempotent.
func (s *Service) Logout(ctx context.Context, sessionToken string) error {
	if sessionToken == "" {
		return nil
	}
	return s.db.WithContext(ctx).Model(&store.AuthSession{}).Where("token_hash = ? AND revoked_at IS NULL", HashToken(sessionToken)).
		Update("revoked_at", s.now()).Error
}

// DeleteAccount removes the user and, through ON DELETE CASCADE, every
// personal row, in one transaction. It requires a recently created session.
func (s *Service) DeleteAccount(ctx context.Context, user store.User, sess store.AuthSession) error {
	if s.now().Sub(sess.CreatedAt) > s.cfg.RecentAuth {
		return ErrReauthNeeded
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("email_normalized = ?", user.EmailNormalized).Delete(&store.MagicLink{}).Error; err != nil {
			return err
		}
		return tx.Delete(&store.User{}, "id = ?", user.ID).Error
	})
}

// Sweep deletes expired links, counters and sessions. It is safe to run at
// any time and from several instances.
func (s *Service) Sweep(ctx context.Context) error {
	now := s.now()
	db := s.db.WithContext(ctx)
	if err := db.Where("expires_at < ?", now).Delete(&store.AuthRateLimit{}).Error; err != nil {
		return err
	}
	if err := db.Where("expires_at < ?", now.Add(-24*time.Hour)).Delete(&store.MagicLink{}).Error; err != nil {
		return err
	}
	return db.Where("expires_at < ? OR revoked_at < ?", now, now.Add(-24*time.Hour)).Delete(&store.AuthSession{}).Error
}
