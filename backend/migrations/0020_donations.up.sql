CREATE TABLE donations (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    amount_pence         INT NOT NULL CHECK (amount_pence > 0),
    currency             TEXT NOT NULL DEFAULT 'gbp',
    email                TEXT NOT NULL,
    message              TEXT,
    stripe_session_id    TEXT,
    status               TEXT NOT NULL CHECK (status IN ('pending', 'paid', 'expired')),
    gift_aid             BOOLEAN NOT NULL DEFAULT FALSE,
    donor_name           TEXT,
    address_line1        TEXT,
    address_city         TEXT,
    address_postcode     TEXT,
    gift_aid_declared_at TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX donations_status_created_at ON donations (status, created_at);

CREATE UNIQUE INDEX donations_stripe_session_id ON donations (stripe_session_id)
    WHERE stripe_session_id IS NOT NULL;