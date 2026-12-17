package donation

import (
	"context"
	"net/http"

	"pagasacentre/backend/internal/api/donation/dto"
	"pagasacentre/backend/internal/api/donation/dto/mapper"
	donationsvc "pagasacentre/backend/internal/donation"
	"pagasacentre/backend/internal/donation/domain"
	commonerrors "pagasacentre/backend/pkg/commonlibrary/errors"
	"pagasacentre/backend/pkg/commonlibrary/render"
	"pagasacentre/backend/pkg/commonlibrary/request"
)

type checkoutService interface {
	StartCheckout(ctx context.Context, req domain.CheckoutRequest) (donationsvc.CheckoutResult, error)
}

type Handler struct {
	service checkoutService
}

func NewHandler(service checkoutService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Checkout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body dto.CheckoutRequest
		if err := request.Decode(r, &body); err != nil {
			commonerrors.WriteError(w, err)
			return
		}
		result, err := h.service.StartCheckout(r.Context(), mapper.RequestToDomain(body))
		if err != nil {
			commonerrors.WriteError(w, err)
			return
		}
		render.Json(w, http.StatusOK, dto.CheckoutResponse{CheckoutURL: result.CheckoutURL})
	}
}