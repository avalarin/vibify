package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/avalarin/vibify/internal/middleware"
	"github.com/avalarin/vibify/internal/model"
	"github.com/avalarin/vibify/internal/repository"
)

var allowedHTTPMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true, "HEAD": true,
}

type APIsHandler struct {
	apiRepo *repository.APIRepo
}

func NewAPIsHandler(apiRepo *repository.APIRepo) *APIsHandler {
	return &APIsHandler{apiRepo: apiRepo}
}

type apiResponse struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Method      string            `json:"method"`
	URL         string            `json:"url"`
	Headers     map[string]string `json:"headers"`
	CreatedAt   string            `json:"created_at"`
}

func toAPIResponse(a *model.UserAPI) apiResponse {
	headers := a.Headers
	if headers == nil {
		headers = make(map[string]string)
	}
	return apiResponse{
		ID:          a.ID.String(),
		Name:        a.Name,
		Description: a.Description,
		Method:      a.Method,
		URL:         a.URL,
		Headers:     headers,
		CreatedAt:   a.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (h *APIsHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	apis, err := h.apiRepo.ListByUser(r.Context(), userID)
	if err != nil {
		log.Printf("[api] list error userID=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	log.Printf("[api] list userID=%s count=%d", userID, len(apis))

	resp := make([]apiResponse, 0, len(apis))
	for _, a := range apis {
		resp = append(resp, toAPIResponse(a))
	}
	writeJSON(w, http.StatusOK, resp)
}

type apiRequestBody struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Method      string            `json:"method"`
	URL         string            `json:"url"`
	Headers     map[string]string `json:"headers"`
}

func validateAndNormaliseAPIBody(body *apiRequestBody) (int, string) {
	if body.Name == "" {
		return http.StatusBadRequest, "name is required"
	}
	if body.URL == "" {
		return http.StatusBadRequest, "url is required"
	}
	if body.Method == "" {
		body.Method = "GET"
	} else {
		body.Method = strings.ToUpper(body.Method)
	}
	if !allowedHTTPMethods[body.Method] {
		return http.StatusBadRequest, "invalid method"
	}
	if body.Headers == nil {
		body.Headers = make(map[string]string)
	}
	return 0, ""
}

func (h *APIsHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	var body apiRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if status, msg := validateAndNormaliseAPIBody(&body); status != 0 {
		writeError(w, status, msg)
		return
	}

	a, err := h.apiRepo.Create(r.Context(), userID, body.Name, body.Description, body.Method, body.URL, body.Headers)
	if err != nil {
		log.Printf("[api] create error userID=%s name=%q: %v", userID, body.Name, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	log.Printf("[api] created id=%s name=%q method=%s userID=%s", a.ID, a.Name, a.Method, userID)
	writeJSON(w, http.StatusCreated, toAPIResponse(a))
}

func (h *APIsHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var body apiRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if status, msg := validateAndNormaliseAPIBody(&body); status != 0 {
		writeError(w, status, msg)
		return
	}

	a, err := h.apiRepo.Update(r.Context(), id, userID, body.Name, body.Description, body.Method, body.URL, body.Headers)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Printf("[api] update not found id=%s userID=%s", id, userID)
			writeError(w, http.StatusNotFound, "api not found")
			return
		}
		log.Printf("[api] update error id=%s userID=%s: %v", id, userID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	log.Printf("[api] updated id=%s name=%q method=%s userID=%s", a.ID, a.Name, a.Method, userID)
	writeJSON(w, http.StatusOK, toAPIResponse(a))
}

func (h *APIsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.apiRepo.Delete(r.Context(), id, userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Printf("[api] delete not found id=%s userID=%s", id, userID)
			writeError(w, http.StatusNotFound, "api not found")
			return
		}
		log.Printf("[api] delete error id=%s userID=%s: %v", id, userID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	log.Printf("[api] deleted id=%s userID=%s", id, userID)
	w.WriteHeader(http.StatusNoContent)
}
