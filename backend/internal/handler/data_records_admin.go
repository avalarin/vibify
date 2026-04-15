package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/avalarin/vibify/internal/middleware"
	"github.com/avalarin/vibify/internal/model"
	"github.com/avalarin/vibify/internal/repository"
)

// DataRecordsAdminHandler serves the admin API for CRUD operations on dynamic table records.
// Authentication is via session cookie (UserIDFromContext).
type DataRecordsAdminHandler struct {
	dataTablesRepo  *repository.DataTablesRepo
	dataRecordsRepo *repository.DataRecordsRepo
}

func NewDataRecordsAdminHandler(
	dataTablesRepo *repository.DataTablesRepo,
	dataRecordsRepo *repository.DataRecordsRepo,
) *DataRecordsAdminHandler {
	return &DataRecordsAdminHandler{
		dataTablesRepo:  dataTablesRepo,
		dataRecordsRepo: dataRecordsRepo,
	}
}

// resolveAdminTable validates session ownership and returns the DataTable for the {id} URL param.
func (h *DataRecordsAdminHandler) resolveAdminTable(r *http.Request) (*model.DataTable, int, string) {
	userID := middleware.UserIDFromContext(r.Context())

	tableID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return nil, http.StatusBadRequest, "invalid id"
	}

	t, err := h.dataTablesRepo.GetTable(r.Context(), tableID, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, http.StatusNotFound, "table not found"
		}
		log.Printf("[data_records_admin] get table error tableID=%s userID=%s: %v", tableID, userID, err)
		return nil, http.StatusInternalServerError, "internal error"
	}
	return t, 0, ""
}

// List returns records for a table owned by the authenticated user.
// Query params: limit (default 100, max 1000), offset (default 0).
func (h *DataRecordsAdminHandler) List(w http.ResponseWriter, r *http.Request) {
	t, status, msg := h.resolveAdminTable(r)
	if status != 0 {
		writeError(w, status, msg)
		return
	}

	limit := 100
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	opts := repository.ListRowsOptions{
		Limit:  limit,
		Offset: offset,
	}

	rows, err := h.dataRecordsRepo.ListRows(r.Context(), t.TableName, opts)
	if err != nil {
		log.Printf("[data_records_admin] list error tableID=%s: %v", t.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	if rows == nil {
		rows = []map[string]any{}
	}
	writeJSON(w, http.StatusOK, rows)
}

// Insert creates a new record in the table.
// Request body: {"data": {"col": val, ...}}
// Response: 201 {"id": N}
func (h *DataRecordsAdminHandler) Insert(w http.ResponseWriter, r *http.Request) {
	t, status, msg := h.resolveAdminTable(r)
	if status != 0 {
		writeError(w, status, msg)
		return
	}

	var body struct {
		Data map[string]any `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Data == nil {
		body.Data = map[string]any{}
	}

	id, err := h.dataRecordsRepo.InsertRow(r.Context(), t.TableName, body.Data)
	if err != nil {
		log.Printf("[data_records_admin] insert error tableID=%s: %v", t.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// Update modifies columns in an existing record.
// Request body: {"data": {"col": val, ...}}
// Response: 204
func (h *DataRecordsAdminHandler) Update(w http.ResponseWriter, r *http.Request) {
	t, status, msg := h.resolveAdminTable(r)
	if status != 0 {
		writeError(w, status, msg)
		return
	}

	rowID, err := strconv.ParseInt(chi.URLParam(r, "rowId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rowId")
		return
	}

	var body struct {
		Data map[string]any `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(body.Data) == 0 {
		writeError(w, http.StatusBadRequest, "data is required")
		return
	}

	if err := h.dataRecordsRepo.UpdateRow(r.Context(), t.TableName, rowID, body.Data); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "record not found")
			return
		}
		log.Printf("[data_records_admin] update error tableID=%s rowID=%d: %v", t.ID, rowID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteOne removes a single record by row ID.
// Response: 204
func (h *DataRecordsAdminHandler) DeleteOne(w http.ResponseWriter, r *http.Request) {
	t, status, msg := h.resolveAdminTable(r)
	if status != 0 {
		writeError(w, status, msg)
		return
	}

	rowID, err := strconv.ParseInt(chi.URLParam(r, "rowId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rowId")
		return
	}

	if err := h.dataRecordsRepo.DeleteRow(r.Context(), t.TableName, rowID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "record not found")
			return
		}
		log.Printf("[data_records_admin] delete error tableID=%s rowID=%d: %v", t.ID, rowID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// BulkDelete removes multiple records by their ids.
// Request body: {"ids": [1, 2, 3]}
// Response: 204
func (h *DataRecordsAdminHandler) BulkDelete(w http.ResponseWriter, r *http.Request) {
	t, status, msg := h.resolveAdminTable(r)
	if status != 0 {
		writeError(w, status, msg)
		return
	}

	var body struct {
		IDs []int64 `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(body.IDs) == 0 {
		writeError(w, http.StatusBadRequest, "ids is required")
		return
	}

	if err := h.dataRecordsRepo.BulkDeleteRows(r.Context(), t.TableName, body.IDs); err != nil {
		log.Printf("[data_records_admin] bulk delete error tableID=%s: %v", t.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
