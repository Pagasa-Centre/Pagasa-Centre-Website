package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"pagasacentre/backend/internal/ministryinterest/domain"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ListLeadersByMinistry(ctx context.Context, ministryID string) ([]domain.Leader, error) {
	const q = `SELECT ministry_id, name, email FROM ministry_leaders WHERE ministry_id = $1 ORDER BY name`
	rows, err := r.pool.Query(ctx, q, ministryID)
	if err != nil {
		return nil, fmt.Errorf("list ministry leaders: %w", err)
	}
	defer rows.Close()

	var leaders []domain.Leader
	for rows.Next() {
		var l domain.Leader
		if err := rows.Scan(&l.MinistryID, &l.Name, &l.Email); err != nil {
			return nil, fmt.Errorf("scan ministry leader: %w", err)
		}
		leaders = append(leaders, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list ministry leaders rows: %w", err)
	}
	return leaders, nil
}

func (r *Repository) InsertLead(ctx context.Context, lead domain.Lead) (string, error) {
	const q = `
INSERT INTO ministry_interest_leads (ministry_id, name, email, phone, message)
VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''))
RETURNING id::text`
	var id string
	err := r.pool.QueryRow(ctx, q, lead.MinistryID, lead.Name, lead.Email, lead.Phone, lead.Message).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("insert ministry interest lead: %w", err)
	}
	return id, nil
}

func (r *Repository) InsertEmailAttempt(ctx context.Context, attempt domain.EmailAttempt) error {
	const q = `
INSERT INTO ministry_interest_email_attempts (lead_id, to_email, status, error)
VALUES ($1::uuid, $2, $3, NULLIF($4, ''))`
	_, err := r.pool.Exec(ctx, q, attempt.LeadID, attempt.ToEmail, attempt.Status, attempt.Error)
	if err != nil {
		return fmt.Errorf("insert ministry interest email attempt: %w", err)
	}
	return nil
}

// CountEmailAttempts is used in tests to assert per-leader sends were recorded.
func (r *Repository) CountEmailAttempts(ctx context.Context, leadID string) (int, error) {
	const q = `SELECT COUNT(*) FROM ministry_interest_email_attempts WHERE lead_id = $1::uuid`
	var n int
	if err := r.pool.QueryRow(ctx, q, leadID).Scan(&n); err != nil {
		return 0, fmt.Errorf("count ministry interest email attempts: %w", err)
	}
	return n, nil
}