CREATE INDEX IF NOT EXISTS idx_users_team_active ON users (team_id, is_active) WHERE is_active = TRUE;
CREATE INDEX IF NOT EXISTS idx_pr_author_status ON pull_requests (author_id, status);