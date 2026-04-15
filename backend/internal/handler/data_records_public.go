package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/avalarin/vibify/internal/model"
	"github.com/avalarin/vibify/internal/repository"
)

// DataRecordsPublicHandler serves the public API for CRUD operations on dynamic table records.
// Authentication is via projectId (the project's public UUID), which is baked into published pages.
type DataRecordsPublicHandler struct {
	dataTablesRepo  *repository.DataTablesRepo
	dataRecordsRepo *repository.DataRecordsRepo
	projectRepo     *repository.ProjectRepo
}

func NewDataRecordsPublicHandler(
	dataTablesRepo *repository.DataTablesRepo,
	dataRecordsRepo *repository.DataRecordsRepo,
	projectRepo *repository.ProjectRepo,
) *DataRecordsPublicHandler {
	return &DataRecordsPublicHandler{
		dataTablesRepo:  dataTablesRepo,
		dataRecordsRepo: dataRecordsRepo,
		projectRepo:     projectRepo,
	}
}

// resolveTable validates projectId ownership and returns the DataTable for the given tableId URL param.
func (h *DataRecordsPublicHandler) resolveTable(r *http.Request, projectPublicIDStr string) (*model.DataTable, int, string) {
	tableIDStr := chi.URLParam(r, "tableId")
	tableID, err := uuid.Parse(tableIDStr)
	if err != nil {
		return nil, http.StatusBadRequest, "invalid tableId"
	}

	projectPublicID, err := uuid.Parse(projectPublicIDStr)
	if err != nil {
		return nil, http.StatusBadRequest, "invalid projectId"
	}

	project, err := h.projectRepo.FindByPublicID(r.Context(), projectPublicID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, http.StatusNotFound, "project not found"
		}
		log.Printf("[data_records] error looking up project projectId=%s: %v", projectPublicID, err)
		return nil, http.StatusInternalServerError, "internal error"
	}

	table, err := h.dataTablesRepo.GetTable(r.Context(), tableID, project.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, http.StatusNotFound, "table not found"
		}
		log.Printf("[data_records] error looking up table tableId=%s: %v", tableID, err)
		return nil, http.StatusInternalServerError, "internal error"
	}

	return table, 0, ""
}

// Insert inserts or upserts a record. projectId and data are in the JSON body.
// Row limit (10,000) is enforced on insert, not on upsert (when id is present in data).
func (h *DataRecordsPublicHandler) Insert(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ProjectID string         `json:"projectId"`
		Data      map[string]any `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.ProjectID == "" {
		writeError(w, http.StatusBadRequest, "projectId is required")
		return
	}

	table, status, msg := h.resolveTable(r, body.ProjectID)
	if status != 0 {
		writeError(w, status, msg)
		return
	}

	if body.Data == nil {
		body.Data = map[string]any{}
	}

	// Enforce row limit only for plain inserts (not upserts).
	_, isUpsert := body.Data["id"]
	if !isUpsert {
		count, err := h.dataRecordsRepo.CountRows(r.Context(), table.TableName)
		if err != nil {
			log.Printf("[data_records] count rows error tableID=%s: %v", table.ID, err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if count >= int64(table.RowLimit) {
			writeError(w, http.StatusConflict, "row limit reached")
			return
		}
	}

	id, err := h.dataRecordsRepo.InsertRow(r.Context(), table.TableName, body.Data)
	if err != nil {
		log.Printf("[data_records] insert error tableID=%s: %v", table.ID, err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// List returns records from a table. projectId is a required query parameter.
// Additional query params (except projectId, limit, offset) are treated as equality filters.
func (h *DataRecordsPublicHandler) List(w http.ResponseWriter, r *http.Request) {
	projectIDStr := r.URL.Query().Get("projectId")
	if projectIDStr == "" {
		writeError(w, http.StatusBadRequest, "projectId is required")
		return
	}

	table, status, msg := h.resolveTable(r, projectIDStr)
	if status != 0 {
		writeError(w, status, msg)
		return
	}

	limit := 100
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil && n > 0 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil && n >= 0 {
			offset = n
		}
	}

	// Build filters from remaining query params.
	filters := make(map[string]any)
	for key, vals := range r.URL.Query() {
		if key == "projectId" || key == "limit" || key == "offset" {
			continue
		}
		filters[key] = vals[0]
	}

	opts := repository.ListRowsOptions{
		Filters: filters,
		Limit:   limit,
		Offset:  offset,
	}

	rows, err := h.dataRecordsRepo.ListRows(r.Context(), table.TableName, opts)
	if err != nil {
		log.Printf("[data_records] list error tableID=%s: %v", table.ID, err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if rows == nil {
		rows = []map[string]any{}
	}
	writeJSON(w, http.StatusOK, rows)
}

// parseRowID parses a rowId URL param as int64 (BIGSERIAL tables) or uuid.UUID (legacy tables).
func parseRowID(s string) (any, error) {
	if id, err := strconv.ParseInt(s, 10, 64); err == nil {
		return id, nil
	}
	if uid, err := uuid.Parse(s); err == nil {
		return uid, nil
	}
	return nil, fmt.Errorf("invalid rowId")
}

// Update modifies columns in an existing record. projectId and data are in the JSON body.
func (h *DataRecordsPublicHandler) Update(w http.ResponseWriter, r *http.Request) {
	rowID, err := parseRowID(chi.URLParam(r, "rowId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rowId")
		return
	}

	var body struct {
		ProjectID string         `json:"projectId"`
		Data      map[string]any `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.ProjectID == "" {
		writeError(w, http.StatusBadRequest, "projectId is required")
		return
	}

	table, status, msg := h.resolveTable(r, body.ProjectID)
	if status != 0 {
		writeError(w, status, msg)
		return
	}

	if err := h.dataRecordsRepo.UpdateRow(r.Context(), table.TableName, rowID, body.Data); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "record not found")
			return
		}
		log.Printf("[data_records] update error tableID=%s rowID=%s: %v", table.ID, rowID, err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Delete removes a record. projectId is a query parameter.
func (h *DataRecordsPublicHandler) Delete(w http.ResponseWriter, r *http.Request) {
	rowID, err := parseRowID(chi.URLParam(r, "rowId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rowId")
		return
	}

	projectIDStr := r.URL.Query().Get("projectId")
	if projectIDStr == "" {
		writeError(w, http.StatusBadRequest, "projectId is required")
		return
	}

	table, status, msg := h.resolveTable(r, projectIDStr)
	if status != 0 {
		writeError(w, status, msg)
		return
	}

	if err := h.dataRecordsRepo.DeleteRow(r.Context(), table.TableName, rowID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "record not found")
			return
		}
		log.Printf("[data_records] delete error tableID=%s rowID=%s: %v", table.ID, rowID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
