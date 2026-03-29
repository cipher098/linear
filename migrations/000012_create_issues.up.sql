CREATE TYPE issue_status AS ENUM ('backlog', 'todo', 'in_progress', 'in_review', 'done', 'cancelled');

-- Per-team sequence counter table
CREATE TABLE IF NOT EXISTS team_issue_sequences (
    team_id TEXT PRIMARY KEY REFERENCES teams(id) ON DELETE CASCADE,
    last_number INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS issues (
    id              TEXT PRIMARY KEY,
    team_id         TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    project_id      TEXT REFERENCES projects(id) ON DELETE SET NULL,
    milestone_id    TEXT REFERENCES milestones(id) ON DELETE SET NULL,
    parent_id       TEXT REFERENCES issues(id) ON DELETE SET NULL,
    identifier      TEXT,
    sequence_number INTEGER,
    title           TEXT NOT NULL,
    description     TEXT,
    status          issue_status NOT NULL DEFAULT 'backlog',
    priority        SMALLINT NOT NULL DEFAULT 0,
    assignee_id     TEXT REFERENCES users(id) ON DELETE SET NULL,
    creator_id      TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    estimate        INTEGER,
    due_date        DATE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_issues_team ON issues(team_id);
CREATE INDEX IF NOT EXISTS idx_issues_project ON issues(project_id);
CREATE INDEX IF NOT EXISTS idx_issues_status ON issues(status);
CREATE INDEX IF NOT EXISTS idx_issues_assignee ON issues(assignee_id);
CREATE INDEX IF NOT EXISTS idx_issues_identifier ON issues(identifier);
CREATE UNIQUE INDEX IF NOT EXISTS idx_issues_team_seq ON issues(team_id, sequence_number);

-- Function to auto-increment sequence and set identifier
CREATE OR REPLACE FUNCTION set_issue_identifier()
RETURNS TRIGGER AS $$
DECLARE
    v_identifier TEXT;
    v_seq        INTEGER;
BEGIN
    -- Upsert the counter
    INSERT INTO team_issue_sequences (team_id, last_number)
    VALUES (NEW.team_id, 1)
    ON CONFLICT (team_id) DO UPDATE
        SET last_number = team_issue_sequences.last_number + 1
    RETURNING last_number INTO v_seq;

    -- Build identifier from team identifier
    SELECT identifier || '-' || v_seq
    INTO v_identifier
    FROM teams
    WHERE id = NEW.team_id;

    NEW.sequence_number := v_seq;
    NEW.identifier      := v_identifier;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger on INSERT
CREATE TRIGGER trg_set_issue_identifier
BEFORE INSERT ON issues
FOR EACH ROW
EXECUTE FUNCTION set_issue_identifier();
