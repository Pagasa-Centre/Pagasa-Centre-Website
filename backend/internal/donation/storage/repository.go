package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pagasacentre/backend/internal/donation/domain"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) InsertPending(ctx context.Context, d domain.Donation) (string, error) {
	const q = `
INSERT INTO donations (
    amount_pence, currency, email, message, status, gift_aid,
    donor_name, address_line1, address_city, address_postcode, gift_aid_declared_at
)
VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6,
        NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''), $11)
RETURNING id::text`
	var giftAidAt *time.Time
	if d.GiftAid {
		t := time.Now().UTC()
		giftAidAt = &t
	}
	var id string
	err := r.pool.QueryRow(ctx, q,
		d.AmountPence, d.Currency, d.Email, d.Message, domain.StatusPending, d.GiftAid,
		d.DonorName, d.AddressLine1, d.AddressCity, d.AddressPostcode, giftAidAt,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("insert donation: %w", err)
	}
	return id, nil
}

func (r *Repository) SetCheckoutSession(ctx context.Context, donationID, sessionID string) error {
	const q = `UPDATE donations SET stripe_session_id = $2 WHERE id = $1::uuid AND status = $3`
	tag, err := r.pool.Exec(ctx, q, donationID, sessionID, domain.StatusPending)
	if err != nil {
		return fmt.Errorf("set donation checkout session: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("donation %s not found or not pending", donationID)
	}
	return nil
}

func (r *Repository) MarkPaid(ctx context.Context, donationID, sessionID string) error {
	const q = `
UPDATE donations SET status = $4
WHERE id = $1::uuid AND stripe_session_id = $2 AND status = $3`
	tag, err := r.pool.Exec(ctx, q, donationID, sessionID, domain.StatusPending, domain.StatusPaid)
	if err != nil {
		return fmt.Errorf("mark donation paid: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	return nil
}

func (r *Repository) MarkExpiredBySession(ctx context.Context, sessionID string) error {
	const q = `
UPDATE donations SET status = $3
WHERE stripe_session_id = $1 AND status = $2`
	_, err := r.pool.Exec(ctx, q, sessionID, domain.StatusPending, domain.StatusExpired)
	if err != nil {
		return fmt.Errorf("mark donation expired: %w", err)
	}
	return nil
}

func (r *Repository) GetBySession(ctx context.Context, sessionID string) (*domain.Donation, error) {
	const q = `
SELECT id::text, amount_pence, currency, email, COALESCE(message, ''), status, gift_aid
FROM donations WHERE stripe_session_id = $1`
	var d domain.Donation
	err := r.pool.QueryRow(ctx, q, sessionID).Scan(
		&d.ID, &d.AmountPence, &d.Currency, &d.Email, &d.Message, &d.Status, &d.GiftAid,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get donation by session: %w", err)
	}
	return &d, nil
}