DROP TRIGGER IF EXISTS trg_set_issue_identifier ON issues;
DROP FUNCTION IF EXISTS set_issue_identifier();
DROP TABLE IF EXISTS issues;
DROP TABLE IF EXISTS team_issue_sequences;
DROP TYPE IF EXISTS issue_status;
