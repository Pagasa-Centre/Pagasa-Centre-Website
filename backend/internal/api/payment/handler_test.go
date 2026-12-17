package payment_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	stripe "github.com/stripe/stripe-go/v85"

	paymentapi "pagasacentre/backend/internal/api/payment"
	paysvc "pagasacentre/backend/internal/payment"
	"pagasacentre/backend/internal/registration/domain"
)

type stubVerifier struct {
	event stripe.Event
}

func (s stubVerifier) VerifyWebhook([]byte, string) (stripe.Event, error) {
	return s.event, nil
}

type stubDonations struct {
	completed bool
	expired   bool
}

func (d *stubDonations) HandleCheckoutCompleted(context.Context, string, string) error {
	d.completed = true
	return nil
}

func (d *stubDonations) HandleCheckoutExpired(context.Context, string) error {
	d.expired = true
	return nil
}

func donationCompletedEvent() stripe.Event {
	raw, _ := json.Marshal(map[string]any{
		"id": "cs_don_test",
		"metadata": map[string]string{
			"purpose":     "donation",
			"donation_id": "don-uuid",
		},
	})
	return stripe.Event{
		Type: "checkout.session.completed",
		Data: &stripe.EventData{Raw: raw},
	}
}

func TestWebhook_DonationCompletedDoesNotCallCamp(t *testing.T) {
	don := &stubDonations{}
	h := paymentapi.NewHandler(paysvc.NewService(nil, nil, nil, nil, ""), nil, stubVerifier{event: donationCompletedEvent()}, don)
	req := httptest.NewRequest(http.MethodPost, "/api/payments/webhook", nil)
	w := httptest.NewRecorder()
	h.Webhook()(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	if !don.completed {
		t.Fatal("expected donation handler")
	}
}

type webhookFakeTx struct{}

func (webhookFakeTx) WithTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type webhookNilGroupRepo struct{}

func (webhookNilGroupRepo) GetGroupBySession(context.Context, string) (*domain.Group, error) {
	return nil, nil
}
func (webhookNilGroupRepo) FindGroupByID(context.Context, string) (*domain.Group, error) {
	return nil, nil
}
func (webhookNilGroupRepo) CampersForGroup(context.Context, string) ([]domain.Camper, error) {
	return nil, nil
}
func (webhookNilGroupRepo) UpdateContact(context.Context, string, string, string, string, string) error {
	return nil
}
func (webhookNilGroupRepo) ApplySettlement(context.Context, string, string, bool, domain.Settlement) error {
	return nil
}
func (webhookNilGroupRepo) SetPaymentStatus(context.Context, string, domain.PaymentTransition) error {
	return nil
}

func TestWebhook_NonDonationMetadataSkipsDonationHandler(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{
		"id":       "cs_camp_test",
		"metadata": map[string]string{"group_id": "grp-1"},
	})
	don := &stubDonations{}
	campSvc := paysvc.NewService(webhookFakeTx{}, webhookNilGroupRepo{}, nil, nil, "")
	h := paymentapi.NewHandler(campSvc, nil, stubVerifier{event: stripe.Event{
		Type: "checkout.session.completed",
		Data: &stripe.EventData{Raw: raw},
	}}, don)
	w := httptest.NewRecorder()
	h.Webhook()(w, httptest.NewRequest(http.MethodPost, "/api/payments/webhook", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("camp path with unknown session: status %d", w.Code)
	}
	if don.completed {
		t.Fatal("donation handler should not run when purpose is not donation")
	}
}

func TestWebhook_DonationExpired(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{
		"id": "cs_don_exp",
		"metadata": map[string]string{"purpose": "donation"},
	})
	don := &stubDonations{}
	h := paymentapi.NewHandler(nil, nil, stubVerifier{event: stripe.Event{
		Type: "checkout.session.expired",
		Data: &stripe.EventData{Raw: raw},
	}}, don)
	w := httptest.NewRecorder()
	h.Webhook()(w, httptest.NewRequest(http.MethodPost, "/api/payments/webhook", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if !don.expired {
		t.Fatal("expected expire handler")
	}
}