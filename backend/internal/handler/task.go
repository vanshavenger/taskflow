package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vansh-chopra/taskflow/backend/internal/middleware"
	"github.com/vansh-chopra/taskflow/backend/internal/model"
	"github.com/vansh-chopra/taskflow/backend/internal/repository"
)

type TaskHandler struct {
	taskRepo    *repository.TaskRepository
	projectRepo *repository.ProjectRepository
}

func NewTaskHandler(taskRepo *repository.TaskRepository, projectRepo *repository.ProjectRepository) *TaskHandler {
	return &TaskHandler{taskRepo: taskRepo, projectRepo: projectRepo}
}

type createTaskRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Priority    string  `json:"priority"`
	AssigneeID  *string `json:"assignee_id"`
	DueDate     *string `json:"due_date"`
}

type updateTaskRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
	Priority    *string `json:"priority"`
	AssigneeID  *string `json:"assignee_id"`
	DueDate     *string `json:"due_date"`
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid project id")
		return
	}

	_, err = h.projectRepo.GetByID(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	status := r.URL.Query().Get("status")
	assignee := r.URL.Query().Get("assignee")
	page, limit := parsePagination(r)

	tasks, total, err := h.taskRepo.ListByProject(r.Context(), projectID, status, assignee, page, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if tasks == nil {
		tasks = []model.Task{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"tasks": tasks,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid project id")
		return
	}

	_, err = h.projectRepo.GetByID(r.Context(), projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	fields := make(map[string]string)
	if strings.TrimSpace(req.Title) == "" {
		fields["title"] = "is required"
	}

	priority := model.TaskPriorityMedium
	if req.Priority != "" {
		switch model.TaskPriority(req.Priority) {
		case model.TaskPriorityLow, model.TaskPriorityMedium, model.TaskPriorityHigh:
			priority = model.TaskPriority(req.Priority)
		default:
			fields["priority"] = "must be low, medium, or high"
		}
	}

	if len(fields) > 0 {
		writeValidationError(w, fields)
		return
	}

	userID := middleware.GetUserID(r.Context())

	task := &model.Task{
		ID:          uuid.New(),
		Title:       req.Title,
		Description: req.Description,
		Status:      model.TaskStatusTodo,
		Priority:    priority,
		ProjectID:   projectID,
		CreatorID:   userID,
	}

	if req.AssigneeID != nil && *req.AssigneeID != "" {
		parsed, err := uuid.Parse(*req.AssigneeID)
		if err != nil {
			writeValidationError(w, map[string]string{"assignee_id": "invalid uuid"})
			return
		}
		task.AssigneeID = &parsed
	}

	if req.DueDate != nil && *req.DueDate != "" {
		parsed, err := time.Parse("2006-01-02", *req.DueDate)
		if err != nil {
			writeValidationError(w, map[string]string{"due_date": "must be YYYY-MM-DD"})
			return
		}
		task.DueDate = &parsed
	}

	if err := h.taskRepo.Create(r.Context(), task); err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	task, err := h.taskRepo.GetByID(r.Context(), taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req updateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	fields := make(map[string]string)

	if req.Title != nil {
		if strings.TrimSpace(*req.Title) == "" {
			fields["title"] = "cannot be empty"
		} else {
			task.Title = *req.Title
		}
	}

	if req.Description != nil {
		task.Description = req.Description
	}

	if req.Status != nil {
		switch model.TaskStatus(*req.Status) {
		case model.TaskStatusTodo, model.TaskStatusInProgress, model.TaskStatusDone:
			task.Status = model.TaskStatus(*req.Status)
		default:
			fields["status"] = "must be todo, in_progress, or done"
		}
	}

	if req.Priority != nil {
		switch model.TaskPriority(*req.Priority) {
		case model.TaskPriorityLow, model.TaskPriorityMedium, model.TaskPriorityHigh:
			task.Priority = model.TaskPriority(*req.Priority)
		default:
			fields["priority"] = "must be low, medium, or high"
		}
	}

	if len(fields) > 0 {
		writeValidationError(w, fields)
		return
	}

	if req.AssigneeID != nil {
		if *req.AssigneeID == "" {
			task.AssigneeID = nil
		} else {
			parsed, err := uuid.Parse(*req.AssigneeID)
			if err != nil {
				writeValidationError(w, map[string]string{"assignee_id": "invalid uuid"})
				return
			}
			task.AssigneeID = &parsed
		}
	}

	if req.DueDate != nil {
		if *req.DueDate == "" {
			task.DueDate = nil
		} else {
			parsed, err := time.Parse("2006-01-02", *req.DueDate)
			if err != nil {
				writeValidationError(w, map[string]string{"due_date": "must be YYYY-MM-DD"})
				return
			}
			task.DueDate = &parsed
		}
	}

	if err := h.taskRepo.Update(r.Context(), task); err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	task, err := h.taskRepo.GetByID(r.Context(), taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	userID := middleware.GetUserID(r.Context())

	project, err := h.projectRepo.GetByID(r.Context(), task.ProjectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if task.CreatorID != userID && project.OwnerID != userID {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.taskRepo.Delete(r.Context(), taskID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
