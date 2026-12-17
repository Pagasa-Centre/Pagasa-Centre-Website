package mapper

import (
	"pagasacentre/backend/internal/api/ministryinterest/dto"
	"pagasacentre/backend/internal/ministryinterest/domain"
)

func RequestToDomain(req dto.SubmitRequest) domain.SubmitRequest {
	return domain.SubmitRequest{
		MinistryID: req.MinistryID,
		Name:       req.Name,
		Email:      req.Email,
		Phone:      req.Phone,
		Message:    req.Message,
	}
}