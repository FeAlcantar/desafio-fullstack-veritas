package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"desafio-fullstack-veritas/backend/models"
	"desafio-fullstack-veritas/backend/storage"
)

type TaskHandler struct {
	Store *storage.MemoryStore
}

func NewTaskHandler(store *storage.MemoryStore) *TaskHandler {
	return &TaskHandler{Store: store}
}

// GET /tasks e POST /tasks
func (h *TaskHandler) Tasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, h.Store.GetAll())

	case http.MethodPost:
		var task models.Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(task.Title) == "" {
			http.Error(w, "título é obrigatório", http.StatusBadRequest)
			return
		}
		task.Status = models.StatusAFazer
		task.CreatedAt = time.Now()
		created := h.Store.Create(task)
		writeJSON(w, http.StatusCreated, created)

	default:
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
	}
}

// PUT /tasks/{id}, DELETE /tasks/{id}, PATCH /tasks/{id}/status
func (h *TaskHandler) TaskByID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/tasks/")

	if strings.HasSuffix(path, "/status") {
		id := strings.TrimSuffix(path, "/status")
		h.updateStatus(w, r, id)
		return
	}

	id := path

	switch r.Method {
	case http.MethodPut:
		var task models.Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		updated, ok := h.Store.Update(id, task)
		if !ok {
			http.Error(w, "tarefa não encontrada", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, updated)

	case http.MethodDelete:
		if !h.Store.Delete(id) {
			http.Error(w, "tarefa não encontrada", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
	}
}

func (h *TaskHandler) updateStatus(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPatch {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		Status models.Status `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "corpo inválido", http.StatusBadRequest)
		return
	}

	updated, ok := h.Store.UpdateStatus(id, body.Status)
	if !ok {
		http.Error(w, "tarefa não encontrada", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}