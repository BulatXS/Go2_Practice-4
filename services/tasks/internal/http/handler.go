package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"singularity.com/pr4/services/tasks/internal/client/authgrpc"
	"singularity.com/pr4/services/tasks/internal/service"
	sharedlogger "singularity.com/pr4/shared/logger"
	"singularity.com/pr4/shared/middleware"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	svc        *service.TaskService
	authClient *authgrpc.Client
	log        *logrus.Entry
}

func NewHandler(svc *service.TaskService, authClient *authgrpc.Client, log *logrus.Logger) *Handler {
	return &Handler{
		svc:        svc,
		authClient: authClient,
		log:        sharedlogger.WithService(log, "tasks"),
	}
}

func (h *Handler) authorize(w http.ResponseWriter, r *http.Request) bool {
	token := r.Header.Get("Authorization")
	requestID := middleware.GetRequestID(r.Context())

	resp, err := h.authClient.Verify(r.Context(), token, requestID)
	if err != nil {
		st, ok := status.FromError(err)
		if !ok {
			h.log.WithFields(logrus.Fields{
				"request_id": requestID,
				"component":  "handler",
				"error":      err.Error(),
			}).Error("authorization service error")

			http.Error(w, "authorization service error", http.StatusBadGateway)
			return false
		}

		switch st.Code() {
		case codes.Unauthenticated:
			h.log.WithFields(logrus.Fields{
				"request_id": requestID,
				"component":  "handler",
				"error":      st.Message(),
			}).Warn("unauthorized request")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return false
		case codes.DeadlineExceeded:
			h.log.WithFields(logrus.Fields{
				"request_id": requestID,
				"component":  "auth_client",
				"error":      st.Message(),
			}).Error("authorization service timeout")
			http.Error(w, "authorization service timeout", http.StatusServiceUnavailable)
			return false
		case codes.Unavailable:
			h.log.WithFields(logrus.Fields{
				"request_id": requestID,
				"component":  "auth_client",
				"error":      st.Message(),
			}).Error("authorization service unavailable")
			http.Error(w, "authorization service unavailable", http.StatusBadGateway)
			return false
		case codes.Internal:
			h.log.WithFields(logrus.Fields{
				"request_id": requestID,
				"component":  "auth_client",
				"error":      st.Message(),
			}).Error("authorization internal error")
			http.Error(w, "authorization internal error", http.StatusInternalServerError)
			return false
		default:
			h.log.WithFields(logrus.Fields{
				"request_id": requestID,
				"component":  "auth_client",
				"error":      st.Message(),
			}).Error("authorization service error")
			http.Error(w, "authorization service error", http.StatusBadGateway)
			return false
		}
	}

	if !resp.GetValid() {
		h.log.WithFields(logrus.Fields{
			"request_id": requestID,
			"component":  "handler",
		}).Warn("unauthorized request")
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return false
	}

	return true
}

func (h *Handler) Tasks(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.GetAll(w, r)
	case http.MethodPost:
		h.CreateTask(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) TaskByID(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.GetByID(w, r)
	case http.MethodPatch:
		h.UpdateTask(w, r)
	case http.MethodDelete:
		h.DeleteTask(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		DueDate     string `json:"due_date"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.WithFields(logrus.Fields{
			"request_id": middleware.GetRequestID(r.Context()),
			"component":  "handler",
			"error":      err.Error(),
		}).Warn("invalid request body")
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Title) == "" {
		h.log.WithFields(logrus.Fields{
			"request_id": middleware.GetRequestID(r.Context()),
			"component":  "handler",
			"error":      "title is required",
		}).Warn("validation failed")
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	task := h.svc.Create(req.Title, req.Description, req.DueDate)
	writeJSON(w, http.StatusCreated, task)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.svc.GetAll())
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/tasks/")

	task, ok := h.svc.GetByID(id)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/tasks/")

	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		DueDate     *string `json:"due_date"`
		Done        *bool   `json:"done"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.WithFields(logrus.Fields{
			"request_id": middleware.GetRequestID(r.Context()),
			"component":  "handler",
			"error":      err.Error(),
		}).Warn("invalid request body")
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	task, ok := h.svc.Update(id, req.Title, req.Description, req.DueDate, req.Done)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/tasks/")

	if ok := h.svc.Delete(id); !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
