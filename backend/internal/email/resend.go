package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"pagasacentre/backend/internal/notify"
	"time"
)

// ResendMailer sends transactional email via the Resend HTTP API
// (https://resend.com). Used when the hosting platform blocks outbound SMTP
// ports (Railway, Fly, Render etc. all do).
//
// Resend's free tier: 3,000/month + 100/day, sufficient for camp registration
// volumes. The free tier requires using their verified `onboarding@resend.dev`
// from-address OR adding DNS records to verify your own domain.
type ResendMailer struct {
	apiKey string
	from   string
	client *http.Client
}

// NewResendMailer constructs a ResendMailer. apiKey is the `re_...` value from
// the Resend dashboard, from is the verified sender address.
func NewResendMailer(apiKey, from string) *ResendMailer {
	return &ResendMailer{
		apiKey: apiKey,
		from:   from,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

// SendDepositConfirmation renders the deposit/day-pass confirmation template
// and dispatches it via the Resend HTTP API.
func (r *ResendMailer) SendDepositConfirmation(ctx context.Context, p notify.DepositConfirmation) error {
	subject, body, err := renderDepositConfirmation(p)
	if err != nil {
		return err
	}
	return r.sendCamp(ctx, p.ToEmail, subject, body)
}

func (r *ResendMailer) SendAllocationReleased(ctx context.Context, p notify.AllocationReleased) error {
	subject, body, err := renderAllocationReleased(p)
	if err != nil {
		return err
	}
	return r.sendCamp(ctx, p.ToEmail, subject, body)
}

func (r *ResendMailer) SendStaffAllocationReleased(ctx context.Context, p notify.StaffAllocationReleased) error {
	subject, body, err := renderStaffAllocationReleased(p)
	if err != nil {
		return err
	}
	return r.sendCamp(ctx, p.ToEmail, subject, body)
}

func (r *ResendMailer) SendBalanceInvoice(ctx context.Context, p notify.BalanceInvoice) error {
	subject, body, err := renderBalanceInvoice(p)
	if err != nil {
		return err
	}
	return r.sendCamp(ctx, p.ToEmail, subject, body)
}

func (r *ResendMailer) SendCoachInvoice(ctx context.Context, p notify.CoachInvoice) error {
	subject, body, err := renderCoachInvoice(p)
	if err != nil {
		return err
	}
	return r.sendCamp(ctx, p.ToEmail, subject, body)
}

func (r *ResendMailer) SendBalancePaid(ctx context.Context, p notify.BalancePaid) error {
	subject, body, err := renderBalancePaid(p)
	if err != nil {
		return err
	}
	return r.sendCamp(ctx, p.ToEmail, subject, body)
}

func (r *ResendMailer) SendBalancePaidConfirmation(ctx context.Context, p notify.BalancePaidConfirmation) error {
	subject, body, err := renderBalancePaidConfirmation(p)
	if err != nil {
		return err
	}
	return r.sendCamp(ctx, p.ToEmail, subject, body)
}

func (r *ResendMailer) SendSponsorshipConfirmed(ctx context.Context, p notify.SponsorshipConfirmed) error {
	subject, body, err := renderSponsorshipConfirmed(p)
	if err != nil {
		return err
	}
	return r.sendCamp(ctx, p.ToEmail, subject, body)
}

func (r *ResendMailer) SendAccommodationChanged(ctx context.Context, p notify.AccommodationChangedNotice) error {
	subject, body, err := renderAccommodationChanged(p)
	if err != nil {
		return err
	}
	return r.sendCamp(ctx, p.ToEmail, subject, body)
}

func (r *ResendMailer) SendBookingUpdated(ctx context.Context, p notify.BookingUpdated) error {
	subject, body, err := renderBookingUpdated(p)
	if err != nil {
		return err
	}
	return r.sendCamp(ctx, p.ToEmail, subject, body)
}

func (r *ResendMailer) SendMinistryInterest(ctx context.Context, p notify.MinistryInterest) error {
	subject, body, err := renderMinistryInterest(p)
	if err != nil {
		return err
	}
	return r.send(ctx, p.ToEmail, subject, body, p.ReplyTo)
}

type resendRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	ReplyTo []string `json:"reply_to,omitempty"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
}

type resendErrorBody struct {
	Message    string `json:"message"`
	Name       string `json:"name"`
	StatusCode int    `json:"statusCode"`
}

func (r *ResendMailer) send(ctx context.Context, to, subject, htmlBody, replyTo string) error {
	return r.sendAs(ctx, r.from, to, subject, htmlBody, replyTo)
}

func (r *ResendMailer) sendCamp(ctx context.Context, to, subject, htmlBody string) error {
	return r.sendAs(ctx, withDisplayName(r.from, campSenderName), to, subject, htmlBody, "")
}

func (r *ResendMailer) sendAs(ctx context.Context, from, to, subject, htmlBody, replyTo string) error {
	if to == "" {
		return fmt.Errorf("empty recipient")
	}
	reqBody := resendRequest{
		From:    from,
		To:      []string{to},
		Subject: subject,
		HTML:    htmlBody,
	}
	if replyTo != "" {
		reqBody.ReplyTo = []string{replyTo}
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal resend request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build resend request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+r.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("resend POST: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	var apiErr resendErrorBody
	if json.Unmarshal(bodyBytes, &apiErr) == nil && apiErr.Message != "" {
		return fmt.Errorf("resend %d %s: %s", resp.StatusCode, apiErr.Name, apiErr.Message)
	}
	return fmt.Errorf("resend %d: %s", resp.StatusCode, string(bodyBytes))
}
