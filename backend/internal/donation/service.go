package donation

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"pagasacentre/backend/internal/donation/domain"
	stripeadapter "pagasacentre/backend/internal/stripe"
)

type donationStore interface {
	InsertPending(ctx context.Context, d domain.Donation) (string, error)
	SetCheckoutSession(ctx context.Context, donationID, sessionID string) error
	MarkPaid(ctx context.Context, donationID, sessionID string) error
	MarkExpiredBySession(ctx context.Context, sessionID string) error
}

type donationCheckout interface {
	CreateDonationCheckout(ctx context.Context, p stripeadapter.DonationCheckoutParams) (stripeadapter.DonationCheckoutSession, error)
}

type Service struct {
	repo        donationStore
	checkout    donationCheckout
	successBase string
	cancelURL   string
}

func NewService(repo donationStore, checkout donationCheckout, successURL, cancelURL string) *Service {
	return &Service{
		repo:        repo,
		checkout:    checkout,
		successBase: successURL,
		cancelURL:   cancelURL,
	}
}

type CheckoutResult struct {
	CheckoutURL string
}

func (s *Service) StartCheckout(ctx context.Context, req domain.CheckoutRequest) (CheckoutResult, error) {
	if err := validateCheckout(req); err != nil {
		return CheckoutResult{}, err
	}

	email := strings.TrimSpace(req.Email)
	d := domain.Donation{
		AmountPence:     req.AmountPence,
		Currency:        "gbp",
		Email:           email,
		Message:         strings.TrimSpace(req.Message),
		GiftAid:         req.GiftAid,
		DonorName:       strings.TrimSpace(req.DonorName),
		AddressLine1:    strings.TrimSpace(req.AddressLine1),
		AddressCity:     strings.TrimSpace(req.AddressCity),
		AddressPostcode: strings.ToUpper(strings.TrimSpace(req.AddressPostcode)),
		Status:          domain.StatusPending,
	}
	id, err := s.repo.InsertPending(ctx, d)
	if err != nil {
		return CheckoutResult{}, err
	}

	successURL := AppendGiftAidQuery(s.successBase, d.GiftAid)
	sess, err := s.checkout.CreateDonationCheckout(ctx, stripeadapter.DonationCheckoutParams{
		DonationID:  id,
		Email:       email,
		AmountPence: int64(req.AmountPence),
		Currency:    d.Currency,
		SuccessURL:  successURL,
		CancelURL:   s.cancelURL,
		GiftAid:     d.GiftAid,
	})
	if err != nil {
		return CheckoutResult{}, err
	}
	if err := s.repo.SetCheckoutSession(ctx, id, sess.ID); err != nil {
		return CheckoutResult{}, err
	}
	return CheckoutResult{CheckoutURL: sess.URL}, nil
}

func (s *Service) HandleCheckoutCompleted(ctx context.Context, donationID, sessionID string) error {
	if donationID == "" || sessionID == "" {
		return fmt.Errorf("donation webhook: missing ids")
	}
	return s.repo.MarkPaid(ctx, donationID, sessionID)
}

func (s *Service) HandleCheckoutExpired(ctx context.Context, sessionID string) error {
	return s.repo.MarkExpiredBySession(ctx, sessionID)
}

// AppendGiftAidQuery is used in tests to mirror success URL building.
func AppendGiftAidQuery(base string, giftAid bool) string {
	if !giftAid {
		return base
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return base
	}
	q := parsed.Query()
	q.Set("gift_aid", "1")
	parsed.RawQuery = q.Encode()
	return parsed.String()
}