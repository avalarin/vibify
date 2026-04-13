package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/avalarin/vibify/internal/repository"
)

type ToolSet struct {
	projectRepo *repository.ProjectRepo
	fileRepo    *repository.FileRepo
	baseURL     string
}

func NewToolSet(projectRepo *repository.ProjectRepo, fileRepo *repository.FileRepo, baseURL string) *ToolSet {
	return &ToolSet{
		projectRepo: projectRepo,
		fileRepo:    fileRepo,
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
