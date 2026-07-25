package database

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/elocode/backend/internal/matchmaker"
	"github.com/elocode/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(dbURL string) (*PostgresStore, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}
	config.MaxConns = 25
	config.MinConns = 2

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	return &PostgresStore{pool: pool}, nil
}

// --- Helper Scanners ---

func scanUser(row pgx.Row) (*models.User, error) {
	u := &models.User{}
	var statsBytes, elosBytes []byte
	err := row.Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.AvatarURL, &u.Bio,
		&u.GlobalElo, &u.Tokens, &u.Rank, &u.Division, &u.RankLabel,
		&statsBytes, &elosBytes, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(statsBytes, &u.Stats)
	_ = json.Unmarshal(elosBytes, &u.EloRatings)
	if u.EloRatings == nil {
		u.EloRatings = make(map[string]int)
	}
	return u, nil
}

func (s *PostgresStore) saveUser(ctx context.Context, tx pgx.Tx, u *models.User) error {
	statsBytes, _ := json.Marshal(u.Stats)
	elosBytes, _ := json.Marshal(u.EloRatings)
	query := `
		INSERT INTO users (
			id, username, email, password_hash, avatar_url, bio,
			global_elo, tokens, rank, division, rank_label,
			stats, elo_ratings, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		ON CONFLICT (id) DO UPDATE SET
			global_elo = EXCLUDED.global_elo,
			tokens = EXCLUDED.tokens,
			rank = EXCLUDED.rank,
			division = EXCLUDED.division,
			rank_label = EXCLUDED.rank_label,
			stats = EXCLUDED.stats,
			elo_ratings = EXCLUDED.elo_ratings,
			updated_at = EXCLUDED.updated_at`

	args := []interface{}{
		u.ID, u.Username, u.Email, u.PasswordHash, u.AvatarURL, u.Bio,
		u.GlobalElo, u.Tokens, u.Rank, u.Division, u.RankLabel,
		statsBytes, elosBytes, u.CreatedAt, time.Now(),
	}
	if tx != nil {
		_, err := tx.Exec(ctx, query, args...)
		return err
	}
	_, err := s.pool.Exec(ctx, query, args...)
	return err
}

// --- User Operations ---

func (s *PostgresStore) CreateUser(username, email, passwordHash string) (*models.User, error) {
	ctx := context.Background()

	var count int
	err := s.pool.QueryRow(ctx, "SELECT COUNT(*) FROM users WHERE email = $1 OR username = $2", email, username).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, fmt.Errorf("email or username already registered")
	}

	user := &models.User{
		ID:           uuid.New().String(),
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		AvatarURL:    fmt.Sprintf("https://api.dicebear.com/9.x/identicon/svg?seed=%s", username),
		EloRatings:   make(map[string]int),
		GlobalElo:    matchmaker.DefaultElo,
		Tokens:       500,
		Stats:        models.UserStats{},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	tier, div := models.RankFor(user.GlobalElo)
	user.Rank = tier
	user.Division = div
	user.RankLabel = models.RankLabel(user.GlobalElo)

	if err := s.saveUser(ctx, nil, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *PostgresStore) GetUserByID(id string) (*models.User, error) {
	ctx := context.Background()
	query := `SELECT id, username, email, password_hash, avatar_url, bio, global_elo, tokens, rank, division, rank_label, stats, elo_ratings, created_at, updated_at FROM users WHERE id = $1`
	u, err := scanUser(s.pool.QueryRow(ctx, query, id))
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return u, err
}

func (s *PostgresStore) GetUserByEmail(email string) (*models.User, error) {
	ctx := context.Background()
	query := `SELECT id, username, email, password_hash, avatar_url, bio, global_elo, tokens, rank, division, rank_label, stats, elo_ratings, created_at, updated_at FROM users WHERE email = $1`
	u, err := scanUser(s.pool.QueryRow(ctx, query, email))
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return u, err
}

func (s *PostgresStore) GetAllUsers() []*models.User {
	ctx := context.Background()
	query := `SELECT id, username, email, password_hash, avatar_url, bio, global_elo, tokens, rank, division, rank_label, stats, elo_ratings, created_at, updated_at FROM users`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return []*models.User{}
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		if u, err := scanUser(rows); err == nil {
			users = append(users, u)
		}
	}
	return users
}

func (s *PostgresStore) UpdateUserElo(userID, language string, newElo, delta int, reason, relatedID string) error {
	ctx := context.Background()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	u, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}
	oldElo := u.EloRatings[language]
	u.EloRatings[language] = newElo

	total := 0
	count := 0
	for _, elo := range u.EloRatings {
		total += elo
		count++
	}
	if count > 0 {
		u.GlobalElo = total / count
	}
	tier, div := models.RankFor(u.GlobalElo)
	u.Rank = tier
	u.Division = div
	u.RankLabel = models.RankLabel(u.GlobalElo)

	if err := s.saveUser(ctx, tx, u); err != nil {
		return err
	}

	histQuery := `INSERT INTO elo_history (id, user_id, language, old_elo, new_elo, delta, reason, related_id, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err = tx.Exec(ctx, histQuery, uuid.New().String(), userID, language, oldElo, newElo, delta, reason, relatedID, time.Now())
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// --- Question Operations ---

func (s *PostgresStore) CreateQuestion(q *models.Question) error {
	ctx := context.Background()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if q.Bounty > 0 {
		author, err := s.GetUserByID(q.AuthorID)
		if err != nil {
			return fmt.Errorf("author not found")
		}
		if author.Tokens < q.Bounty {
			return fmt.Errorf("insufficient balance: bounty of %d exceeds your %d tokens", q.Bounty, author.Tokens)
		}
		author.Tokens -= q.Bounty
		author.Stats.QuestionsAsked++
		if err := s.saveUser(ctx, tx, author); err != nil {
			return err
		}
	} else {
		_, _ = tx.Exec(ctx, `UPDATE users SET stats = jsonb_set(stats, '{questionsAsked}', (COALESCE(stats->>'questionsAsked', '0')::int + 1)::text::jsonb) WHERE id = $1`, q.AuthorID)
	}

	q.ID = uuid.New().String()
	q.CreatedAt = time.Now()
	q.UpdatedAt = time.Now()
	q.Status = models.StatusOpen
	q.ViewCount = 0
	q.AnswerCount = 0

	switch q.Difficulty {
	case models.DiffEasy:
		q.MinElo = 0
	case models.DiffMedium:
		q.MinElo = 1200
	case models.DiffHard:
		q.MinElo = 1600
	case models.DiffExpert:
		q.MinElo = 2000
	}

	query := `
		INSERT INTO questions (
			id, author_id, title, description, code, anonymized_code,
			language, tags, difficulty, min_elo, bounty, status,
			view_count, answer_count, matched_expert_id, matched_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`

	_, err = tx.Exec(ctx, query,
		q.ID, q.AuthorID, q.Title, q.Description, q.Code, q.AnonymizedCode,
		q.Language, q.Tags, string(q.Difficulty), q.MinElo, q.Bounty, string(q.Status),
		q.ViewCount, q.AnswerCount, q.MatchedExpertID, q.MatchedAt, q.CreatedAt, q.UpdatedAt,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *PostgresStore) GetQuestionByID(id string) (*models.Question, error) {
	ctx := context.Background()
	_, _ = s.pool.Exec(ctx, "UPDATE questions SET view_count = view_count + 1 WHERE id = $1", id)

	query := `SELECT id, author_id, title, description, code, anonymized_code, language, tags, difficulty, min_elo, bounty, status, view_count, answer_count, matched_expert_id, matched_at, created_at, updated_at FROM questions WHERE id = $1`
	q := &models.Question{}
	var diffStr, statusStr string
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&q.ID, &q.AuthorID, &q.Title, &q.Description, &q.Code, &q.AnonymizedCode,
		&q.Language, &q.Tags, &diffStr, &q.MinElo, &q.Bounty, &statusStr,
		&q.ViewCount, &q.AnswerCount, &q.MatchedExpertID, &q.MatchedAt, &q.CreatedAt, &q.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("question not found")
	}
	q.Difficulty = models.DifficultyLevel(diffStr)
	q.Status = models.QuestionStatus(statusStr)

	if author, err := s.GetUserByID(q.AuthorID); err == nil {
		q.Author = author
	}

	q.Answers = s.getAnswersByQuestionID(ctx, q.ID)
	return q, nil
}

func (s *PostgresStore) getAnswersByQuestionID(ctx context.Context, qID string) []models.Answer {
	query := `SELECT id, question_id, author_id, code, explanation, upvotes, downvotes, elo_awarded, is_accepted, created_at FROM answers WHERE question_id = $1`
	rows, err := s.pool.Query(ctx, query, qID)
	if err != nil {
		return []models.Answer{}
	}
	defer rows.Close()

	var answers []models.Answer
	for rows.Next() {
		var a models.Answer
		if err := rows.Scan(&a.ID, &a.QuestionID, &a.AuthorID, &a.Code, &a.Explanation, &a.Upvotes, &a.Downvotes, &a.EloAwarded, &a.IsAccepted, &a.CreatedAt); err == nil {
			if author, err := s.GetUserByID(a.AuthorID); err == nil {
				a.Author = author
			}
			answers = append(answers, a)
		}
	}

	sort.Slice(answers, func(i, j int) bool {
		if answers[i].IsAccepted != answers[j].IsAccepted {
			return answers[i].IsAccepted
		}
		return answers[i].Upvotes-answers[i].Downvotes > answers[j].Upvotes-answers[j].Downvotes
	})
	return answers
}

func (s *PostgresStore) GetQuestions(language, status string, page, perPage int) (*models.PaginatedResponse, error) {
	ctx := context.Background()

	var conditions []string
	var args []interface{}
	idx := 1
	if language != "" && !strings.EqualFold(language, "all") {
		conditions = append(conditions, fmt.Sprintf("LOWER(language) = LOWER($%d)", idx))
		args = append(args, language)
		idx++
	}
	if status != "" && !strings.EqualFold(status, "all") {
		conditions = append(conditions, fmt.Sprintf("status = $%d", idx))
		args = append(args, status)
		idx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	_ = s.pool.QueryRow(ctx, "SELECT COUNT(*) FROM questions "+whereClause, args...).Scan(&total)

	totalPages := int(math.Ceil(float64(total) / float64(perPage)))
	offset := (page - 1) * perPage

	query := fmt.Sprintf(`
		SELECT id, author_id, title, description, code, anonymized_code, language, tags, difficulty, min_elo, bounty, status, view_count, answer_count, matched_expert_id, matched_at, created_at, updated_at
		FROM questions %s ORDER BY created_at DESC LIMIT %d OFFSET %d`, whereClause, perPage, offset)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return &models.PaginatedResponse{Data: []*models.Question{}, Total: 0, Page: page, PerPage: perPage, TotalPages: 0}, nil
	}
	defer rows.Close()

	var list []*models.Question
	for rows.Next() {
		q := &models.Question{}
		var diffStr, statusStr string
		if err := rows.Scan(&q.ID, &q.AuthorID, &q.Title, &q.Description, &q.Code, &q.AnonymizedCode, &q.Language, &q.Tags, &diffStr, &q.MinElo, &q.Bounty, &statusStr, &q.ViewCount, &q.AnswerCount, &q.MatchedExpertID, &q.MatchedAt, &q.CreatedAt, &q.UpdatedAt); err == nil {
			q.Difficulty = models.DifficultyLevel(diffStr)
			q.Status = models.QuestionStatus(statusStr)
			if author, err := s.GetUserByID(q.AuthorID); err == nil {
				q.Author = author
			}
			list = append(list, q)
		}
	}

	return &models.PaginatedResponse{
		Data:       list,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// --- Answer Operations ---

func (s *PostgresStore) CreateAnswer(a *models.Answer) error {
	ctx := context.Background()
	a.ID = uuid.New().String()
	a.CreatedAt = time.Now()

	query := `INSERT INTO answers (id, question_id, author_id, code, explanation, upvotes, downvotes, elo_awarded, is_accepted, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := s.pool.Exec(ctx, query, a.ID, a.QuestionID, a.AuthorID, a.Code, a.Explanation, a.Upvotes, a.Downvotes, a.EloAwarded, a.IsAccepted, a.CreatedAt)
	if err == nil {
		_, _ = s.pool.Exec(ctx, "UPDATE questions SET answer_count = answer_count + 1, updated_at = NOW() WHERE id = $1", a.QuestionID)
	}
	return err
}

func (s *PostgresStore) AcceptAnswer(answerID, userID string) (*AcceptOutcome, error) {
	ctx := context.Background()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var qID, solverID string
	err = tx.QueryRow(ctx, "SELECT question_id, author_id FROM answers WHERE id = $1", answerID).Scan(&qID, &solverID)
	if err != nil {
		return nil, fmt.Errorf("answer not found")
	}

	var authorID, lang, diff, status string
	var bounty int
	err = tx.QueryRow(ctx, "SELECT author_id, language, difficulty, status, bounty FROM questions WHERE id = $1", qID).Scan(&authorID, &lang, &diff, &status, &bounty)
	if err != nil {
		return nil, fmt.Errorf("question not found")
	}

	if authorID != userID {
		return nil, fmt.Errorf("only question author can accept answers")
	}
	if models.QuestionStatus(status) == models.StatusSolved {
		return nil, fmt.Errorf("question already solved")
	}

	_, _ = tx.Exec(ctx, "UPDATE answers SET is_accepted = false WHERE question_id = $1", qID)
	_, _ = tx.Exec(ctx, "UPDATE answers SET is_accepted = true WHERE id = $1", answerID)
	_, _ = tx.Exec(ctx, "UPDATE questions SET status = 'solved', updated_at = NOW() WHERE id = $1", qID)

	if solverID == authorID {
		_ = tx.Commit(ctx)
		return nil, nil
	}

	solver, err := s.GetUserByID(solverID)
	if err != nil {
		return nil, err
	}

	diffElo := matchmaker.DifficultyToElo(diff)
	oldElo, ok := solver.EloRatings[lang]
	if !ok {
		oldElo = matchmaker.DefaultElo
		solver.EloRatings[lang] = oldElo
	}
	baseDelta := matchmaker.CalculateEloChange(oldElo, diffElo, 1.0, solver.Stats.QuestionsSolved)

	var priorCount int
	_ = tx.QueryRow(ctx, `SELECT COUNT(*) FROM answers a JOIN questions q ON a.question_id = q.id WHERE a.author_id = $1 AND q.author_id = $2 AND a.is_accepted = true AND a.id != $3`, solverID, authorID, answerID).Scan(&priorCount)
	pairFactor := 1.0 / float64(1+priorCount)

	delta := int(math.Round(float64(baseDelta) * pairFactor))
	newElo := oldElo + delta

	solver.Stats.QuestionsSolved++
	solver.Stats.BountyEarned += bounty
	solver.Tokens += bounty

	if err := s.saveUser(ctx, tx, solver); err != nil {
		return nil, err
	}

	_, _ = tx.Exec(ctx, "UPDATE answers SET elo_awarded = $1 WHERE id = $2", delta, answerID)

	histQuery := `INSERT INTO elo_history (id, user_id, language, old_elo, new_elo, delta, reason, related_id, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, _ = tx.Exec(ctx, histQuery, uuid.New().String(), solverID, lang, oldElo, newElo, delta, "answer_accepted", qID, time.Now())

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &AcceptOutcome{
		SolverID:      solverID,
		Language:      lang,
		OldElo:        oldElo,
		NewElo:        newElo,
		EloDelta:      delta,
		BountyAwarded: bounty,
		QuestionID:    qID,
		AnswerID:      answerID,
	}, nil
}

func (s *PostgresStore) VoteAnswer(answerID string, upvote bool) error {
	ctx := context.Background()
	col := "upvotes"
	if !upvote {
		col = "downvotes"
	}
	_, err := s.pool.Exec(ctx, fmt.Sprintf("UPDATE answers SET %s = %s + 1 WHERE id = $1", col, col), answerID)
	return err
}

func (s *PostgresStore) GetLeaderboard(language string, limit int) []models.LeaderboardEntry {
	users := s.GetAllUsers()

	type entry struct {
		user *models.User
		elo  int
	}

	var entries []entry
	for _, u := range users {
		if language == "" || language == "global" {
			entries = append(entries, entry{user: u, elo: u.GlobalElo})
		} else if elo, ok := u.EloRatings[language]; ok {
			entries = append(entries, entry{user: u, elo: elo})
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].elo > entries[j].elo
	})

	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}

	result := make([]models.LeaderboardEntry, len(entries))
	for i, e := range entries {
		tier, div := models.RankFor(e.elo)
		result[i] = models.LeaderboardEntry{
			Rank:     i + 1,
			User:     e.user,
			Elo:      e.elo,
			Language: language,
			Tier:     tier,
			Division: div,
			Label:    models.RankLabel(e.elo),
		}
	}
	return result
}

func (s *PostgresStore) GetEloHistory(userID string) []models.EloChange {
	ctx := context.Background()
	query := `SELECT id, user_id, language, old_elo, new_elo, delta, reason, related_id, created_at FROM elo_history WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := s.pool.Query(ctx, query, userID)
	if err != nil {
		return []models.EloChange{}
	}
	defer rows.Close()

	var list []models.EloChange
	for rows.Next() {
		var h models.EloChange
		if err := rows.Scan(&h.ID, &h.UserID, &h.Language, &h.OldElo, &h.NewElo, &h.Delta, &h.Reason, &h.RelatedID, &h.CreatedAt); err == nil {
			list = append(list, h)
		}
	}
	return list
}

func (s *PostgresStore) UserToJSON(u *models.User) ([]byte, error) {
	return json.Marshal(u)
}
