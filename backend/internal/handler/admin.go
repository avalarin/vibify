package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/avalarin/vibify/internal/middleware"
	"github.com/avalarin/vibify/internal/repository"
)

type AdminHandler struct {
	userRepo      *repository.UserRepo
	publicBaseURL string
}

func NewAdminHandler(userRepo *repository.UserRepo, publicBaseURL string) *AdminHandler {
	return &AdminHandler{
		userRepo:      userRepo,
		publicBaseURL: publicBaseURL,
	}
}

func (h *AdminHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	user, err := h.userRepo.FindByID(r.Context(), userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "internal error"})
		return
	}

	mcpURL := fmt.Sprintf("%s/mcp/%s/sse", h.publicBaseURL, user.MCPToken.String())
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"username": user.Username,
		"mcp_url":  mcpURL,
	})
}
