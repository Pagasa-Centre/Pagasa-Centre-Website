package ministryinterest_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"pagasacentre/backend/internal/ministryinterest"
	"pagasacentre/backend/internal/ministryinterest/domain"
	ministrystorage "pagasacentre/backend/internal/ministryinterest/storage"
	"pagasacentre/backend/internal/notify"
	"pagasacentre/backend/internal/testhelper"
	"pagasacentre/backend/pkg/commonlibrary/apperr"
)

type fakeRepo struct {
	leaders  []domain.Leader
	leadID   string
	attempts []domain.EmailAttempt
	inserted []domain.Lead
}

func (r *fakeRepo) ListLeadersByMinistry(_ context.Context, ministryID string) ([]domain.Leader, error) {
	if r.leaders == nil {
		return nil, nil
	}
	var out []domain.Leader
	for _, l := range r.leaders {
		if l.MinistryID == ministryID {
			out = append(out, l)
		}
	}
	return out, nil
}

func (r *fakeRepo) InsertLead(_ context.Context, lead domain.Lead) (string, error) {
	r.inserted = append(r.inserted, lead)
	if r.leadID == "" {
		r.leadID = "11111111-1111-1111-1111-111111111111"
	}
	return r.leadID, nil
}

func (r *fakeRepo) InsertEmailAttempt(_ context.Context, attempt domain.EmailAttempt) error {
	r.attempts = append(r.attempts, attempt)
	return nil
}

type recordingInterestMailer struct {
	notify.NopMailer
	mu    sync.Mutex
	calls []notify.MinistryInterest
	fail  map[string]error
}

func (m *recordingInterestMailer) SendMinistryInterest(_ context.Context, p notify.MinistryInterest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, p)
	if m.fail != nil {
		if err := m.fail[p.ToEmail]; err != nil {
			return err
		}
	}
	return nil
}

func assertValidation(t *testing.T, err error, field string) {
	t.Helper()
	var de *apperr.Error
	if !errors.As(err, &de) || de.Kind != apperr.KindValidation {
		t.Fatalf("want validation, got %v", err)
	}
	if de.Fields[field] == "" {
		t.Fatalf("missing field %q in %+v", field, de.Fields)
	}
}

func TestSubmit_UnknownMinistry(t *testing.T) {
	svc := ministryinterest.NewService(&fakeRepo{}, &recordingInterestMailer{})
	err := svc.Submit(context.Background(), domain.SubmitRequest{
		MinistryID: "not-a-ministry",
		Name:       "Alex",
		Email:      "alex@example.com",
	})
	assertValidation(t, err, "ministry_id")
}

func TestSubmit_NoLeadersBeforeInsert(t *testing.T) {
	repo := &fakeRepo{}
	svc := ministryinterest.NewService(repo, &recordingInterestMailer{})
	err := svc.Submit(context.Background(), domain.SubmitRequest{
		MinistryID: "sunday-celebration",
		Name:       "Alex",
		Email:      "alex@example.com",
	})
	var de *apperr.Error
	if !errors.As(err, &de) || de.Code != "ministry_not_open" {
		t.Fatalf("got %v", err)
	}
	if len(repo.inserted) != 0 {
		t.Fatal("expected no lead insert")
	}
}

func TestSubmit_MultiLeaderEmails(t *testing.T) {
	repo := &fakeRepo{
		leaders: []domain.Leader{
			{MinistryID: "ushering-security", Email: "a@example.com"},
			{MinistryID: "ushering-security", Email: "b@example.com"},
		},
	}
	mailer := &recordingInterestMailer{}
	svc := ministryinterest.NewService(repo, mailer)

	if err := svc.Submit(context.Background(), domain.SubmitRequest{
		MinistryID: "ushering-security",
		Name:       "Visitor",
		Email:      "visitor@example.com",
	}); err != nil {
		t.Fatal(err)
	}
	if len(mailer.calls) != 2 {
		t.Fatalf("mailer calls %d", len(mailer.calls))
	}
	if len(repo.attempts) != 2 || repo.attempts[0].Status != domain.AttemptStatusSent {
		t.Fatalf("attempts %+v", repo.attempts)
	}
}

func TestSubmit_PartialMailFailure(t *testing.T) {
	repo := &fakeRepo{
		leaders: []domain.Leader{
			{MinistryID: "ushering-security", Email: "ok@example.com"},
			{MinistryID: "ushering-security", Email: "bad@example.com"},
		},
	}
	mailer := &recordingInterestMailer{
		fail: map[string]error{
			"bad@example.com": errors.New("provider timeout"),
		},
	}
	svc := ministryinterest.NewService(repo, mailer)

	err := svc.Submit(context.Background(), domain.SubmitRequest{
		MinistryID: "ushering-security",
		Name:       "Visitor",
		Email:      "visitor@example.com",
	})
	if !ministryinterest.IsDeliveryFailed(err) {
		t.Fatalf("want delivery_failed, got %v", err)
	}
	if len(repo.inserted) != 1 {
		t.Fatal("expected lead stored")
	}
	if len(repo.attempts) != 2 {
		t.Fatalf("attempts %d", len(repo.attempts))
	}
	var sent, failed int
	for _, a := range repo.attempts {
		switch a.Status {
		case domain.AttemptStatusSent:
			sent++
		case domain.AttemptStatusFailed:
			failed++
			if a.Error == "" {
				t.Fatal("expected error text on failed attempt")
			}
		}
	}
	if sent != 1 || failed != 1 {
		t.Fatalf("sent=%d failed=%d", sent, failed)
	}
}

func TestSubmit_Integration_UsheringLeaders(t *testing.T) {
	pool := testhelper.MaybePool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE ministry_interest_email_attempts, ministry_interest_leads`); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	repo := ministrystorage.NewRepository(pool)
	mailer := &recordingInterestMailer{}
	svc := ministryinterest.NewService(repo, mailer)

	if err := svc.Submit(ctx, domain.SubmitRequest{
		MinistryID: "ushering-security",
		Name:       "Integration Visitor",
		Email:      "integration@example.com",
		Phone:      "07000",
	}); err != nil {
		t.Fatal(err)
	}
	if len(mailer.calls) < 2 {
		t.Fatalf("expected at least 2 leader emails, got %d", len(mailer.calls))
	}
	var leadID string
	err := pool.QueryRow(ctx, `SELECT id::text FROM ministry_interest_leads WHERE email = $1`, "integration@example.com").Scan(&leadID)
	if err != nil {
		t.Fatal(err)
	}
	n, err := repo.CountEmailAttempts(ctx, leadID)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(mailer.calls) {
		t.Fatalf("attempt rows %d mailer calls %d", n, len(mailer.calls))
	}
}

func TestSubmit_Integration_PartialMailFailure_PersistsLead(t *testing.T) {
	pool := testhelper.MaybePool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE ministry_interest_email_attempts, ministry_interest_leads`); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	repo := ministrystorage.NewRepository(pool)
	leaders, err := repo.ListLeadersByMinistry(ctx, "ushering-security")
	if err != nil || len(leaders) < 2 {
		t.Fatalf("ushering leaders: err=%v count=%d", err, len(leaders))
	}
	failEmail := leaders[1].Email
	mailer := &recordingInterestMailer{
		fail: map[string]error{failEmail: errors.New("provider timeout")},
	}
	svc := ministryinterest.NewService(repo, mailer)

	submitErr := svc.Submit(ctx, domain.SubmitRequest{
		MinistryID: "ushering-security",
		Name:       "Fail Path",
		Email:      "fail-path@example.com",
	})
	if !ministryinterest.IsDeliveryFailed(submitErr) {
		t.Fatalf("want delivery_failed, got %v", submitErr)
	}

	var leadCount int
	if err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM ministry_interest_leads WHERE email = $1`, "fail-path@example.com",
	).Scan(&leadCount); err != nil {
		t.Fatal(err)
	}
	if leadCount != 1 {
		t.Fatalf("lead rows = %d, want 1", leadCount)
	}

	var leadID string
	if err := pool.QueryRow(ctx,
		`SELECT id::text FROM ministry_interest_leads WHERE email = $1`, "fail-path@example.com",
	).Scan(&leadID); err != nil {
		t.Fatal(err)
	}
	n, err := repo.CountEmailAttempts(ctx, leadID)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(leaders) {
		t.Fatalf("attempt rows %d, want %d leaders", n, len(leaders))
	}
	var failed int
	if err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM ministry_interest_email_attempts WHERE lead_id = $1::uuid AND status = 'failed'`,
		leadID,
	).Scan(&failed); err != nil {
		t.Fatal(err)
	}
	if failed != 1 {
		t.Fatalf("failed attempts = %d, want 1", failed)
	}
}