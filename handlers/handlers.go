package handlers

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"pr-reviewer-service/models"
	"pr-reviewer-service/repository"
	"time"
)

// Handlers содержит обработчики HTTP запросов
type Handlers struct {
	repo *repository.Repository
}

// NewHandlers создает новый экземпляр handlers
func NewHandlers(repo *repository.Repository) *Handlers {
	return &Handlers{repo: repo}
}

// CreateTeam обрабатывает POST /team/add
func (h *Handlers) CreateTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var team models.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		h.sendError(w, "NOT_FOUND", "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.repo.CreateTeam(&team); err != nil {
		if err.Error() == "TEAM_EXISTS" {
			h.sendError(w, "TEAM_EXISTS", "team_name already exists", http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"team": team,
	})
}

// GetTeam обрабатывает GET /team/get
func (h *Handlers) GetTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		h.sendError(w, "NOT_FOUND", "team_name parameter is required", http.StatusBadRequest)
		return
	}

	team, err := h.repo.GetTeam(teamName)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			h.sendError(w, "NOT_FOUND", "resource not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(team)
}

// SetUserActive обрабатывает POST /users/setIsActive
func (h *Handlers) SetUserActive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		UserID   string `json:"user_id"`
		IsActive bool   `json:"is_active"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "NOT_FOUND", "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.repo.SetUserActive(req.UserID, req.IsActive)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			h.sendError(w, "NOT_FOUND", "resource not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user": user,
	})
}

// CreatePullRequest обрабатывает POST /pullRequest/create
func (h *Handlers) CreatePullRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PullRequestID   string `json:"pull_request_id"`
		PullRequestName string `json:"pull_request_name"`
		AuthorID        string `json:"author_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "NOT_FOUND", "invalid request body", http.StatusBadRequest)
		return
	}

	// Получаем автора для определения его команды
	author, err := h.repo.GetUser(req.AuthorID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			h.sendError(w, "NOT_FOUND", "resource not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Получаем активных участников команды (исключая автора)
	activeMembers, err := h.repo.GetActiveTeamMembers(author.TeamName, req.AuthorID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Назначаем до 2 ревьюверов случайным образом
	reviewers := h.selectReviewers(activeMembers, 2)

	pr, err := h.repo.CreatePullRequest(req.PullRequestID, req.PullRequestName, req.AuthorID, reviewers)
	if err != nil {
		if err.Error() == "PR_EXISTS" {
			h.sendError(w, "PR_EXISTS", "PR id already exists", http.StatusConflict)
			return
		}
		if err.Error() == "NOT_FOUND" {
			h.sendError(w, "NOT_FOUND", "resource not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pr": pr,
	})
}

// MergePullRequest обрабатывает POST /pullRequest/merge
func (h *Handlers) MergePullRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PullRequestID string `json:"pull_request_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "NOT_FOUND", "invalid request body", http.StatusBadRequest)
		return
	}

	pr, err := h.repo.MergePullRequest(req.PullRequestID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			h.sendError(w, "NOT_FOUND", "resource not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pr": pr,
	})
}

// ReassignReviewer обрабатывает POST /pullRequest/reassign
func (h *Handlers) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PullRequestID string `json:"pull_request_id"`
		OldUserID     string `json:"old_user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "NOT_FOUND", "invalid request body", http.StatusBadRequest)
		return
	}

	// Получаем PR для проверки статуса
	pr, err := h.repo.GetPullRequest(req.PullRequestID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			h.sendError(w, "NOT_FOUND", "resource not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if pr.Status == "MERGED" {
		h.sendError(w, "PR_MERGED", "cannot reassign on merged PR", http.StatusConflict)
		return
	}

	// Получаем старого ревьювера для определения его команды
	oldReviewer, err := h.repo.GetUser(req.OldUserID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			h.sendError(w, "NOT_FOUND", "resource not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Проверяем, что старый ревьювер назначен на PR
	isAssigned := false
	for _, reviewerID := range pr.AssignedReviewers {
		if reviewerID == req.OldUserID {
			isAssigned = true
			break
		}
	}

	if !isAssigned {
		h.sendError(w, "NOT_ASSIGNED", "reviewer is not assigned to this PR", http.StatusConflict)
		return
	}

	// Получаем активных участников команды старого ревьювера (исключая его самого)
	activeMembers, err := h.repo.GetActiveTeamMembers(oldReviewer.TeamName, req.OldUserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if len(activeMembers) == 0 {
		h.sendError(w, "NO_CANDIDATE", "no active replacement candidate in team", http.StatusConflict)
		return
	}

	// Выбираем случайного нового ревьювера
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	newReviewerID := activeMembers[rng.Intn(len(activeMembers))].UserID

	// Выполняем переназначение
	if err := h.repo.ReassignReviewer(req.PullRequestID, req.OldUserID, newReviewerID); err != nil {
		if err.Error() == "PR_MERGED" {
			h.sendError(w, "PR_MERGED", "cannot reassign on merged PR", http.StatusConflict)
			return
		}
		if err.Error() == "NOT_ASSIGNED" {
			h.sendError(w, "NOT_ASSIGNED", "reviewer is not assigned to this PR", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Получаем обновленный PR
	updatedPR, err := h.repo.GetPullRequest(req.PullRequestID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pr":          updatedPR,
		"replaced_by": newReviewerID,
	})
}

// GetUserReviewPRs обрабатывает GET /users/getReview
func (h *Handlers) GetUserReviewPRs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		h.sendError(w, "NOT_FOUND", "user_id parameter is required", http.StatusBadRequest)
		return
	}

	prs, err := h.repo.GetUserReviewPRs(userID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			h.sendError(w, "NOT_FOUND", "resource not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":       userID,
		"pull_requests": prs,
	})
}

// HealthCheck обрабатывает GET /health
func (h *Handlers) HealthCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}

// selectReviewers выбирает до maxReviewers ревьюверов из списка кандидатов
func (h *Handlers) selectReviewers(candidates []models.User, maxReviewers int) []string {
	if len(candidates) == 0 {
		return []string{}
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	count := maxReviewers
	if len(candidates) < count {
		count = len(candidates)
	}

	// Перемешиваем и берем первых count
	shuffled := make([]models.User, len(candidates))
	copy(shuffled, candidates)
	rng.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	reviewers := make([]string, 0, count)
	for i := 0; i < count; i++ {
		reviewers = append(reviewers, shuffled[i].UserID)
	}

	return reviewers
}

// sendError отправляет ответ с ошибкой
func (h *Handlers) sendError(w http.ResponseWriter, code, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(models.ErrorResponse{
		Error: struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}{
			Code:    code,
			Message: message,
		},
	})
}
