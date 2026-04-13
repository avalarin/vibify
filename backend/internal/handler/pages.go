package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/avalarin/vibify/internal/repository"
)

type PagesHandler struct {
	projectRepo *repository.ProjectRepo
	fileRepo    *repository.FileRepo
}

func NewPagesHandler(projectRepo *repository.ProjectRepo, fileRepo *repository.FileRepo) *PagesHandler {
	return &PagesHandler{
		projectRepo: projectRepo,
		fileRepo:    fileRepo,
	}
}

func (h *PagesHandler) ServeRoot(w http.ResponseWriter, r *http.Request) {
	h.serveFile(w, r, chi.URLParam(r, "publicID"), "index.html")
}

func (h *PagesHandler) ServeFile(w http.ResponseWriter, r *http.Request) {
	h.serveFile(w, r, chi.URLParam(r, "publicID"), chi.URLParam(r, "filename"))
}

func (h *PagesHandler) serveFile(w http.ResponseWriter, r *http.Request, publicIDStr, filename string) {
	publicID, err := uuid.Parse(publicIDStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	project, err := h.projectRepo.FindByPublicID(r.Context(), publicID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	file, err := h.fileRepo.FindByProjectAndFilename(r.Context(), project.ID, filename)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Sandbox the page: strips same-origin relationship so user-provided HTML
	// cannot access session cookies or call the admin API.
	// sandbox strips the same-origin relationship so user-controlled scripts
	// cannot access admin session cookies or call the admin API.
	// allow-scripts lets the page's JS run; allow-forms allows form submissions.
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-forms allow-popups")
	w.Header().Set("Content-Type", file.ContentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(file.Content)
}
