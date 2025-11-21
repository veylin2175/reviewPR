CREATE TABLE IF NOT EXISTS pr_reviewers
(
    pr_id       BIGINT NOT NULL REFERENCES pull_requests (id) ON DELETE CASCADE,
    reviewer_id BIGINT NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    PRIMARY KEY (pr_id, reviewer_id)
);

CREATE INDEX IF NOT EXISTS idx_pr_reviewers_reviewer_id ON pr_reviewers (reviewer_id);