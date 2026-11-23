// Package mail sends transactional email through Resend.
package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type Mailer struct {
	BaseURL string
	HTTP    *http.Client
	key     string
	from    string
}

func New(key, from string) *Mailer {
	return &Mailer{BaseURL: "https://api.resend.com", HTTP: &http.Client{Timeout: 15 * time.Second}, key: key, from: from}
}

// Configured reports whether mail actually leaves the process.
func (m *Mailer) Configured() bool { return m.key != "" }

// Message is one mail. Text is always sent; HTML and Unsubscribe only when
// set. Unsubscribe adds the RFC 8058 one-click headers, which POST /unsubscribe
// answers.
type Message struct {
	Subject, Text, HTML, Unsubscribe string
}

// Send delivers one message. Without a key the text part is logged instead,
// so local development can still follow a sign-in link.
func (m *Mailer) Send(ctx context.Context, to string, msg Message) error {
	if !m.Configured() {
		log.Printf("mail (not sent, no RESEND_API_KEY)\nto: %s\nsubject: %s\n%s", to, msg.Subject, msg.Text)
		return nil
	}
	payload := map[string]any{"from": m.from, "to": []string{to}, "subject": msg.Subject, "text": msg.Text}
	if msg.HTML != "" {
		payload["html"] = msg.HTML
	}
	if msg.Unsubscribe != "" {
		payload["headers"] = map[string]string{
			"List-Unsubscribe":      "<" + msg.Unsubscribe + ">",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.BaseURL+"/emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := m.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		// The address is never logged with the failure: it is user data.
		return fmt.Errorf("resend: status %d: %s", res.StatusCode, raw)
	}
	return nil
}
