package authn

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const mailSubject = "Your Koine Didasko sign-in link"

func mailText(link string, ttl time.Duration) string {
	return fmt.Sprintf(`Hello,

Use this link to sign in to Koine Didasko:

%s

It works once and expires in %d minutes. If you asked for more than one link, only the newest one works.

Opening the link shows a Continue button; you are signed in only after you press it.

If you did not ask for this email you can ignore it. Nobody can sign in without the link.
`, link, int(ttl.Minutes()))
}

// ResendMailer sends through the Resend HTTPS API. Click and open tracking
// must be disabled on the sending domain in Resend (see the runbook): a
// rewritten tracking link would break the URL fragment that carries the token.
type ResendMailer struct {
	APIKey   string
	From     string
	LinkTTL  time.Duration
	Endpoint string // overridable for tests
	Client   *http.Client
}

type mailError struct{ reason string }

func (e mailError) Error() string      { return e.reason }
func (e mailError) SafeReason() string { return e.reason }

// SendMagicLink implements Mailer.
func (m *ResendMailer) SendMagicLink(ctx context.Context, to, link string) error {
	endpoint := m.Endpoint
	if endpoint == "" {
		endpoint = "https://api.resend.com/emails"
	}
	client := m.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	body, err := json.Marshal(map[string]any{"from": m.From, "to": []string{to}, "subject": mailSubject, "text": mailText(link, m.LinkTTL)})
	if err != nil {
		return mailError{"encode error"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return mailError{"request error"}
	}
	req.Header.Set("Authorization", "Bearer "+m.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return mailError{"provider unreachable"}
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		// Only the status is reported: the body may echo the recipient.
		return mailError{fmt.Sprintf("provider status %d", resp.StatusCode)}
	}
	return nil
}

// DevMailer is the local fake email sink. It keeps the most recent link per
// address in memory so the development UI and the tests can read it. It is
// refused in production by the server's configuration check.
type DevMailer struct {
	mu    sync.Mutex
	links map[string]string
	sent  int
}

// NewDevMailer returns an empty sink.
func NewDevMailer() *DevMailer { return &DevMailer{links: map[string]string{}} }

// SendMagicLink implements Mailer.
func (m *DevMailer) SendMagicLink(_ context.Context, to, link string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, norm, err := NormalizeEmail(to)
	if err != nil {
		return err
	}
	m.links[norm] = link
	m.sent++
	return nil
}

// Link returns the newest link sent to an address.
func (m *DevMailer) Link(email string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, norm, err := NormalizeEmail(email)
	if err != nil {
		return "", false
	}
	l, ok := m.links[norm]
	return l, ok
}

// Sent returns how many messages were accepted.
func (m *DevMailer) Sent() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sent
}
