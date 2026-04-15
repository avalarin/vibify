package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/avalarin/vibify/internal/middleware"
	"github.com/avalarin/vibify/internal/model"
	"github.com/avalarin/vibify/internal/repository"
)

// DataTablesHandler serves the admin API for managing user-owned dynamic tables.
type DataTablesHandler struct {
	repo *repository.DataTablesRepo
}

func NewDataTablesHandler(repo *repository.DataTablesRepo) *DataTablesHandler {
	return &DataTablesHandler{repo: repo}
}

// columnInfoResponse is the JSON shape for a column in API responses.
type columnInfoResponse struct {
	Name     string `json:"name"`
	DataType string `json:"type"`
	Nullable bool   `json:"nullable"`
}

// tableResponse is the JSON shape for a data table in API responses.
type tableResponse struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	TableName   string               `json:"table_name"`
	RowLimit    int                  `json:"row_limit"`
	CreatedAt   string               `json:"created_at"`
	Columns     []columnInfoResponse `json:"columns"`
}

func toTableResponse(t *model.DataTable, cols []model.ColumnInfo) tableResponse {
	colResp := make([]columnInfoResponse, 0, len(cols))
	for _, c := range cols {
		colResp = append(colResp, columnInfoResponse{
			Name:     c.Name,
			DataType: c.DataType,
			Nullable: c.Nullable,
		})
	}
	return tableResponse{
		ID:          t.ID.String(),
		Name:        t.Name,
		Description: t.Description,
		TableName:   t.TableName,
		RowLimit:    t.RowLimit,
		CreatedAt:   t.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		Columns:     colResp,
	}
}

// List returns all tables owned by the authenticated user, each including columns.
func (h *DataTablesHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	tables, err := h.repo.ListTables(r.Context(), userID)
	if err != nil {
		log.Printf("[data_tables] list error userID=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	resp := make([]tableResponse, 0, len(tables))
	for _, t := range tables {
		cols, err := h.repo.ListColumns(r.Context(), t.TableName)
		if err != nil {
			log.Printf("[data_tables] list columns error tableID=%s: %v", t.ID, err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		resp = append(resp, toTableResponse(t, cols))
	}
	writeJSON(w, http.StatusOK, resp)
}

// createTableBody is the expected request body for POST /api/admin/tables.
type createTableBody struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Columns     []columnDefInput `json:"columns"`
}

type columnDefInput struct {
	Name     string `json:"name"`
	DataType string `json:"type"`
}

// Create creates a new data table.
func (h *DataTablesHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	var body createTableBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	cols := make([]model.ColumnDef, 0, len(body.Columns))
	for _, c := range body.Columns {
		cols = append(cols, model.ColumnDef{Name: c.Name, DataType: c.DataType})
	}

	t, err := h.repo.CreateTable(r.Context(), userID, body.Name, body.Description, cols)
	if err != nil {
		log.Printf("[data_tables] create error userID=%s name=%q: %v", userID, body.Name, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	dbCols, err := h.repo.ListColumns(r.Context(), t.TableName)
	if err != nil {
		log.Printf("[data_tables] list columns after create error tableID=%s: %v", t.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	log.Printf("[data_tables] created tableID=%s name=%q userID=%s", t.ID, t.Name, userID)
	writeJSON(w, http.StatusCreated, toTableResponse(t, dbCols))
}

// Get returns a single table with its columns.
func (h *DataTablesHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	t, err := h.repo.GetTable(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "table not found")
			return
		}
		log.Printf("[data_tables] get error id=%s userID=%s: %v", id, userID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	cols, err := h.repo.ListColumns(r.Context(), t.TableName)
	if err != nil {
		log.Printf("[data_tables] list columns error tableID=%s: %v", t.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, toTableResponse(t, cols))
}

// updateTableBody is the request body for PUT /api/admin/tables/{id}.
type updateTableBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Update renames a table and/or updates its description.
func (h *DataTablesHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var body updateTableBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	t, err := h.repo.RenameTable(r.Context(), id, userID, body.Name, body.Description)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "table not found")
			return
		}
		log.Printf("[data_tables] rename error id=%s userID=%s: %v", id, userID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	cols, err := h.repo.ListColumns(r.Context(), t.TableName)
	if err != nil {
		log.Printf("[data_tables] list columns error tableID=%s: %v", t.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	log.Printf("[data_tables] renamed tableID=%s name=%q userID=%s", t.ID, t.Name, userID)
	writeJSON(w, http.StatusOK, toTableResponse(t, cols))
}

// Delete drops a table. Returns 409 if the table still contains rows.
func (h *DataTablesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.repo.DropTable(r.Context(), id, userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "table not found")
			return
		}
		if errors.Is(err, repository.ErrTableNotEmpty) {
			writeError(w, http.StatusConflict, "table is not empty")
			return
		}
		log.Printf("[data_tables] delete error id=%s userID=%s: %v", id, userID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	log.Printf("[data_tables] deleted tableID=%s userID=%s", id, userID)
	w.WriteHeader(http.StatusNoContent)
}

// addColumnBody is the request body for POST /api/admin/tables/{id}/columns.
type addColumnBody struct {
	Name     string `json:"name"`
	DataType string `json:"type"`
}

// AddColumn adds a column to a table.
func (h *DataTablesHandler) AddColumn(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var body addColumnBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if body.DataType == "" {
		writeError(w, http.StatusBadRequest, "type is required")
		return
	}

	col := model.ColumnDef{Name: body.Name, DataType: body.DataType}
	if err := h.repo.AddColumn(r.Context(), id, userID, col); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "table not found")
			return
		}
		log.Printf("[data_tables] add column error tableID=%s col=%q userID=%s: %v", id, body.Name, userID, err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	log.Printf("[data_tables] added column %q tableID=%s userID=%s", body.Name, id, userID)
	w.WriteHeader(http.StatusNoContent)
}

// DropColumn removes a column from a table.
func (h *DataTablesHandler) DropColumn(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	colName := chi.URLParam(r, "colName")
	if err := h.repo.DropColumn(r.Context(), id, userID, colName); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "table not found")
			return
		}
		log.Printf("[data_tables] drop column error tableID=%s col=%q userID=%s: %v", id, colName, userID, err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	log.Printf("[data_tables] dropped column %q tableID=%s userID=%s", colName, id, userID)
	w.WriteHeader(http.StatusNoContent)
}

// renameColumnBody is the request body for PUT /api/admin/tables/{id}/columns/{colName}.
type renameColumnBody struct {
	Name string `json:"name"`
}

// RenameColumn renames a column in a table.
func (h *DataTablesHandler) RenameColumn(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	oldName := chi.URLParam(r, "colName")

	var body renameColumnBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	if err := h.repo.RenameColumn(r.Context(), id, userID, oldName, body.Name); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "table not found")
			return
		}
		log.Printf("[data_tables] rename column error tableID=%s old=%q new=%q userID=%s: %v", id, oldName, body.Name, userID, err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	log.Printf("[data_tables] renamed column %q -> %q tableID=%s userID=%s", oldName, body.Name, id, userID)
	w.WriteHeader(http.StatusNoContent)
}
