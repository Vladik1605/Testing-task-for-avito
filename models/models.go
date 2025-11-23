package models

import "time"

// User представляет пользователя в системе
type User struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}

// TeamMember представляет участника команды
type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

// Team представляет команду
type Team struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

// PullRequest представляет Pull Request
type PullRequest struct {
	PullRequestID    string    `json:"pull_request_id"`
	PullRequestName  string    `json:"pull_request_name"`
	AuthorID         string    `json:"author_id"`
	Status           string    `json:"status"` // OPEN или MERGED
	AssignedReviewers []string `json:"assigned_reviewers"`
	CreatedAt        *time.Time `json:"createdAt,omitempty"`
	MergedAt         *time.Time `json:"mergedAt,omitempty"`
}

// PullRequestShort представляет краткую информацию о PR
type PullRequestShort struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
	Status          string `json:"status"`
}

// ErrorResponse представляет ответ с ошибкой
type ErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

