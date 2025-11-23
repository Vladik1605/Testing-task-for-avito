package repository

import (
	"database/sql"
	"errors"
	"pr-reviewer-service/models"
	"time"

	_ "github.com/lib/pq"
)

// Repository представляет репозиторий для работы с БД
type Repository struct {
	db *sql.DB
}

// NewRepository создает новый репозиторий
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateTeam создает команду и обновляет/создает пользователей
func (r *Repository) CreateTeam(team *models.Team) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Проверяем, существует ли команда
	var exists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", team.TeamName).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("TEAM_EXISTS")
	}

	// Создаем команду
	_, err = tx.Exec("INSERT INTO teams (team_name) VALUES ($1)", team.TeamName)
	if err != nil {
		return err
	}

	// Создаем/обновляем пользователей
	for _, member := range team.Members {
		_, err = tx.Exec(`
			INSERT INTO users (user_id, username, team_name, is_active)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id) DO UPDATE SET
				username = EXCLUDED.username,
				team_name = EXCLUDED.team_name,
				is_active = EXCLUDED.is_active
		`, member.UserID, member.Username, team.TeamName, member.IsActive)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetTeam получает команду с участниками
func (r *Repository) GetTeam(teamName string) (*models.Team, error) {
	// Проверяем существование команды
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", teamName).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("NOT_FOUND")
	}

	// Получаем участников команды
	rows, err := r.db.Query(`
		SELECT user_id, username, is_active
		FROM users
		WHERE team_name = $1
		ORDER BY user_id
	`, teamName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.TeamMember
	for rows.Next() {
		var member models.TeamMember
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	return &models.Team{
		TeamName: teamName,
		Members:  members,
	}, nil
}

// SetUserActive устанавливает флаг активности пользователя
func (r *Repository) SetUserActive(userID string, isActive bool) (*models.User, error) {
	var user models.User
	err := r.db.QueryRow(`
		UPDATE users
		SET is_active = $1
		WHERE user_id = $2
		RETURNING user_id, username, team_name, is_active
	`, isActive, userID).Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive)

	if err == sql.ErrNoRows {
		return nil, errors.New("NOT_FOUND")
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUser получает пользователя по ID
func (r *Repository) GetUser(userID string) (*models.User, error) {
	var user models.User
	err := r.db.QueryRow(`
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE user_id = $1
	`, userID).Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive)

	if err == sql.ErrNoRows {
		return nil, errors.New("NOT_FOUND")
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// CreatePullRequest создает PR и назначает ревьюверов
func (r *Repository) CreatePullRequest(prID, prName, authorID string, reviewers []string) (*models.PullRequest, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Проверяем, существует ли PR
	var exists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pull_requests WHERE pull_request_id = $1)", prID).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("PR_EXISTS")
	}

	// Проверяем существование автора
	var authorExists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE user_id = $1)", authorID).Scan(&authorExists)
	if err != nil {
		return nil, err
	}
	if !authorExists {
		return nil, errors.New("NOT_FOUND")
	}

	now := time.Now()
	_, err = tx.Exec(`
		INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status, created_at)
		VALUES ($1, $2, $3, 'OPEN', $4)
	`, prID, prName, authorID, now)
	if err != nil {
		return nil, err
	}

	// Добавляем ревьюверов
	for _, reviewerID := range reviewers {
		_, err = tx.Exec(`
			INSERT INTO pr_reviewers (pull_request_id, reviewer_id)
			VALUES ($1, $2)
		`, prID, reviewerID)
		if err != nil {
			return nil, err
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return r.GetPullRequest(prID)
}

// GetPullRequest получает PR по ID
func (r *Repository) GetPullRequest(prID string) (*models.PullRequest, error) {
	var pr models.PullRequest
	var createdAt, mergedAt sql.NullTime

	err := r.db.QueryRow(`
		SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
		FROM pull_requests
		WHERE pull_request_id = $1
	`, prID).Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &createdAt, &mergedAt)

	if err == sql.ErrNoRows {
		return nil, errors.New("NOT_FOUND")
	}
	if err != nil {
		return nil, err
	}

	if createdAt.Valid {
		pr.CreatedAt = &createdAt.Time
	}
	if mergedAt.Valid {
		pr.MergedAt = &mergedAt.Time
	}

	// Получаем ревьюверов
	rows, err := r.db.Query(`
		SELECT reviewer_id
		FROM pr_reviewers
		WHERE pull_request_id = $1
		ORDER BY reviewer_id
	`, prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var reviewerID string
		if err := rows.Scan(&reviewerID); err != nil {
			return nil, err
		}
		pr.AssignedReviewers = append(pr.AssignedReviewers, reviewerID)
	}

	return &pr, nil
}

// MergePullRequest помечает PR как MERGED (идемпотентная операция)
func (r *Repository) MergePullRequest(prID string) (*models.PullRequest, error) {
	// Проверяем существование PR
	pr, err := r.GetPullRequest(prID)
	if err != nil {
		return nil, err
	}

	// Если уже MERGED, просто возвращаем текущее состояние
	if pr.Status == "MERGED" {
		return pr, nil
	}

	now := time.Now()
	_, err = r.db.Exec(`
		UPDATE pull_requests
		SET status = 'MERGED', merged_at = $1
		WHERE pull_request_id = $2
	`, now, prID)
	if err != nil {
		return nil, err
	}

	return r.GetPullRequest(prID)
}

// ReassignReviewer переназначает ревьювера
func (r *Repository) ReassignReviewer(prID, oldUserID, newUserID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Проверяем, что PR существует и не MERGED
	var status string
	err = tx.QueryRow("SELECT status FROM pull_requests WHERE pull_request_id = $1", prID).Scan(&status)
	if err == sql.ErrNoRows {
		return errors.New("NOT_FOUND")
	}
	if err != nil {
		return err
	}
	if status == "MERGED" {
		return errors.New("PR_MERGED")
	}

	// Проверяем, что старый ревьювер назначен
	var assigned bool
	err = tx.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM pr_reviewers WHERE pull_request_id = $1 AND reviewer_id = $2)
	`, prID, oldUserID).Scan(&assigned)
	if err != nil {
		return err
	}
	if !assigned {
		return errors.New("NOT_ASSIGNED")
	}

	// Заменяем ревьювера
	_, err = tx.Exec(`
		UPDATE pr_reviewers
		SET reviewer_id = $1
		WHERE pull_request_id = $2 AND reviewer_id = $3
	`, newUserID, prID, oldUserID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetUserReviewPRs получает PR'ы, где пользователь назначен ревьювером
func (r *Repository) GetUserReviewPRs(userID string) ([]models.PullRequestShort, error) {
	// Проверяем существование пользователя
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE user_id = $1)", userID).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("NOT_FOUND")
	}

	rows, err := r.db.Query(`
		SELECT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status
		FROM pull_requests pr
		INNER JOIN pr_reviewers prr ON pr.pull_request_id = prr.pull_request_id
		WHERE prr.reviewer_id = $1
		ORDER BY pr.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []models.PullRequestShort
	for rows.Next() {
		var pr models.PullRequestShort
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status); err != nil {
			return nil, err
		}
		prs = append(prs, pr)
	}

	return prs, nil
}

// GetActiveTeamMembers получает активных участников команды (исключая указанного пользователя)
func (r *Repository) GetActiveTeamMembers(teamName string, excludeUserID string) ([]models.User, error) {
	rows, err := r.db.Query(`
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE team_name = $1 AND is_active = true AND user_id != $2
		ORDER BY user_id
	`, teamName, excludeUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}
