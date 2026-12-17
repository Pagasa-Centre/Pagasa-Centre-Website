package stripe

import (
	"context"
	"fmt"
	"strconv"

	stripesdk "github.com/stripe/stripe-go/v85"
	checkoutsession "github.com/stripe/stripe-go/v85/checkout/session"
)

type DonationCheckoutParams struct {
	DonationID  string
	Email       string
	AmountPence int64
	Currency    string
	SuccessURL  string
	CancelURL   string
	GiftAid     bool
}

type DonationCheckoutSession struct {
	ID  string
	URL string
}

func (c *CheckoutClient) CreateDonationCheckout(ctx context.Context, p DonationCheckoutParams) (DonationCheckoutSession, error) {
	if p.AmountPence < 1 {
		return DonationCheckoutSession{}, fmt.Errorf("donation amount must be positive")
	}
	currency := p.Currency
	if currency == "" {
		currency = "gbp"
	}
	metadata := map[string]string{
		"purpose":     "donation",
		"donation_id": p.DonationID,
		"gift_aid":    strconv.FormatBool(p.GiftAid),
	}
	params := &stripesdk.CheckoutSessionParams{
		Mode:          stripesdk.String(string(stripesdk.CheckoutSessionModePayment)),
		SuccessURL:    stripesdk.String(p.SuccessURL),
		CancelURL:     stripesdk.String(p.CancelURL),
		CustomerEmail: stripesdk.String(p.Email),
		LineItems: []*stripesdk.CheckoutSessionLineItemParams{
			{
				Quantity: stripesdk.Int64(1),
				PriceData: &stripesdk.CheckoutSessionLineItemPriceDataParams{
					Currency:   stripesdk.String(currency),
					UnitAmount: stripesdk.Int64(p.AmountPence),
					ProductData: &stripesdk.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripesdk.String("Pag-Asa Centre donation"),
					},
				},
			},
		},
		Metadata: metadata,
	}
	params.Context = ctx

	sess, err := checkoutsession.New(params)
	if err != nil {
		return DonationCheckoutSession{}, fmt.Errorf("stripe donation checkout: %w", err)
	}
	return DonationCheckoutSession{ID: sess.ID, URL: sess.URL}, nil
}