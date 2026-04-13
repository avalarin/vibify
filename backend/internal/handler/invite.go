package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/avalarin/vibify/internal/middleware"
	"github.com/avalarin/vibify/internal/service"
)

// InviteHandler handles invite-based registration flows.
type InviteHandler struct {
	inviteSvc     *service.InviteService
	sessionStore  *middleware.Store
	secureCookies bool
	publicBaseURL string
}

// NewInviteHandler creates a new InviteHandler.
func NewInviteHandler(inviteSvc *service.InviteService, sessionStore *middleware.Store, secureCookies bool, publicBaseURL string) *InviteHandler {
	return &InviteHandler{
		inviteSvc:     inviteSvc,
		sessionStore:  sessionStore,
		secureCookies: secureCookies,
		publicBaseURL: publicBaseURL,
	}
}

// ValidateInvite handles GET /api/invite/{token}.
// Returns 200 if the invite is valid and unused, 404 otherwise.
func (h *InviteHandler) ValidateInvite(w http.ResponseWriter, r *http.Request) {
	token, err := uuid.Parse(chi.URLParam(r, "token"))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid token"})
		return
	}

	if err := h.inviteSvc.ValidateToken(r.Context(), token); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invite not found or already used"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

type inviteCodeRequest struct {
	Email string `json:"email"`
}

// RequestInviteCode handles POST /api/invite/{token}/code.
func (h *InviteHandler) RequestInviteCode(w http.ResponseWriter, r *http.Request) {
	token, err := uuid.Parse(chi.URLParam(r, "token"))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid token"})
		return
	}

	var req inviteCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
		return
	}

	if err := h.inviteSvc.RequestRegisterCode(r.Context(), token, req.Email); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

type inviteVerifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// VerifyInviteCode handles POST /api/invite/{token}/verify.
func (h *InviteHandler) VerifyInviteCode(w http.ResponseWriter, r *http.Request) {
	token, err := uuid.Parse(chi.URLParam(r, "token"))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid token"})
		return
	}

	var req inviteVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
		return
	}

	user, err := h.inviteSvc.VerifyAndRegister(r.Context(), token, req.Email, req.Code)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	sessionToken := h.sessionStore.Create(user.ID)
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    sessionToken,
		HttpOnly: true,
		Secure:   h.secureCookies,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
	})

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

// CreateInvite handles POST /api/admin/invites (requires auth).
func (h *InviteHandler) CreateInvite(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	inv, err := h.inviteSvc.Create(r.Context(), userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "internal error"})
		return
	}

	inviteURL := h.publicBaseURL + "/invite/" + inv.Token.String()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"token": inv.Token.String(),
		"url":   inviteURL,
	})
}
