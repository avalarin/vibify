package handler

import (
	"encoding/json"
	"net/http"
)

type OpenAPIHandler struct {
	baseURL string
}

func NewOpenAPIHandler(baseURL string) *OpenAPIHandler {
	return &OpenAPIHandler{baseURL: baseURL}
}

func (h *OpenAPIHandler) Spec(w http.ResponseWriter, r *http.Request) {
	spec := buildOpenAPISpec(h.baseURL)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	_ = json.NewEncoder(w).Encode(spec)
}

func buildOpenAPISpec(baseURL string) map[string]any {
	projectIDParam := map[string]any{
		"name":        "projectId",
		"in":          "query",
		"required":    true,
		"description": "Project public UUID. Use window.VIBIFY_PROJECT_ID (auto-injected by Vibify into every published page).",
		"schema":      map[string]any{"type": "string", "format": "uuid"},
	}
	tableIDParam := map[string]any{
		"name":     "tableId",
		"in":       "path",
		"required": true,
		"schema":   map[string]any{"type": "string", "format": "uuid"},
	}
	rowIDParam := map[string]any{
		"name":     "rowId",
		"in":       "path",
		"required": true,
		"schema":   map[string]any{"type": "string", "format": "uuid"},
	}
	recordSchema := map[string]any{
		"type":                 "object",
		"additionalProperties": true,
		"description":          "Dynamic record — keys are your table's column names.",
	}
	projectIDBody := map[string]any{
		"type":        "string",
		"format":      "uuid",
		"description": "Use window.VIBIFY_PROJECT_ID",
	}

	return map[string]any{
		"openapi": "3.0.0",
		"info": map[string]any{
			"title": "Vibify Page API",
			"description": "REST API for use from published Vibify static pages. " +
				"All endpoints require the project's public UUID (`projectId`). " +
				"It is automatically injected as `window.VIBIFY_PROJECT_ID` into every published page.",
			"version": "1.0.0",
		},
		"servers": []any{
			map[string]any{"url": baseURL, "description": "Vibify server"},
		},
		"paths": map[string]any{
			"/api/data/{tableId}/records": map[string]any{
				"get": map[string]any{
					"summary":     "List records",
					"description": "Returns records from the table. Append `column=value` query params for equality filters.",
					"parameters": []any{
						tableIDParam,
						projectIDParam,
						map[string]any{
							"name":        "limit",
							"in":          "query",
							"description": "Max records to return (default 100, max 1000)",
							"schema":      map[string]any{"type": "integer", "default": 100, "maximum": 1000},
						},
						map[string]any{
							"name":        "offset",
							"in":          "query",
							"description": "Records to skip (for pagination)",
							"schema":      map[string]any{"type": "integer", "default": 0},
						},
						map[string]any{
							"name":        "<column>",
							"in":          "query",
							"description": "Equality filter on any column, e.g. &status=active&user_id=123",
							"schema":      map[string]any{"type": "string"},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "Array of matching records",
							"content": map[string]any{
								"application/json": map[string]any{
									"schema": map[string]any{
										"type":  "array",
										"items": recordSchema,
									},
									"example": []any{
										map[string]any{"id": "uuid", "created_at": "2026-01-01T00:00:00Z", "name": "Alice"},
									},
								},
							},
						},
					},
				},
				"post": map[string]any{
					"summary": "Insert a record",
					"description": "Creates a new record. " +
						"Include `id` (UUID) in `data` to **upsert** — update the row if it exists, insert if it does not.",
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{
									"type":     "object",
									"required": []any{"projectId", "data"},
									"properties": map[string]any{
										"projectId": projectIDBody,
										"data": map[string]any{
											"type":                 "object",
											"additionalProperties": true,
											"description":          "Column values. Include 'id' (UUID) to upsert instead of insert.",
										},
									},
								},
								"example": map[string]any{
									"projectId": "window.VIBIFY_PROJECT_ID",
									"data":      map[string]any{"name": "Alice", "score": 42},
								},
							},
						},
					},
					"responses": map[string]any{
						"201": map[string]any{
							"description": "The created (or upserted) record",
							"content": map[string]any{
								"application/json": map[string]any{"schema": recordSchema},
							},
						},
						"429": map[string]any{"description": "Row limit reached for this user"},
					},
				},
			},
			"/api/data/{tableId}/records/{rowId}": map[string]any{
				"put": map[string]any{
					"summary":     "Update a record",
					"description": "Updates columns on an existing record. Only the fields present in `data` are changed.",
					"parameters":  []any{tableIDParam, rowIDParam},
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{
									"type":     "object",
									"required": []any{"projectId", "data"},
									"properties": map[string]any{
										"projectId": projectIDBody,
										"data": map[string]any{
											"type":                 "object",
											"additionalProperties": true,
											"description":          "Columns to update",
										},
									},
								},
							},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "The updated record",
							"content": map[string]any{
								"application/json": map[string]any{"schema": recordSchema},
							},
						},
						"404": map[string]any{"description": "Record not found"},
					},
				},
				"delete": map[string]any{
					"summary":    "Delete a record",
					"parameters": []any{tableIDParam, rowIDParam, projectIDParam},
					"responses": map[string]any{
						"204": map[string]any{"description": "Deleted"},
						"404": map[string]any{"description": "Record not found"},
					},
				},
			},
			"/api/proxy/call": map[string]any{
				"post": map[string]any{
					"summary": "Call a user-defined API",
					"description": "Proxies a request to a user-defined HTTP API. " +
						"Template parameters in the API URL/headers (e.g. `{city}`) are substituted from `params`.",
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{
									"type":     "object",
									"required": []any{"projectId", "apiId"},
									"properties": map[string]any{
										"projectId": projectIDBody,
										"apiId": map[string]any{
											"type":        "string",
											"format":      "uuid",
											"description": "API UUID from list_apis MCP tool",
										},
										"params": map[string]any{
											"type":                 "object",
											"additionalProperties": map[string]any{"type": "string"},
											"description":          "Template substitution values and extra query/body params",
										},
									},
								},
							},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{"description": "Upstream API response forwarded as-is"},
					},
				},
			},
		},
	}
}
