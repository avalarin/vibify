package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Service is the interface for sending email.
type Service interface {
	SendCode(ctx context.Context, toEmail, code string) error
}

// ResendService sends email via the Resend API.
type ResendService struct {
	apiKey    string
	fromEmail string
	client    *http.Client
}

// NewResendService creates a new ResendService.
func NewResendService(apiKey, fromEmail string) *ResendService {
	return &ResendService{
		apiKey:    apiKey,
		fromEmail: fromEmail,
		client:    &http.Client{Timeout: 10 * time.Second},
	}
}

type resendEmailRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
}

// SendCode sends a 6-digit login code to toEmail via Resend.
func (s *ResendService) SendCode(ctx context.Context, toEmail, code string) error {
	body := resendEmailRequest{
		From:    s.fromEmail,
		To:      []string{toEmail},
		Subject: "Your Vibify login code",
		HTML:    fmt.Sprintf("<p>Your login code: <strong>%s</strong></p><p>This code expires in 15 minutes.</p>", code),
	}

	buf, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal resend request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(buf))
	if err != nil {
		return fmt.Errorf("create resend request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("send resend request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("resend API returned status %d", resp.StatusCode)
	}

	return nil
}
