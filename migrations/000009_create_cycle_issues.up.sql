CREATE TABLE IF NOT EXISTS cycle_issues (
    cycle_id   TEXT NOT NULL REFERENCES cycles(id) ON DELETE CASCADE,
    issue_id   TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (cycle_id, issue_id)
);
