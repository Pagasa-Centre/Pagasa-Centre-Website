package ministryinterest

import (
	"strings"

	regdomain "pagasacentre/backend/internal/registration/domain"
	"pagasacentre/backend/internal/ministryinterest/domain"
	"pagasacentre/backend/pkg/commonlibrary/apperr"
)

const (
	maxNameLen    = 200
	maxEmailLen   = 254
	maxPhoneLen   = 50
	maxMessageLen = 5000
)

var knownMinistryNames = map[string]string{
	"sunday-celebration": "Sunday Cell Celebration",
	"wildsons":           "Wildsons",
	"production-team":    "Production Team",
	"childrens-ministry": "Children's Ministry",
	"media-ministry":     "Media Ministry",
	"creative-arts":      "Creative Arts",
	"music-ministry":     "Music Ministry",
	"ushering-security":  "Ushering & Security",
}

func MinistryDisplayName(id string) (string, bool) {
	name, ok := knownMinistryNames[id]
	return name, ok
}

func validateSubmit(req domain.SubmitRequest) error {
	fields := map[string]string{}

	if _, ok := knownMinistryNames[strings.TrimSpace(req.MinistryID)]; !ok {
		fields["ministry_id"] = "unknown ministry"
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		fields["name"] = "is required"
	} else if len(name) > maxNameLen {
		fields["name"] = "is too long"
	}

	email := strings.TrimSpace(req.Email)
	if email == "" {
		fields["email"] = "is required"
	} else if len(email) > maxEmailLen || !regdomain.ValidEmail(email) {
		fields["email"] = "must be a valid email"
	}

	phone := strings.TrimSpace(req.Phone)
	if len(phone) > maxPhoneLen {
		fields["phone"] = "is too long"
	}

	message := strings.TrimSpace(req.Message)
	if len(message) > maxMessageLen {
		fields["message"] = "is too long"
	}

	if len(fields) > 0 {
		return apperr.Validation(fields)
	}
	return nil
}