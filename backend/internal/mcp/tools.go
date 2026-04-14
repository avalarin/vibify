package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/avalarin/vibify/internal/repository"
)

type ToolSet struct {
	projectRepo *repository.ProjectRepo
	fileRepo    *repository.FileRepo
	apiRepo     *repository.APIRepo
	baseURL     string
}

func NewToolSet(projectRepo *repository.ProjectRepo, fileRepo *repository.FileRepo, apiRepo *repository.APIRepo, baseURL string) *ToolSet {
	return &ToolSet{
		projectRepo: projectRepo,
		fileRepo:    fileRepo,
		apiRepo:     apiRepo,
		baseURL:     baseURL,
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
