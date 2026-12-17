package ministryinterest

import (
	"context"
	"errors"
	"strings"

	"pagasacentre/backend/internal/ministryinterest/domain"
	"pagasacentre/backend/internal/notify"
	"pagasacentre/backend/pkg/commonlibrary/apperr"
)

// ErrDeliveryFailed is returned when one or more leader emails could not be sent.
var ErrDeliveryFailed = apperr.InvalidCode(
	"delivery_failed",
	"We couldn't deliver your message right now. Please try again later.",
)

type leaderStore interface {
	ListLeadersByMinistry(ctx context.Context, ministryID string) ([]domain.Leader, error)
}

type leadStore interface {
	InsertLead(ctx context.Context, lead domain.Lead) (string, error)
	InsertEmailAttempt(ctx context.Context, attempt domain.EmailAttempt) error
}

type Service struct {
	repo   interface {
		leaderStore
		leadStore
	}
	mailer notify.Mailer
}

func NewService(repo interface {
	leaderStore
	leadStore
}, mailer notify.Mailer) *Service {
	return &Service{repo: repo, mailer: mailer}
}

func (s *Service) Submit(ctx context.Context, req domain.SubmitRequest) error {
	if err := validateSubmit(req); err != nil {
		return err
	}

	ministryID := strings.TrimSpace(req.MinistryID)
	leaders, err := s.repo.ListLeadersByMinistry(ctx, ministryID)
	if err != nil {
		return err
	}
	if len(leaders) == 0 {
		return apperr.InvalidCode("ministry_not_open", "This ministry is not accepting interest submissions yet.")
	}

	ministryName, _ := MinistryDisplayName(ministryID)

	lead := domain.Lead{
		MinistryID: ministryID,
		Name:       strings.TrimSpace(req.Name),
		Email:      strings.TrimSpace(req.Email),
		Phone:      strings.TrimSpace(req.Phone),
		Message:    strings.TrimSpace(req.Message),
	}
	leadID, err := s.repo.InsertLead(ctx, lead)
	if err != nil {
		return err
	}

	anyFailed := false
	for _, leader := range leaders {
		mailErr := s.mailer.SendMinistryInterest(ctx, notify.MinistryInterest{
			ToEmail:      leader.Email,
			ToName:       leader.Name,
			ReplyTo:      lead.Email,
			MinistryName: ministryName,
			VisitorName:  lead.Name,
			VisitorEmail: lead.Email,
			VisitorPhone: lead.Phone,
			VisitorMsg:   lead.Message,
		})
		attempt := domain.EmailAttempt{
			LeadID:  leadID,
			ToEmail: leader.Email,
			Status:  domain.AttemptStatusSent,
		}
		if mailErr != nil {
			anyFailed = true
			attempt.Status = domain.AttemptStatusFailed
			attempt.Error = mailErr.Error()
		}
		if err := s.repo.InsertEmailAttempt(ctx, attempt); err != nil {
			return err
		}
	}

	if anyFailed {
		return ErrDeliveryFailed
	}
	return nil
}

// IsDeliveryFailed reports whether err is a failed leader email delivery.
func IsDeliveryFailed(err error) bool {
	var de *apperr.Error
	return errors.As(err, &de) && de.Code == "delivery_failed"
}