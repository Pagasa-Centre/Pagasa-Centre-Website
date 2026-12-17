CREATE TABLE ministry_leaders (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ministry_id TEXT NOT NULL,
    name        TEXT NOT NULL,
    email       TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (ministry_id, email)
);

CREATE TABLE ministry_interest_leads (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ministry_id TEXT NOT NULL,
    name        TEXT NOT NULL,
    email       TEXT NOT NULL,
    phone       TEXT,
    message     TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE ministry_interest_email_attempts (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lead_id      UUID NOT NULL REFERENCES ministry_interest_leads(id) ON DELETE CASCADE,
    to_email     TEXT NOT NULL,
    status       TEXT NOT NULL CHECK (status IN ('sent', 'failed')),
    error        TEXT,
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ministry_interest_email_attempts_status_attempted_at
    ON ministry_interest_email_attempts (status, attempted_at);

INSERT INTO ministry_leaders (ministry_id, name, email) VALUES
    ('production-team', 'Kenneth Camposano', 'hivision_99@yahoo.com'),
    ('childrens-ministry', 'Regina Bulaong', 'rbbulaong@yahoo.com.ph'),
    ('media-ministry', 'Diane Nadurata', 'naduratadee@gmail.com'),
    ('creative-arts', 'Nathan Gordon', 'ngdice@hotmail.com'),
    ('music-ministry', 'Rommel Butawan', 'rbutawan@yahoo.co.uk'),
    ('ushering-security', 'Bhing Oliveros', 'bhingoliveros@yahoo.com'),
    ('ushering-security', 'Ash Ramanah', 'ashvin_ramanah@hotmail.com'),
    ('wildsons', 'Gosh Ambat', 'gian.ambat@hotmail.com');