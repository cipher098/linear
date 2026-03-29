CREATE TYPE project_status AS ENUM ('backlog', 'planned', 'in_progress', 'paused', 'completed', 'cancelled');

CREATE TABLE IF NOT EXISTS projects (
    id           TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    team_id      TEXT REFERENCES teams(id) ON DELETE SET NULL,
    name         TEXT NOT NULL,
    description  TEXT,
    status       project_status NOT NULL DEFAULT 'backlog',
    lead_id      TEXT REFERENCES users(id) ON DELETE SET NULL,
    target_date  DATE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_projects_workspace ON projects(workspace_id);
