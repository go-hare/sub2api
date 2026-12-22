-- Reputation score routing: standalone user_reputation table, score ledger, and account extra tier index.
-- Keeps users and accounts table schemas unchanged for low-intrusion upstream merges.

CREATE TABLE IF NOT EXISTS user_reputation (
    user_id     BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    score       INTEGER NOT NULL DEFAULT 60 CHECK (score >= 0 AND score <= 100),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO user_reputation (user_id, score)
SELECT id, 60
FROM users
WHERE deleted_at IS NULL
ON CONFLICT (user_id) DO NOTHING;

CREATE TABLE IF NOT EXISTS reputation_score_logs (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event           VARCHAR(64) NOT NULL,
    delta           INTEGER NOT NULL,
    score_before    INTEGER NOT NULL,
    score_after     INTEGER NOT NULL,
    request_id      VARCHAR(128) NOT NULL DEFAULT '',
    account_id      BIGINT,
    amount          NUMERIC(20,8),
    actor_admin_id  BIGINT,
    reason          TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reputation_score_logs_user_created
    ON reputation_score_logs (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_reputation_score_logs_created
    ON reputation_score_logs (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_reputation_score_logs_event_created
    ON reputation_score_logs (event, created_at DESC);

CREATE UNIQUE INDEX IF NOT EXISTS idx_reputation_score_logs_recharge_req_uniq
    ON reputation_score_logs (user_id, event, request_id)
    WHERE event = 'recharge' AND request_id <> '';

CREATE INDEX IF NOT EXISTS idx_accounts_extra_reputation_tier_id
    ON accounts ((extra->>'reputation_tier_id'))
    WHERE deleted_at IS NULL
      AND (extra->>'reputation_tier_id') IS NOT NULL
      AND (extra->>'reputation_tier_id') <> '';
