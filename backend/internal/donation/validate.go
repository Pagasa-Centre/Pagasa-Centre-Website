package donation

import (
	"regexp"
	"strings"

	"pagasacentre/backend/internal/donation/domain"
	regdomain "pagasacentre/backend/internal/registration/domain"
	"pagasacentre/backend/pkg/commonlibrary/apperr"
)

const (
	minAmountPence = 100
	maxAmountPence = 2_000_000
	maxEmailLen    = 254
	maxMessageLen  = 2000
	maxNameLen     = 200
	maxAddrLen     = 200
	maxPostcodeLen = 16
)

var ukPostcodeRE = regexp.MustCompile(`(?i)^[A-Z]{1,2}\d[A-Z\d]?\s*\d[A-Z]{2}$`)

func validateCheckout(req domain.CheckoutRequest) error {
	fields := map[string]string{}

	if req.AmountPence < minAmountPence {
		fields["amount_pence"] = "minimum donation is £1"
	} else if req.AmountPence > maxAmountPence {
		fields["amount_pence"] = "amount is too large"
	}

	email := strings.TrimSpace(req.Email)
	if email == "" {
		fields["email"] = "is required"
	} else if len(email) > maxEmailLen || !regdomain.ValidEmail(email) {
		fields["email"] = "must be a valid email"
	}

	message := strings.TrimSpace(req.Message)
	if len(message) > maxMessageLen {
		fields["message"] = "is too long"
	}

	if req.GiftAid {
		if strings.TrimSpace(req.DonorName) == "" {
			fields["donor_name"] = "is required for Gift Aid"
		} else if len(strings.TrimSpace(req.DonorName)) > maxNameLen {
			fields["donor_name"] = "is too long"
		}
		if strings.TrimSpace(req.AddressLine1) == "" {
			fields["address_line1"] = "is required for Gift Aid"
		} else if len(strings.TrimSpace(req.AddressLine1)) > maxAddrLen {
			fields["address_line1"] = "is too long"
		}
		if strings.TrimSpace(req.AddressCity) == "" {
			fields["address_city"] = "is required for Gift Aid"
		} else if len(strings.TrimSpace(req.AddressCity)) > maxAddrLen {
			fields["address_city"] = "is too long"
		}
		postcode := strings.TrimSpace(req.AddressPostcode)
		if postcode == "" {
			fields["address_postcode"] = "is required for Gift Aid"
		} else if len(postcode) > maxPostcodeLen || !ukPostcodeRE.MatchString(postcode) {
			fields["address_postcode"] = "must be a valid UK postcode"
		}
	}

	if len(fields) > 0 {
		return apperr.Validation(fields)
	}
	return nil
}