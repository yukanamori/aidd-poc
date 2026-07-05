// Package httpapi は REST API アダプタ。ユースケース(app)を HTTP に写像する。
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"kanban/internal/app"
	"kanban/internal/domain"
)

// TaskDTO はAPIのタスク表現(契約は frontend/src/api/types.ts と1:1)。
type TaskDTO struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func toDTO(t domain.Task) TaskDTO {
	return TaskDTO{
		ID:        t.ID,
		Title:     string(t.Title),
		Status:    string(t.Status),
		CreatedAt: t.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: t.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

// NewHandler はAPI全ルートを備えた http.Handler を返す。
func NewHandler(svc *app.TaskService) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /api/tasks", func(w http.ResponseWriter, r *http.Request) {
		tasks, err := svc.ListTasks(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		dtos := make([]TaskDTO, 0, len(tasks))
		for _, t := range tasks {
			dtos = append(dtos, toDTO(t))
		}
		writeJSON(w, http.StatusOK, map[string][]TaskDTO{"tasks": dtos})
	})

	mux.HandleFunc("POST /api/tasks", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "リクエストボディが不正です")
			return
		}
		task, err := svc.CreateTask(r.Context(), body.Title)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidTitle) {
				writeError(w, http.StatusBadRequest, "invalid_title", err.Error())
				return
			}
			writeError(w, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, toDTO(task))
	})

	mux.HandleFunc("POST /api/tasks/{id}/move", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			To string `json:"to"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "リクエストボディが不正です")
			return
		}
		to, err := domain.ParseStatus(body.To)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_status", err.Error())
			return
		}
		task, err := svc.MoveTask(r.Context(), r.PathValue("id"), to)
		if err != nil {
			switch {
			case errors.Is(err, app.ErrTaskNotFound):
				writeError(w, http.StatusNotFound, "not_found", err.Error())
			case errors.Is(err, domain.ErrInvalidTransition):
				writeError(w, http.StatusUnprocessableEntity, "invalid_transition", err.Error())
			case errors.Is(err, domain.ErrWIPLimitExceeded):
				writeError(w, http.StatusUnprocessableEntity, "wip_limit", err.Error())
			default:
				writeError(w, http.StatusInternalServerError, "internal", err.Error())
			}
			return
		}
		writeJSON(w, http.StatusOK, toDTO(task))
	})

	mux.HandleFunc("DELETE /api/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := svc.DeleteTask(r.Context(), r.PathValue("id")); err != nil {
			switch {
			case errors.Is(err, app.ErrTaskNotFound):
				writeError(w, http.StatusNotFound, "not_found", err.Error())
			default:
				writeError(w, http.StatusInternalServerError, "internal", err.Error())
			}
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}
