-- 002_indexes.sql
-- Performance and sorting indexes for EloCode database tables

CREATE INDEX IF NOT EXISTS idx_users_global_elo ON users (global_elo DESC);
CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users (username);

CREATE INDEX IF NOT EXISTS idx_questions_lang_status ON questions (language, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_questions_author_id ON questions (author_id);

CREATE INDEX IF NOT EXISTS idx_answers_question_id ON answers (question_id);
CREATE INDEX IF NOT EXISTS idx_answers_author_id ON answers (author_id);

CREATE INDEX IF NOT EXISTS idx_elo_history_user_id ON elo_history (user_id, created_at DESC);
