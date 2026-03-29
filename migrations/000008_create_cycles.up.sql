CREATE TYPE cycle_status AS ENUM ('draft', 'active', 'completed');

CREATE TABLE IF NOT EXISTS cycles (
    id          TEXT PRIMARY KEY,
    team_id     TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    number      INTEGER NOT NULL,
    name        TEXT NOT NULL,
    description TEXT,
    start_date  DATE NOT NULL,
    end_date    DATE NOT NULL,
    status      cycle_status NOT NULL DEFAULT 'draft',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (team_id, number)
);

CREATE INDEX IF NOT EXISTS idx_cycles_team ON cycles(team_id);
CREATE INDEX IF NOT EXISTS idx_cycles_status ON cycles(status);
