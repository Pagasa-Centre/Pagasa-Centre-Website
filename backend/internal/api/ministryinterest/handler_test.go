package ministryinterest_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ministryinterestapi "pagasacentre/backend/internal/api/ministryinterest"
	"pagasacentre/backend/internal/ministryinterest"
	"pagasacentre/backend/internal/ministryinterest/domain"
	"pagasacentre/backend/pkg/commonlibrary/apperr"
)

type stubSubmit struct {
	err error
}

func (s *stubSubmit) Submit(context.Context, domain.SubmitRequest) error {
	return s.err
}

func TestSubmit_OK(t *testing.T) {
	h := ministryinterestapi.NewHandler(&stubSubmit{})
	req := httptest.NewRequest(http.MethodPost, "/api/ministry-interest", strings.NewReader(`{
		"ministry_id":"production-team",
		"name":"Alex",
		"email":"alex@example.com"
	}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Submit()(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	var body struct {
		OK bool `json:"ok"`
	}
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.OK {
		t.Fatalf("got %+v", body)
	}
}

func TestSubmit_DeliveryFailed(t *testing.T) {
	h := ministryinterestapi.NewHandler(&stubSubmit{err: ministryinterest.ErrDeliveryFailed})
	req := httptest.NewRequest(http.MethodPost, "/api/ministry-interest", strings.NewReader(`{
		"ministry_id":"production-team",
		"name":"Alex",
		"email":"alex@example.com"
	}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Submit()(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status %d", w.Code)
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != "delivery_failed" {
		t.Fatalf("code %q", body.Code)
	}
}

func TestSubmit_Validation(t *testing.T) {
	h := ministryinterestapi.NewHandler(&stubSubmit{err: apperr.Validation(map[string]string{"email": "must be a valid email"})})
	req := httptest.NewRequest(http.MethodPost, "/api/ministry-interest", strings.NewReader(`{"ministry_id":"production-team","name":"Alex","email":"nope"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Submit()(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status %d", w.Code)
	}
}