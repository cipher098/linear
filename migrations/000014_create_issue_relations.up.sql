CREATE TYPE issue_relation_type AS ENUM ('blocks', 'blocked_by', 'duplicate', 'duplicate_of', 'relates_to');

CREATE TABLE IF NOT EXISTS issue_relations (
    id               TEXT PRIMARY KEY,
    issue_id         TEXT NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
    related_issue_id TEXT NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
    type             issue_relation_type NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_issue_relations_issue ON issue_relations(issue_id);
CREATE INDEX IF NOT EXISTS idx_issue_relations_related ON issue_relations(related_issue_id);
