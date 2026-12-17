package mapper

import (
	"pagasacentre/backend/internal/api/donation/dto"
	"pagasacentre/backend/internal/donation/domain"
)

func RequestToDomain(req dto.CheckoutRequest) domain.CheckoutRequest {
	return domain.CheckoutRequest{
		AmountPence:     req.AmountPence,
		Email:           req.Email,
		Message:         req.Message,
		GiftAid:         req.GiftAid,
		DonorName:       req.DonorName,
		AddressLine1:    req.AddressLine1,
		AddressCity:     req.AddressCity,
		AddressPostcode: req.AddressPostcode,
	}
}