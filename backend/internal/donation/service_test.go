package donation_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"pagasacentre/backend/internal/donation"
	"pagasacentre/backend/internal/donation/domain"
	stripeadapter "pagasacentre/backend/internal/stripe"
	"pagasacentre/backend/pkg/commonlibrary/apperr"
)

type fakeRepo struct {
	inserted  []domain.Donation
	sessionID string
}

func (r *fakeRepo) InsertPending(_ context.Context, d domain.Donation) (string, error) {
	r.inserted = append(r.inserted, d)
	return "don-1", nil
}

func (r *fakeRepo) SetCheckoutSession(_ context.Context, _, sessionID string) error {
	r.sessionID = sessionID
	return nil
}

func (r *fakeRepo) MarkPaid(context.Context, string, string) error { return nil }
func (r *fakeRepo) MarkExpiredBySession(context.Context, string) error {
	return nil
}

type fakeCheckout struct {
	last stripeadapter.DonationCheckoutParams
}

func (f *fakeCheckout) CreateDonationCheckout(_ context.Context, p stripeadapter.DonationCheckoutParams) (stripeadapter.DonationCheckoutSession, error) {
	f.last = p
	return stripeadapter.DonationCheckoutSession{ID: "sess_don", URL: "https://checkout.stripe.com/don"}, nil
}

func assertValidation(t *testing.T, err error, field string) {
	t.Helper()
	var de *apperr.Error
	if !errors.As(err, &de) || de.Kind != apperr.KindValidation {
		t.Fatalf("want validation, got %v", err)
	}
	if de.Fields[field] == "" {
		t.Fatalf("missing %q in %+v", field, de.Fields)
	}
}

func TestStartCheckout_ValidatesAmount(t *testing.T) {
	svc := donation.NewService(&fakeRepo{}, &fakeCheckout{}, "http://localhost/thanks", "http://localhost/donate")
	_, err := svc.StartCheckout(context.Background(), domain.CheckoutRequest{
		AmountPence: 50,
		Email:     "a@b.com",
	})
	assertValidation(t, err, "amount_pence")
}

func TestStartCheckout_RejectsAmountAboveMax(t *testing.T) {
	svc := donation.NewService(&fakeRepo{}, &fakeCheckout{}, "http://localhost/thanks", "http://localhost/donate")
	_, err := svc.StartCheckout(context.Background(), domain.CheckoutRequest{
		AmountPence: 2_000_001,
		Email:       "a@b.com",
	})
	assertValidation(t, err, "amount_pence")
}

func TestStartCheckout_GiftAidOffDoesNotRequireAddress(t *testing.T) {
	repo := &fakeRepo{}
	svc := donation.NewService(repo, &fakeCheckout{}, "http://localhost/thanks", "http://localhost/donate")
	_, err := svc.StartCheckout(context.Background(), domain.CheckoutRequest{
		AmountPence: 1000,
		Email:       "a@b.com",
		GiftAid:     false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.inserted) != 1 || repo.inserted[0].GiftAid {
		t.Fatalf("inserted %+v", repo.inserted)
	}
}

func TestStartCheckout_RequiresEmail(t *testing.T) {
	svc := donation.NewService(&fakeRepo{}, &fakeCheckout{}, "http://localhost/thanks", "http://localhost/donate")
	_, err := svc.StartCheckout(context.Background(), domain.CheckoutRequest{AmountPence: 1000})
	assertValidation(t, err, "email")
}

func TestStartCheckout_GiftAidRequiresAddress(t *testing.T) {
	svc := donation.NewService(&fakeRepo{}, &fakeCheckout{}, "http://localhost/thanks", "http://localhost/donate")
	_, err := svc.StartCheckout(context.Background(), domain.CheckoutRequest{
		AmountPence: 1000,
		Email:       "a@b.com",
		GiftAid:     true,
		DonorName:   "Alex",
	})
	if err == nil {
		t.Fatal("expected validation")
	}
	assertValidation(t, err, "address_line1")
}

func TestStartCheckout_GiftAidAddsQueryParam(t *testing.T) {
	checkout := &fakeCheckout{}
	svc := donation.NewService(&fakeRepo{}, checkout, "http://localhost:3000/donate/thanks?session_id={CHECKOUT_SESSION_ID}", "http://localhost:3000/donate")
	_, err := svc.StartCheckout(context.Background(), domain.CheckoutRequest{
		AmountPence:     2500,
		Email:           "donor@example.com",
		GiftAid:         true,
		DonorName:       "Alex Donor",
		AddressLine1:    "1 High Street",
		AddressCity:     "London",
		AddressPostcode: "SW1A 1AA",
	})
	if err != nil {
		t.Fatal(err)
	}
	if checkout.last.SuccessURL == "" || !strings.Contains(checkout.last.SuccessURL, "gift_aid=1") {
		t.Fatalf("success url %q", checkout.last.SuccessURL)
	}
	if checkout.last.GiftAid != true || checkout.last.DonationID != "don-1" {
		t.Fatalf("checkout params %+v", checkout.last)
	}
}

func TestAppendGiftAidQuery(t *testing.T) {
	got := donation.AppendGiftAidQuery("http://x/thanks?session_id=abc", true)
	if !strings.Contains(got, "gift_aid=1") {
		t.Fatalf("got %q", got)
	}
}