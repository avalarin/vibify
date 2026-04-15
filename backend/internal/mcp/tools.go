package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/avalarin/vibify/internal/model"
	"github.com/avalarin/vibify/internal/repository"
)

type ToolSet struct {
	projectRepo    *repository.ProjectRepo
	fileRepo       *repository.FileRepo
	apiRepo        *repository.APIRepo
	dataTablesRepo *repository.DataTablesRepo
	dataRecordsRepo *repository.DataRecordsRepo
	baseURL        string
}

func NewToolSet(projectRepo *repository.ProjectRepo, fileRepo *repository.FileRepo, apiRepo *repository.APIRepo, dataTablesRepo *repository.DataTablesRepo, dataRecordsRepo *repository.DataRecordsRepo, baseURL string) *ToolSet {
	return &ToolSet{
		projectRepo:     projectRepo,
		fileRepo:        fileRepo,
		apiRepo:         apiRepo,
		dataTablesRepo:  dataTablesRepo,
		dataRecordsRepo: dataRecordsRepo,
		baseURL:         baseURL,
	}
}

type ToolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

func (ts *ToolSet) ListTools() []ToolDefinition {
	publishSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"project_name": {"type": "string", "description": "Project name (e.g. 'my-blog')"},
			"html_content": {"type": "string", "description": "Full HTML content"},
			"filename": {"type": "string", "description": "Filename, default: index.html"}
		},
		"required": ["project_name", "html_content"]
	}`)

	listSchema := json.RawMessage(`{
		"type": "object",
		"properties": {}
	}`)

	listAPIsSchema := json.RawMessage(`{
		"type": "object",
		"properties": {}
	}`)

	updateAPISchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"id": {"type": "string", "description": "API ID (UUID)"},
			"name": {"type": "string"},
			"description": {"type": "string"},
			"method": {"type": "string"},
			"url": {"type": "string"},
			"headers": {"type": "object", "additionalProperties": {"type": "string"}}
		},
		"required": ["id", "name", "description", "method", "url", "headers"]
	}`)

	deleteAPISchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"id": {"type": "string"}
		},
		"required": ["id"]
	}`)

	getAPIDocsSchema := json.RawMessage(`{
		"type": "object",
		"properties": {}
	}`)

	listDataTablesSchema := json.RawMessage(`{
		"type": "object",
		"properties": {}
	}`)

	createDataTableSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"name": {"type": "string", "description": "Table name (unique per user)"},
			"description": {"type": "string"},
			"columns": {
				"type": "array",
				"items": {
					"type": "object",
					"properties": {
						"name": {"type": "string"},
						"type": {"type": "string", "enum": ["text","number","decimal","date"]}
					},
					"required": ["name","type"]
				}
			}
		},
		"required": ["name"]
	}`)

	renameDataTableSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"id": {"type": "string", "description": "Table UUID"},
			"name": {"type": "string"}
		},
		"required": ["id","name"]
	}`)

	deleteDataTableSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"id": {"type": "string", "description": "Table UUID"}
		},
		"required": ["id"]
	}`)

	addColumnSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"table_id": {"type": "string", "description": "Table UUID"},
			"name": {"type": "string"},
			"type": {"type": "string", "enum": ["text","number","decimal","date"]}
		},
		"required": ["table_id","name","type"]
	}`)

	removeColumnSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"table_id": {"type": "string", "description": "Table UUID"},
			"column_name": {"type": "string"}
		},
		"required": ["table_id","column_name"]
	}`)

	insertRecordSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"table_id": {"type": "string", "description": "Table UUID"},
			"data": {"type": "object", "description": "Column values to insert"}
		},
		"required": ["table_id","data"]
	}`)

	listRecordsSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"table_id": {"type": "string", "description": "Table UUID"},
			"filters": {"type": "object", "description": "Optional equality filters"},
			"limit": {"type": "integer", "default": 100},
			"offset": {"type": "integer", "default": 0}
		},
		"required": ["table_id"]
	}`)

	updateRecordSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"table_id": {"type": "string", "description": "Table UUID"},
			"id": {"type": "integer", "description": "Row integer ID"},
			"data": {"type": "object", "description": "Columns to update"}
		},
		"required": ["table_id","id","data"]
	}`)

	deleteRecordSchema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"table_id": {"type": "string", "description": "Table UUID"},
			"id": {"type": "integer", "description": "Row integer ID"}
		},
		"required": ["table_id","id"]
	}`)

	return []ToolDefinition{
		{
			Name:        "publish_page",
			Description: "Publish or update a static HTML page",
			InputSchema: publishSchema,
		},
		{
			Name:        "list_pages",
			Description: "List all published pages for the current user",
			InputSchema: listSchema,
		},
		{
			Name:        "list_apis",
			Description: "List all user-defined HTTP APIs",
			InputSchema: listAPIsSchema,
		},
		{
			Name:        "update_api",
			Description: "Update an existing user-defined HTTP API by ID",
			InputSchema: updateAPISchema,
		},
		{
			Name:        "delete_api",
			Description: "Delete a user-defined HTTP API by ID",
			InputSchema: deleteAPISchema,
		},
		{
			Name:        "get_api_docs",
			Description: "Get the full OpenAPI spec URL and a quick-reference for the Page API (data tables + proxy). Call this before writing fetch() calls in published pages.",
			InputSchema: getAPIDocsSchema,
		},
		{
			Name:        "list_data_tables",
			Description: "List all user-owned data tables with their columns and an example fetch call",
			InputSchema: listDataTablesSchema,
		},
		{
			Name:        "create_data_table",
			Description: "Create a new dynamic data table with optional initial columns",
			InputSchema: createDataTableSchema,
		},
		{
			Name:        "rename_data_table",
			Description: "Rename a data table",
			InputSchema: renameDataTableSchema,
		},
		{
			Name:        "delete_data_table",
			Description: "Delete a data table (only allowed when the table is empty)",
			InputSchema: deleteDataTableSchema,
		},
		{
			Name:        "add_data_table_column",
			Description: "Add a column to an existing data table",
			InputSchema: addColumnSchema,
		},
		{
			Name:        "remove_data_table_column",
			Description: "Remove a column from a data table",
			InputSchema: removeColumnSchema,
		},
		{
			Name:        "insert_data_record",
			Description: "Insert a record into a data table (include 'id' in data to upsert)",
			InputSchema: insertRecordSchema,
		},
		{
			Name:        "list_data_records",
			Description: "List records from a data table with optional filters and pagination",
			InputSchema: listRecordsSchema,
		},
		{
			Name:        "update_data_record",
			Description: "Update columns on an existing record in a data table",
			InputSchema: updateRecordSchema,
		},
		{
			Name:        "delete_data_record",
			Description: "Delete a record from a data table by its integer ID",
			InputSchema: deleteRecordSchema,
		},
	}
}

type toolResult struct {
	Content []contentItem `json:"content"`
}

type contentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func textResult(text string) toolResult {
	return toolResult{
		Content: []contentItem{{Type: "text", Text: text}},
	}
}

func (ts *ToolSet) CallTool(ctx context.Context, userID uuid.UUID, name string, args json.RawMessage) (any, error) {
	switch name {
	case "publish_page":
		return ts.publishPage(ctx, userID, args)
	case "list_pages":
		return ts.listPages(ctx, userID)
	case "list_apis":
		return ts.listAPIs(ctx, userID)
	case "update_api":
		return ts.updateAPI(ctx, userID, args)
	case "delete_api":
		return ts.deleteAPI(ctx, userID, args)
	case "get_api_docs":
		return ts.getAPIDocs(ctx, userID)
	case "list_data_tables":
		return ts.listDataTables(ctx, userID)
	case "create_data_table":
		return ts.createDataTable(ctx, userID, args)
	case "rename_data_table":
		return ts.renameDataTable(ctx, userID, args)
	case "delete_data_table":
		return ts.deleteDataTable(ctx, userID, args)
	case "add_data_table_column":
		return ts.addDataTableColumn(ctx, userID, args)
	case "remove_data_table_column":
		return ts.removeDataTableColumn(ctx, userID, args)
	case "insert_data_record":
		return ts.insertDataRecord(ctx, userID, args)
	case "list_data_records":
		return ts.listDataRecords(ctx, userID, args)
	case "update_data_record":
		return ts.updateDataRecord(ctx, userID, args)
	case "delete_data_record":
		return ts.deleteDataRecord(ctx, userID, args)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

func (ts *ToolSet) publishPage(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		ProjectName string `json:"project_name"`
		HTMLContent string `json:"html_content"`
		Filename    string `json:"filename"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	if params.Filename == "" {
		params.Filename = "index.html"
	}

	project, err := ts.projectRepo.Upsert(ctx, userID, params.ProjectName)
	if err != nil {
		return nil, fmt.Errorf("upsert project: %w", err)
	}

	contentType := detectContentType(params.Filename)

	_, err = ts.fileRepo.Upsert(ctx, project.ID, params.Filename, params.HTMLContent, contentType)
	if err != nil {
		return nil, fmt.Errorf("upsert file: %w", err)
	}

	url := fmt.Sprintf("%s/p/%s", ts.baseURL, project.PublicID.String())
	text := fmt.Sprintf("Published successfully!\nURL: %s\nProject: %s", url, params.ProjectName)
	return textResult(text), nil
}

func (ts *ToolSet) listPages(ctx context.Context, userID uuid.UUID) (any, error) {
	projects, err := ts.projectRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}

	if len(projects) == 0 {
		return textResult("No pages published yet."), nil
	}

	var sb strings.Builder
	sb.WriteString("Published pages:\n")
	for _, p := range projects {
		url := fmt.Sprintf("%s/p/%s", ts.baseURL, p.PublicID.String())
		fmt.Fprintf(&sb, "- %s: %s\n", p.Name, url)
	}
	return textResult(sb.String()), nil
}

func (ts *ToolSet) listAPIs(ctx context.Context, userID uuid.UUID) (any, error) {
	apis, err := ts.apiRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list apis: %w", err)
	}

	log.Printf("[mcp] list_apis userID=%s count=%d", userID, len(apis))

	if len(apis) == 0 {
		return textResult("No APIs defined yet."), nil
	}

	var sb strings.Builder
	sb.WriteString("Defined APIs:\n\n")
	for _, a := range apis {
		fmt.Fprintf(&sb, "ID: %s\nName: %s\nDescription: %s\n", a.ID.String(), a.Name, a.Description)

		// Collect all template params from URL and header values (deduplicated)
		paramSet := make(map[string]bool)
		for _, p := range extractTemplateParams(a.URL) {
			paramSet[p] = true
		}
		for _, v := range a.Headers {
			for _, p := range extractTemplateParams(v) {
				paramSet[p] = true
			}
		}

		paramsJSON := ""
		if len(paramSet) > 0 {
			var paramLines strings.Builder
			for p := range paramSet {
				fmt.Fprintf(&paramLines, "        %q: \"<value>\",\n", p)
			}
			paramsJSON = paramLines.String()
			// trim trailing comma+newline from last entry for cleanliness
		}

		exampleCall := fmt.Sprintf(`fetch('/api/proxy/call', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    projectId: window.VIBIFY_PROJECT_ID,
    apiId: %q,
    params: {
%s    }
  })
})`, a.ID.String(), paramsJSON)

		fmt.Fprintf(&sb, "ExampleCall (JS fetch from published page):\n  %s\n\n", strings.ReplaceAll(exampleCall, "\n", "\n  "))
	}
	return textResult(sb.String()), nil
}

func (ts *ToolSet) updateAPI(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		ID          string            `json:"id"`
		Name        string            `json:"name"`
		Description string            `json:"description"`
		Method      string            `json:"method"`
		URL         string            `json:"url"`
		Headers     map[string]string `json:"headers"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	id, err := uuid.Parse(params.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid api id: %w", err)
	}

	// Verify ownership
	existing, err := ts.apiRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("api not found: %w", err)
	}
	if existing.UserID != userID {
		return nil, fmt.Errorf("api not found")
	}

	if params.Headers == nil {
		params.Headers = make(map[string]string)
	}

	a, err := ts.apiRepo.Update(ctx, id, userID, params.Name, params.Description, params.Method, params.URL, params.Headers)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("api not found")
		}
		return nil, fmt.Errorf("update api: %w", err)
	}

	log.Printf("[mcp] update_api id=%s name=%q userID=%s", a.ID, a.Name, userID)
	return textResult(fmt.Sprintf("API updated successfully.\nID: %s\nName: %s", a.ID.String(), a.Name)), nil
}

func (ts *ToolSet) deleteAPI(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	id, err := uuid.Parse(params.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid api id: %w", err)
	}

	// Verify ownership
	existing, err := ts.apiRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("api not found: %w", err)
	}
	if existing.UserID != userID {
		return nil, fmt.Errorf("api not found")
	}

	if err := ts.apiRepo.Delete(ctx, id, userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("api not found")
		}
		return nil, fmt.Errorf("delete api: %w", err)
	}

	log.Printf("[mcp] delete_api id=%s name=%q userID=%s", existing.ID, existing.Name, userID)
	return textResult(fmt.Sprintf("API deleted successfully.\nID: %s\nName: %s", existing.ID.String(), existing.Name)), nil
}

var templateParamReMCP = regexp.MustCompile(`\{(\w+)\}`)

func extractTemplateParams(s string) []string {
	matches := templateParamReMCP.FindAllStringSubmatch(s, -1)
	result := make([]string, 0, len(matches))
	for _, m := range matches {
		if len(m) >= 2 {
			result = append(result, m[1])
		}
	}
	return result
}

// --- Data Tables tools ---

func (ts *ToolSet) getAPIDocs(ctx context.Context, userID uuid.UUID) (any, error) {
	tables, err := ts.dataTablesRepo.ListTables(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list tables: %w", err)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Full OpenAPI spec: %s/api/openapi.json\n\n", ts.baseURL)

	sb.WriteString("## Page API — quick reference\n\n")
	sb.WriteString("Auth: all endpoints require `projectId` = window.VIBIFY_PROJECT_ID\n")
	sb.WriteString("(Vibify injects this variable into every published page automatically)\n\n")

	sb.WriteString("### Data Table Records  /api/data/{tableId}/records\n")
	sb.WriteString("  READ   GET  ?projectId=...&limit=100&offset=0&col=value  — list rows (add col=value params for filters)\n")
	sb.WriteString("  INSERT POST {projectId, data:{col:val,...}}               — insert; add id to upsert\n")
	sb.WriteString("  UPDATE PUT  /{rowId}  {projectId, data:{col:val,...}}     — update row by id\n")
	sb.WriteString("  DELETE DELETE /{rowId}?projectId=...                      — delete row by id\n\n")

	sb.WriteString("### Proxy API  POST /api/proxy/call\n")
	sb.WriteString("  {projectId, apiId, params:{key:val,...}}\n\n")

	if len(tables) > 0 {
		sb.WriteString("### Your tables\n")
		for _, t := range tables {
			cols, _ := ts.dataTablesRepo.ListColumns(ctx, t.TableName)
			var colParts []string
			for _, c := range cols {
				colParts = append(colParts, c.Name+"("+c.DataType+")")
			}
			colStr := "(no columns)"
			if len(colParts) > 0 {
				colStr = strings.Join(colParts, ", ")
			}
			fmt.Fprintf(&sb, "  %s  id=%s  columns: %s\n", t.Name, t.ID.String(), colStr)
		}
	} else {
		sb.WriteString("### Your tables\n  (none yet — use create_data_table to create one)\n")
	}

	return textResult(sb.String()), nil
}

func (ts *ToolSet) listDataTables(ctx context.Context, userID uuid.UUID) (any, error) {
	tables, err := ts.dataTablesRepo.ListTables(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list data tables: %w", err)
	}

	log.Printf("[mcp] list_data_tables userID=%s count=%d", userID, len(tables))

	if len(tables) == 0 {
		return textResult("No data tables defined yet."), nil
	}

	var sb strings.Builder
	sb.WriteString("Data tables:\n\n")
	for _, t := range tables {
		cols, err := ts.dataTablesRepo.ListColumns(ctx, t.TableName)
		if err != nil {
			return nil, fmt.Errorf("list columns for table %s: %w", t.ID, err)
		}

		fmt.Fprintf(&sb, "ID: %s\nName: %s\nDescription: %s\nRow limit: %d\n", t.ID.String(), t.Name, t.Description, t.RowLimit)

		if len(cols) > 0 {
			sb.WriteString("Columns:\n")
			for _, c := range cols {
				nullable := "NOT NULL"
				if c.Nullable {
					nullable = "NULL"
				}
				fmt.Fprintf(&sb, "  - %s (%s, %s)\n", c.Name, c.DataType, nullable)
			}
		} else {
			sb.WriteString("Columns: (none)\n")
		}

		tableID := t.ID.String()
		// Build a column hint for the insert example
		var insertColHints strings.Builder
		for _, c := range cols {
			fmt.Fprintf(&insertColHints, "    %q: \"<value>\",\n", c.Name)
		}

		examples := fmt.Sprintf(
			`// READ — list records (add &col=value for equality filters)
fetch('/api/data/%s/records?projectId='+window.VIBIFY_PROJECT_ID+'&limit=100&offset=0')
  .then(r => r.json()).then(rows => console.log(rows))

// INSERT — create new record
fetch('/api/data/%s/records', {
  method: 'POST',
  headers: {'Content-Type':'application/json'},
  body: JSON.stringify({ projectId: window.VIBIFY_PROJECT_ID, data: {
%s  }})
}).then(r => r.json()).then(row => console.log(row))

// UPSERT — insert or update by id
fetch('/api/data/%s/records', {
  method: 'POST',
  headers: {'Content-Type':'application/json'},
  body: JSON.stringify({ projectId: window.VIBIFY_PROJECT_ID, data: { id: "<existing-uuid>",
%s  }})
}).then(r => r.json())

// UPDATE — update a specific record
fetch('/api/data/%s/records/<row-uuid>', {
  method: 'PUT',
  headers: {'Content-Type':'application/json'},
  body: JSON.stringify({ projectId: window.VIBIFY_PROJECT_ID, data: { col: "new_value" }})
}).then(r => r.json())

// DELETE — delete a specific record
fetch('/api/data/%s/records/<row-uuid>?projectId='+window.VIBIFY_PROJECT_ID, {
  method: 'DELETE'
})`,
			tableID,
			tableID, insertColHints.String(),
			tableID, insertColHints.String(),
			tableID,
			tableID,
		)
		fmt.Fprintf(&sb, "JS examples (from published page, window.VIBIFY_PROJECT_ID is auto-injected):\n  %s\n\n",
			strings.ReplaceAll(examples, "\n", "\n  "))
	}
	return textResult(sb.String()), nil
}

func (ts *ToolSet) createDataTable(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Columns     []struct {
			Name     string `json:"name"`
			DataType string `json:"type"`
		} `json:"columns"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if params.Name == "" {
		return nil, fmt.Errorf("name is required")
	}

	cols := make([]model.ColumnDef, 0, len(params.Columns))
	for _, c := range params.Columns {
		cols = append(cols, model.ColumnDef{Name: c.Name, DataType: c.DataType})
	}

	t, err := ts.dataTablesRepo.CreateTable(ctx, userID, params.Name, params.Description, cols)
	if err != nil {
		return nil, fmt.Errorf("create data table: %w", err)
	}

	log.Printf("[mcp] create_data_table id=%s name=%q userID=%s", t.ID, t.Name, userID)
	return textResult(fmt.Sprintf("Data table created.\nID: %s\nName: %s", t.ID.String(), t.Name)), nil
}

func (ts *ToolSet) renameDataTable(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	id, err := uuid.Parse(params.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid table id: %w", err)
	}

	t, err := ts.dataTablesRepo.RenameTable(ctx, id, userID, params.Name, params.Description)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("table not found")
		}
		return nil, fmt.Errorf("rename data table: %w", err)
	}

	log.Printf("[mcp] rename_data_table id=%s name=%q userID=%s", t.ID, t.Name, userID)
	return textResult(fmt.Sprintf("Data table renamed.\nID: %s\nName: %s", t.ID.String(), t.Name)), nil
}

func (ts *ToolSet) deleteDataTable(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	id, err := uuid.Parse(params.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid table id: %w", err)
	}

	if err := ts.dataTablesRepo.DropTable(ctx, id, userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("table not found")
		}
		if errors.Is(err, repository.ErrTableNotEmpty) {
			return nil, fmt.Errorf("table is not empty; delete all records first")
		}
		return nil, fmt.Errorf("delete data table: %w", err)
	}

	log.Printf("[mcp] delete_data_table id=%s userID=%s", id, userID)
	return textResult(fmt.Sprintf("Data table deleted.\nID: %s", id.String())), nil
}

func (ts *ToolSet) addDataTableColumn(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		TableID  string `json:"table_id"`
		Name     string `json:"name"`
		DataType string `json:"type"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	tableID, err := uuid.Parse(params.TableID)
	if err != nil {
		return nil, fmt.Errorf("invalid table_id: %w", err)
	}

	col := model.ColumnDef{Name: params.Name, DataType: params.DataType}
	if err := ts.dataTablesRepo.AddColumn(ctx, tableID, userID, col); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("table not found")
		}
		return nil, fmt.Errorf("add column: %w", err)
	}

	log.Printf("[mcp] add_data_table_column tableID=%s col=%q userID=%s", tableID, params.Name, userID)
	return textResult(fmt.Sprintf("Column %q added to table %s.", params.Name, params.TableID)), nil
}

func (ts *ToolSet) removeDataTableColumn(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		TableID    string `json:"table_id"`
		ColumnName string `json:"column_name"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	tableID, err := uuid.Parse(params.TableID)
	if err != nil {
		return nil, fmt.Errorf("invalid table_id: %w", err)
	}

	if err := ts.dataTablesRepo.DropColumn(ctx, tableID, userID, params.ColumnName); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("table not found")
		}
		return nil, fmt.Errorf("remove column: %w", err)
	}

	log.Printf("[mcp] remove_data_table_column tableID=%s col=%q userID=%s", tableID, params.ColumnName, userID)
	return textResult(fmt.Sprintf("Column %q removed from table %s.", params.ColumnName, params.TableID)), nil
}

func (ts *ToolSet) insertDataRecord(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		TableID string         `json:"table_id"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	tableID, err := uuid.Parse(params.TableID)
	if err != nil {
		return nil, fmt.Errorf("invalid table_id: %w", err)
	}

	t, err := ts.dataTablesRepo.GetTable(ctx, tableID, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("table not found")
		}
		return nil, fmt.Errorf("get table: %w", err)
	}

	if params.Data == nil {
		params.Data = map[string]any{}
	}

	// Enforce row limit for plain inserts.
	_, isUpsert := params.Data["id"]
	if !isUpsert {
		count, err := ts.dataRecordsRepo.CountRows(ctx, t.TableName)
		if err != nil {
			return nil, fmt.Errorf("count rows: %w", err)
		}
		if count >= int64(t.RowLimit) {
			return nil, fmt.Errorf("row limit (%d) reached", t.RowLimit)
		}
	}

	rowID, err := ts.dataRecordsRepo.InsertRow(ctx, t.TableName, params.Data)
	if err != nil {
		return nil, fmt.Errorf("insert record: %w", err)
	}

	log.Printf("[mcp] insert_data_record tableID=%s rowID=%d userID=%s", tableID, rowID, userID)
	return textResult(fmt.Sprintf("Record inserted.\nID: %d", rowID)), nil
}

func (ts *ToolSet) listDataRecords(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		TableID string         `json:"table_id"`
		Filters map[string]any `json:"filters"`
		Limit   int            `json:"limit"`
		Offset  int            `json:"offset"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	tableID, err := uuid.Parse(params.TableID)
	if err != nil {
		return nil, fmt.Errorf("invalid table_id: %w", err)
	}

	t, err := ts.dataTablesRepo.GetTable(ctx, tableID, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("table not found")
		}
		return nil, fmt.Errorf("get table: %w", err)
	}

	if params.Limit == 0 {
		params.Limit = 100
	}

	opts := repository.ListRowsOptions{
		Filters: params.Filters,
		Limit:   params.Limit,
		Offset:  params.Offset,
	}

	rows, err := ts.dataRecordsRepo.ListRows(ctx, t.TableName, opts)
	if err != nil {
		return nil, fmt.Errorf("list records: %w", err)
	}

	log.Printf("[mcp] list_data_records tableID=%s count=%d userID=%s", tableID, len(rows), userID)

	if len(rows) == 0 {
		return textResult("No records found."), nil
	}

	b, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal records: %w", err)
	}
	return textResult(string(b)), nil
}

// parseRecordID converts a JSON-decoded id value (float64 from JSON number, or string for UUID)
// to the appropriate Go type for the database (int64 or uuid.UUID).
func parseRecordID(raw any) (any, error) {
	switch v := raw.(type) {
	case float64:
		return int64(v), nil
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n, nil
		}
		if uid, err := uuid.Parse(v); err == nil {
			return uid, nil
		}
		return nil, fmt.Errorf("id must be an integer or UUID string")
	case nil:
		return nil, fmt.Errorf("id is required")
	default:
		return nil, fmt.Errorf("id must be an integer or string, got %T", raw)
	}
}

func (ts *ToolSet) updateDataRecord(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		TableID string         `json:"table_id"`
		RawID   any            `json:"id"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	tableID, err := uuid.Parse(params.TableID)
	if err != nil {
		return nil, fmt.Errorf("invalid table_id: %w", err)
	}

	rowID, err := parseRecordID(params.RawID)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	t, err := ts.dataTablesRepo.GetTable(ctx, tableID, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("table not found")
		}
		return nil, fmt.Errorf("get table: %w", err)
	}

	if err := ts.dataRecordsRepo.UpdateRow(ctx, t.TableName, rowID, params.Data); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("record not found")
		}
		return nil, fmt.Errorf("update record: %w", err)
	}

	log.Printf("[mcp] update_data_record tableID=%s rowID=%v userID=%s", tableID, rowID, userID)
	return textResult(fmt.Sprintf("Record updated.\nID: %v", rowID)), nil
}

func (ts *ToolSet) deleteDataRecord(ctx context.Context, userID uuid.UUID, args json.RawMessage) (any, error) {
	var params struct {
		TableID string `json:"table_id"`
		RawID   any    `json:"id"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	tableID, err := uuid.Parse(params.TableID)
	if err != nil {
		return nil, fmt.Errorf("invalid table_id: %w", err)
	}

	rowID, err := parseRecordID(params.RawID)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	t, err := ts.dataTablesRepo.GetTable(ctx, tableID, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("table not found")
		}
		return nil, fmt.Errorf("get table: %w", err)
	}

	if err := ts.dataRecordsRepo.DeleteRow(ctx, t.TableName, rowID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("record not found")
		}
		return nil, fmt.Errorf("delete record: %w", err)
	}

	log.Printf("[mcp] delete_data_record tableID=%s rowID=%v userID=%s", tableID, rowID, userID)
	return textResult(fmt.Sprintf("Record deleted.\nID: %v", rowID)), nil
}

func detectContentType(filename string) string {
	lower := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(lower, ".html") || strings.HasSuffix(lower, ".htm"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(lower, ".css"):
		return "text/css"
	case strings.HasSuffix(lower, ".js"):
		return "application/javascript"
	default:
		return "text/plain"
	}
}
