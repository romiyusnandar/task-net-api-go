package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"tasknest/internal/middleware"
	"tasknest/internal/store"
)

type TaskHandler struct {
	Tasks *store.TaskStore
}

type taskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r)
	tasks, err := h.Tasks.ListByUser(userID)
	if err != nil {
		http.Error(w, "could not list tasks", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r)
	var req taskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}
	task, err := h.Tasks.Create(userID, req.Title, req.Description)
	if err != nil {
		http.Error(w, "could not create task", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

// loadOwnedTask fetches a task by ID and verifies it belongs to the
// authenticated user, writing an HTTP error and returning nil otherwise.
func (h *TaskHandler) loadOwnedTask(w http.ResponseWriter, r *http.Request) *taskCtx {
	userID, _ := middleware.UserID(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return nil
	}
	task, err := h.Tasks.GetByID(id)
	if errors.Is(err, store.ErrNotFound) {
		http.Error(w, "task not found", http.StatusNotFound)
		return nil
	}
	if err != nil {
		http.Error(w, "could not load task", http.StatusInternalServerError)
		return nil
	}
	if task.UserID != userID {
		http.Error(w, "task not found", http.StatusNotFound)
		return nil
	}
	return &taskCtx{ID: id, UserID: userID}
}

type taskCtx struct {
	ID     int64
	UserID int64
}

func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	tc := h.loadOwnedTask(w, r)
	if tc == nil {
		return
	}
	task, err := h.Tasks.GetByID(tc.ID)
	if err != nil {
		http.Error(w, "could not load task", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	tc := h.loadOwnedTask(w, r)
	if tc == nil {
		return
	}
	var req taskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}
	if req.Status == "" {
		req.Status = "open"
	}
	if err := h.Tasks.Update(tc.ID, req.Title, req.Description, req.Status); err != nil {
		http.Error(w, "could not update task", http.StatusInternalServerError)
		return
	}
	task, _ := h.Tasks.GetByID(tc.ID)
	writeJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tc := h.loadOwnedTask(w, r)
	if tc == nil {
		return
	}
	if err := h.Tasks.Delete(tc.ID); err != nil {
		http.Error(w, "could not delete task", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
