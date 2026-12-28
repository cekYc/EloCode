-- 003_answer_votes.sql
-- One vote per user and answer, so votes cannot be repeated.

CREATE TABLE IF NOT EXISTS answer_votes (
    answer_id VARCHAR(255) NOT NULL REFERENCES answers(id) ON DELETE CASCADE,
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    value SMALLINT NOT NULL CHECK (value IN (-1, 1)),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    PRIMARY KEY (answer_id, user_id)
);
