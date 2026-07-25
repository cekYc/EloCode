-- 001_initial_schema.sql
-- Initial database schema for EloCode persistent PostgreSQL layer

CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(255) PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    avatar_url TEXT,
    bio TEXT,
    global_elo INT NOT NULL DEFAULT 1200,
    tokens INT NOT NULL DEFAULT 500,
    rank VARCHAR(100),
    division INT,
    rank_label VARCHAR(255),
    stats JSONB NOT NULL DEFAULT '{}'::jsonb,
    elo_ratings JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS questions (
    id VARCHAR(255) PRIMARY KEY,
    author_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(500) NOT NULL,
    description TEXT NOT NULL,
    code TEXT,
    anonymized_code TEXT,
    language VARCHAR(100) NOT NULL,
    tags TEXT[] DEFAULT '{}',
    difficulty VARCHAR(100) NOT NULL,
    min_elo INT NOT NULL DEFAULT 0,
    bounty INT NOT NULL DEFAULT 0,
    status VARCHAR(100) NOT NULL DEFAULT 'open',
    view_count INT NOT NULL DEFAULT 0,
    answer_count INT NOT NULL DEFAULT 0,
    matched_expert_id VARCHAR(255),
    matched_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS answers (
    id VARCHAR(255) PRIMARY KEY,
    question_id VARCHAR(255) REFERENCES questions(id) ON DELETE CASCADE,
    author_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    explanation TEXT,
    upvotes INT NOT NULL DEFAULT 0,
    downvotes INT NOT NULL DEFAULT 0,
    elo_awarded INT NOT NULL DEFAULT 0,
    is_accepted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS elo_history (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
    language VARCHAR(100) NOT NULL,
    old_elo INT NOT NULL,
    new_elo INT NOT NULL,
    delta INT NOT NULL,
    reason VARCHAR(255),
    related_id VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
