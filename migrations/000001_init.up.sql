CREATE TABLE IF NOT EXISTS teams
(
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS users
(
    id               BIGSERIAL PRIMARY KEY,
    external_user_id VARCHAR(100) NOT NULL UNIQUE,
    name             VARCHAR(255) NOT NULL,
    team_id          BIGINT       NOT NULL REFERENCES teams (id) ON DELETE RESTRICT,
    is_active        BOOLEAN      NOT NULL    DEFAULT TRUE,
    created_at       TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (name, team_id)
);

CREATE TYPE pr_status AS ENUM ('OPEN', 'MERGED');

CREATE TABLE IF NOT EXISTS pull_requests
(
    id             BIGSERIAL PRIMARY KEY,
    external_pr_id VARCHAR(100)             NOT NULL UNIQUE,
    title          VARCHAR(512)             NOT NULL,
    author_id      BIGINT                   NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    status         pr_status                NOT NULL DEFAULT 'OPEN',
    created_at     TIMESTAMP WITH TIME ZONE          DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMP WITH TIME ZONE          DEFAULT CURRENT_TIMESTAMP,
    merged_at      TIMESTAMP WITH TIME ZONE NULL
);