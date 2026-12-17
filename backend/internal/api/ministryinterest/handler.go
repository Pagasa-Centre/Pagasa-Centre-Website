package ministryinterest

import (
	"context"
	"net/http"

	"pagasacentre/backend/internal/api/ministryinterest/dto"
	"pagasacentre/backend/internal/api/ministryinterest/dto/mapper"
	"pagasacentre/backend/internal/ministryinterest/domain"
	commonerrors "pagasacentre/backend/pkg/commonlibrary/errors"
	"pagasacentre/backend/pkg/commonlibrary/render"
	"pagasacentre/backend/pkg/commonlibrary/request"
)

type submitService interface {
	Submit(ctx context.Context, req domain.SubmitRequest) error
}

type Handler struct {
	service submitService
}

func NewHandler(service submitService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Submit() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body dto.SubmitRequest
		if err := request.Decode(r, &body); err != nil {
			commonerrors.WriteError(w, err)
			return
		}
		if err := h.service.Submit(r.Context(), mapper.RequestToDomain(body)); err != nil {
			commonerrors.WriteError(w, err)
			return
		}
		render.Json(w, http.StatusOK, dto.SubmitResponse{OK: true})
	}
}