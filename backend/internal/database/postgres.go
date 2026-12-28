package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/elocode/backend/internal/models"
	"github.com/elocode/backend/migrations"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	connectTimeout = 30 * time.Second // the database may still be starting
	queryTimeout   = 10 * time.Second

	maxEloHistory = 500
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(databaseURL string) (*PostgresStore, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}
	config.MaxConns = 25
	config.MinConns = 2

	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	for {
		if err = pool.Ping(ctx); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, fmt.Errorf("connect: %w", err)
		case <-time.After(time.Second):
		}
	}

	s := &PostgresStore{pool: pool}
	if err := s.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *PostgresStore) Close() { s.pool.Close() }

func (s *PostgresStore) migrate(ctx context.Context) error {
	files, err := migrations.Files.ReadDir(".")
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Servers starting at the same time take turns.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(3729)"); err != nil {
			return err
		}
		for _, file := range files {
			sql, err := migrations.Files.ReadFile(file.Name())
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("%s: %w", file.Name(), err)
			}
		}
		return nil
	})
}

func queryContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), queryTimeout)
}

// inTx runs fn in a transaction that commits only when fn succeeds.
func (s *PostgresStore) inTx(fn func(ctx context.Context, tx pgx.Tx) error) error {
	ctx, cancel := queryContext()
	defer cancel()
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return fn(ctx, tx) })
}

// querier is implemented by both the pool and a transaction.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// queryOne returns the single matching row, or a "<what> not found" error.
func queryOne[T any](ctx context.Context, db querier, what string, scan pgx.RowToFunc[*T], sql string, args ...any) (*T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	value, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, reject(ErrNotFound, "%s not found", what)
	}
	return value, err
}

func queryAll[T any](ctx context.Context, db querier, scan pgx.RowToFunc[T], sql string, args ...any) ([]T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

// --- Row mapping ---

const (
	userColumns = `id, username, email, password_hash, avatar_url, bio, global_elo, tokens,
		rank, division, rank_label, stats, elo_ratings, created_at, updated_at`
	questionColumns = `id, author_id, title, description, code, anonymized_code, language, tags,
		difficulty, min_elo, bounty, status, view_count, answer_count,
		COALESCE(matched_expert_id, ''), matched_at, created_at, updated_at`
	answerColumns = `id, question_id, author_id, code, explanation, upvotes, downvotes,
		elo_awarded, is_accepted, created_at`
)

func scanUser(row pgx.CollectableRow) (*models.User, error) {
	u := &models.User{}
	var stats, ratings []byte
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.AvatarURL, &u.Bio, &u.GlobalElo, &u.Tokens,
		&u.Rank, &u.Division, &u.RankLabel, &stats, &ratings, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(stats, &u.Stats); err != nil {
		return nil, fmt.Errorf("user %s has invalid stats: %w", u.ID, err)
	}
	if err := json.Unmarshal(ratings, &u.EloRatings); err != nil {
		return nil, fmt.Errorf("user %s has invalid ratings: %w", u.ID, err)
	}
	if u.EloRatings == nil {
		u.EloRatings = make(map[string]int)
	}
	return u, nil
}

func scanQuestion(row pgx.CollectableRow) (*models.Question, error) {
	q := &models.Question{}
	err := row.Scan(&q.ID, &q.AuthorID, &q.Title, &q.Description, &q.Code, &q.AnonymizedCode, &q.Language, &q.Tags,
		&q.Difficulty, &q.MinElo, &q.Bounty, &q.Status, &q.ViewCount, &q.AnswerCount,
		&q.MatchedExpertID, &q.MatchedAt, &q.CreatedAt, &q.UpdatedAt)
	return q, err
}

func scanAnswer(row pgx.CollectableRow) (*models.Answer, error) {
	a := &models.Answer{}
	err := row.Scan(&a.ID, &a.QuestionID, &a.AuthorID, &a.Code, &a.Explanation, &a.Upvotes, &a.Downvotes,
		&a.EloAwarded, &a.IsAccepted, &a.CreatedAt)
	return a, err
}

func scanEloChange(row pgx.CollectableRow) (models.EloChange, error) {
	var h models.EloChange
	err := row.Scan(&h.ID, &h.UserID, &h.Language, &h.OldElo, &h.NewElo, &h.Delta, &h.Reason, &h.RelatedID, &h.CreatedAt)
	return h, err
}

// --- Users ---

func (s *PostgresStore) CreateUser(username, email, passwordHash string) (*models.User, error) {
	ctx, cancel := queryContext()
	defer cancel()
	errTaken := reject(ErrConflict, "email or username already registered")

	var taken bool
	if err := s.pool.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM users WHERE LOWER(username) = LOWER($1) OR LOWER(email) = LOWER($2))",
		username, email).Scan(&taken); err != nil {
		return nil, err
	}
	if taken {
		return nil, errTaken
	}

	u := newUser(username, email, passwordHash)
	stats, _ := json.Marshal(u.Stats)
	ratings, _ := json.Marshal(u.EloRatings)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO users (id, username, email, password_hash, avatar_url, bio, global_elo, tokens,
			rank, division, rank_label, stats, elo_ratings, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
		u.ID, u.Username, u.Email, u.PasswordHash, u.AvatarURL, u.Bio, u.GlobalElo, u.Tokens,
		u.Rank, u.Division, u.RankLabel, stats, ratings, u.CreatedAt, u.UpdatedAt)

	const uniqueViolation = "23505" // two sign-ups at the same moment
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return nil, errTaken
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (s *PostgresStore) GetUserByID(id string) (*models.User, error) {
	ctx, cancel := queryContext()
	defer cancel()
	return queryOne(ctx, s.pool, "user", scanUser, "SELECT "+userColumns+" FROM users WHERE id = $1", id)
}

func (s *PostgresStore) GetUserByEmail(email string) (*models.User, error) {
	ctx, cancel := queryContext()
	defer cancel()
	return queryOne(ctx, s.pool, "user", scanUser, "SELECT "+userColumns+" FROM users WHERE LOWER(email) = LOWER($1)", email)
}

// usersByID loads several users with one query.
func usersByID(ctx context.Context, db querier, ids []string) (map[string]*models.User, error) {
	users, err := queryAll(ctx, db, scanUser, "SELECT "+userColumns+" FROM users WHERE id = ANY($1)", ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*models.User, len(users))
	for _, u := range users {
		byID[u.ID] = u
	}
	return byID, nil
}

// lockUser loads a user and keeps others from changing it until tx ends, so two
// payments at the same moment cannot both spend the same balance.
func lockUser(ctx context.Context, tx pgx.Tx, id string) (*models.User, error) {
	return queryOne(ctx, tx, "user", scanUser, "SELECT "+userColumns+" FROM users WHERE id = $1 FOR UPDATE", id)
}

// saveUser writes the fields the rules can change.
func saveUser(ctx context.Context, tx pgx.Tx, u *models.User) error {
	stats, _ := json.Marshal(u.Stats)
	ratings, _ := json.Marshal(u.EloRatings)
	_, err := tx.Exec(ctx, `
		UPDATE users SET global_elo = $2, tokens = $3, rank = $4, division = $5, rank_label = $6,
			stats = $7, elo_ratings = $8, updated_at = NOW()
		WHERE id = $1`,
		u.ID, u.GlobalElo, u.Tokens, u.Rank, u.Division, u.RankLabel, stats, ratings)
	return err
}

// --- Questions ---

func (s *PostgresStore) CreateQuestion(q *models.Question) error {
	return s.inTx(func(ctx context.Context, tx pgx.Tx) error {
		author, err := lockUser(ctx, tx, q.AuthorID)
		if err != nil {
			return err
		}
		if err := openQuestion(author, q); err != nil {
			return err
		}
		if err := saveUser(ctx, tx, author); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO questions (id, author_id, title, description, code, anonymized_code, language, tags,
				difficulty, min_elo, bounty, status, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
			q.ID, q.AuthorID, q.Title, q.Description, q.Code, q.AnonymizedCode, q.Language, q.Tags,
			q.Difficulty, q.MinElo, q.Bounty, q.Status, q.CreatedAt, q.UpdatedAt)
		return err
	})
}

func (s *PostgresStore) GetQuestion(id string) (*models.Question, error) {
	ctx, cancel := queryContext()
	defer cancel()

	q, err := queryOne(ctx, s.pool, "question", scanQuestion, "SELECT "+questionColumns+" FROM questions WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	answers, err := queryAll(ctx, s.pool, scanAnswer, "SELECT "+answerColumns+" FROM answers WHERE question_id = $1", id)
	if err != nil {
		return nil, err
	}

	ids := []string{q.AuthorID, q.MatchedExpertID}
	for _, a := range answers {
		ids = append(ids, a.AuthorID)
	}
	users, err := usersByID(ctx, s.pool, ids)
	if err != nil {
		return nil, err
	}
	q.Author = users[q.AuthorID]
	q.MatchedExpert = users[q.MatchedExpertID]
	q.Answers = make([]models.Answer, len(answers))
	for i, a := range answers {
		a.Author = users[a.AuthorID]
		q.Answers[i] = *a
	}
	sortAnswers(q.Answers)
	return q, nil
}

func (s *PostgresStore) ListQuestions(f QuestionFilter) (*models.QuestionPage, error) {
	ctx, cancel := queryContext()
	defer cancel()

	const where = " FROM questions WHERE ($1 = '' OR language = $1) AND ($2 = '' OR status = $2)"
	var total int
	if err := s.pool.QueryRow(ctx, "SELECT COUNT(*)"+where, f.Language, f.Status).Scan(&total); err != nil {
		return nil, err
	}
	questions, err := queryAll(ctx, s.pool, scanQuestion,
		"SELECT "+questionColumns+where+" ORDER BY created_at DESC LIMIT $3 OFFSET $4",
		f.Language, f.Status, f.PerPage, (f.Page-1)*f.PerPage)
	if err != nil {
		return nil, err
	}

	ids := make([]string, len(questions))
	for i, q := range questions {
		ids[i] = q.AuthorID
	}
	authors, err := usersByID(ctx, s.pool, ids)
	if err != nil {
		return nil, err
	}
	for _, q := range questions {
		q.Author = authors[q.AuthorID]
	}
	return questionPage(questions, total, f), nil
}

func (s *PostgresStore) RecordView(questionID string) error {
	ctx, cancel := queryContext()
	defer cancel()
	_, err := s.pool.Exec(ctx, "UPDATE questions SET view_count = view_count + 1 WHERE id = $1", questionID)
	return err
}

func (s *PostgresStore) AssignExpert(questionID, expertID string, at time.Time) error {
	ctx, cancel := queryContext()
	defer cancel()
	tag, err := s.pool.Exec(ctx, "UPDATE questions SET matched_expert_id = $2, matched_at = $3 WHERE id = $1", questionID, expertID, at)
	if err == nil && tag.RowsAffected() == 0 {
		return reject(ErrNotFound, "question not found")
	}
	return err
}

func lockQuestion(ctx context.Context, tx pgx.Tx, id string) (*models.Question, error) {
	return queryOne(ctx, tx, "question", scanQuestion, "SELECT "+questionColumns+" FROM questions WHERE id = $1 FOR UPDATE", id)
}

// --- Answers ---

func (s *PostgresStore) CreateAnswer(a *models.Answer) error {
	return s.inTx(func(ctx context.Context, tx pgx.Tx) error {
		q, err := lockQuestion(ctx, tx, a.QuestionID)
		if err != nil {
			return err
		}
		if err := checkCanAnswer(q); err != nil {
			return err
		}
		a.ID = uuid.NewString()
		a.CreatedAt = time.Now()
		if _, err := tx.Exec(ctx, `
			INSERT INTO answers (id, question_id, author_id, code, explanation, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			a.ID, a.QuestionID, a.AuthorID, a.Code, a.Explanation, a.CreatedAt); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE questions SET answer_count = answer_count + 1, updated_at = NOW() WHERE id = $1", q.ID)
		return err
	})
}

func (s *PostgresStore) AcceptAnswer(answerID, userID string) (questionID string, reward *AcceptOutcome, err error) {
	err = s.inTx(func(ctx context.Context, tx pgx.Tx) error {
		answer, err := queryOne(ctx, tx, "answer", scanAnswer, "SELECT "+answerColumns+" FROM answers WHERE id = $1", answerID)
		if err != nil {
			return err
		}
		// Locking the question makes a second, simultaneous accept wait and then fail.
		q, err := lockQuestion(ctx, tx, answer.QuestionID)
		if err != nil {
			return err
		}
		if err := checkCanAccept(q, userID); err != nil {
			return err
		}
		questionID = q.ID

		facts := acceptFacts{NetVotes: answer.Upvotes - answer.Downvotes, Views: q.ViewCount}
		if err := tx.QueryRow(ctx, `
			SELECT (SELECT COUNT(DISTINCT author_id) FROM answers WHERE question_id = $1),
			       (SELECT COUNT(*) FROM answers a JOIN questions q ON q.id = a.question_id
			        WHERE a.is_accepted AND a.author_id = $2 AND q.author_id = $3)`,
			q.ID, answer.AuthorID, q.AuthorID).Scan(&facts.Answerers, &facts.PriorPairSolves); err != nil {
			return err
		}

		if answer.AuthorID != q.AuthorID {
			solver, err := lockUser(ctx, tx, answer.AuthorID)
			if err != nil {
				return err
			}
			reward = rewardSolver(solver, q, answerID, facts)
			if err := saveUser(ctx, tx, solver); err != nil {
				return err
			}
			h := reward.historyEntry()
			if _, err := tx.Exec(ctx, `
				INSERT INTO elo_history (id, user_id, language, old_elo, new_elo, delta, reason, related_id, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
				h.ID, h.UserID, h.Language, h.OldElo, h.NewElo, h.Delta, h.Reason, h.RelatedID, h.CreatedAt); err != nil {
				return err
			}
			answer.EloAwarded = reward.EloDelta
		}

		if _, err := tx.Exec(ctx, "UPDATE answers SET is_accepted = TRUE, elo_awarded = $2 WHERE id = $1", answerID, answer.EloAwarded); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE questions SET status = $2, updated_at = NOW() WHERE id = $1", q.ID, models.StatusSolved)
		return err
	})
	if err != nil {
		return "", nil, err
	}
	return questionID, reward, nil
}

func (s *PostgresStore) VoteAnswer(answerID, userID string, upvote bool) (result *models.VoteResult, err error) {
	err = s.inTx(func(ctx context.Context, tx pgx.Tx) error {
		a, err := queryOne(ctx, tx, "answer", scanAnswer, "SELECT "+answerColumns+" FROM answers WHERE id = $1 FOR UPDATE", answerID)
		if err != nil {
			return err
		}
		var previous int
		err = tx.QueryRow(ctx, "SELECT value FROM answer_votes WHERE answer_id = $1 AND user_id = $2", answerID, userID).Scan(&previous)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		vote, err := castVote(a, userID, previous, upvote)
		if err != nil {
			return err
		}

		if vote == 0 {
			_, err = tx.Exec(ctx, "DELETE FROM answer_votes WHERE answer_id = $1 AND user_id = $2", answerID, userID)
		} else {
			_, err = tx.Exec(ctx, `
				INSERT INTO answer_votes (answer_id, user_id, value) VALUES ($1, $2, $3)
				ON CONFLICT (answer_id, user_id) DO UPDATE SET value = EXCLUDED.value`, answerID, userID, vote)
		}
		if err != nil {
			return err
		}
		result = &models.VoteResult{Upvotes: a.Upvotes, Downvotes: a.Downvotes, Vote: vote}
		_, err = tx.Exec(ctx, "UPDATE answers SET upvotes = $2, downvotes = $3 WHERE id = $1", answerID, a.Upvotes, a.Downvotes)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// --- Rankings and stats ---

func (s *PostgresStore) GetLeaderboard(language string, limit int) ([]models.LeaderboardEntry, error) {
	ctx, cancel := queryContext()
	defer cancel()

	sql, args := "SELECT "+userColumns+" FROM users ORDER BY global_elo DESC, username LIMIT $1", []any{limit}
	if !isGlobal(language) {
		sql = "SELECT " + userColumns + ` FROM users WHERE elo_ratings ? $2
			ORDER BY (elo_ratings->>$2)::int DESC, username LIMIT $1`
		args = append(args, language)
	}
	ranked, err := queryAll(ctx, s.pool, scanUser, sql, args...)
	if err != nil {
		return nil, err
	}
	return leaderboard(ranked, language), nil
}

func (s *PostgresStore) GetEloHistory(userID string) ([]models.EloChange, error) {
	ctx, cancel := queryContext()
	defer cancel()
	return queryAll(ctx, s.pool, scanEloChange, `
		SELECT id, user_id, language, old_elo, new_elo, delta, COALESCE(reason, ''), COALESCE(related_id, ''), created_at
		FROM elo_history WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`, userID, maxEloHistory)
}

func (s *PostgresStore) GetStats() (*models.PlatformStats, error) {
	ctx, cancel := queryContext()
	defer cancel()

	stats := &models.PlatformStats{Languages: make(map[string]int)}
	if err := s.pool.QueryRow(ctx, `
		SELECT (SELECT COUNT(*) FROM users),
		       (SELECT COALESCE(SUM((stats->>'questionsSolved')::int), 0) FROM users)`,
	).Scan(&stats.TotalUsers, &stats.TotalSolved); err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, "SELECT language, COUNT(*) FROM questions GROUP BY language")
	if err != nil {
		return nil, err
	}
	var language string
	var count int
	_, err = pgx.ForEachRow(rows, []any{&language, &count}, func() error {
		stats.Languages[language] = count
		stats.TotalQuestions += count
		return nil
	})
	return stats, err
}
