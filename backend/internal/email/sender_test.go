package email

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"pagasacentre/backend/internal/notify"
)

func TestWithDisplayName(t *testing.T) {
	cases := []struct {
		from, want string
	}{
		{"Pag-Asa Centre <IT.Admin@pagasacentre.com>", "PC Summer Camp 2026 <IT.Admin@pagasacentre.com>"},
		{"IT.Admin@pagasacentre.com", "PC Summer Camp 2026 <IT.Admin@pagasacentre.com>"},
		{"not an address", "not an address"},
	}
	for _, c := range cases {
		if got := withDisplayName(c.from, campSenderName); got != c.want {
			t.Errorf("withDisplayName(%q) = %q, want %q", c.from, got, c.want)
		}
	}
}

type captureTransport struct {
	bodies []resendRequest
}

func (c *captureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body resendRequest
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		return nil, err
	}
	c.bodies = append(c.bodies, body)
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"id":"x"}`)),
		Header:     make(http.Header),
		Request:    req,
	}, nil
}

func TestResendMailer_campEmailsUseCampSenderName(t *testing.T) {
	transport := &captureTransport{}
	m := NewResendMailer("re_test", "Pag-Asa Centre <IT.Admin@pagasacentre.com>")
	m.client = &http.Client{Transport: transport}
	ctx := context.Background()

	if err := m.SendMinistryInterest(ctx, notify.MinistryInterest{
		ToEmail:      "leader@example.com",
		ToName:       "Leader",
		ReplyTo:      "visitor@example.com",
		MinistryName: "Wildsons",
		VisitorName:  "Visitor",
		VisitorEmail: "visitor@example.com",
	}); err != nil {
		t.Fatalf("SendMinistryInterest: %v", err)
	}
	if err := m.SendBookingUpdated(ctx, notify.BookingUpdated{
		ToEmail: "parent@example.com",
		ToName:  "Parent",
	}); err != nil {
		t.Fatalf("SendBookingUpdated: %v", err)
	}

	if len(transport.bodies) != 2 {
		t.Fatalf("want 2 requests, got %d", len(transport.bodies))
	}
	if got := transport.bodies[0].From; got != "Pag-Asa Centre <IT.Admin@pagasacentre.com>" {
		t.Errorf("ministry interest From = %q", got)
	}
	if got := transport.bodies[0].ReplyTo; len(got) != 1 || got[0] != "visitor@example.com" {
		t.Errorf("ministry interest ReplyTo = %v", got)
	}
	if got := transport.bodies[1].From; got != "PC Summer Camp 2026 <IT.Admin@pagasacentre.com>" {
		t.Errorf("camp email From = %q", got)
	}
}
