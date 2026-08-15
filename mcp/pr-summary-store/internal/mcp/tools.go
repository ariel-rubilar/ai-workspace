package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	mcpgo "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/arubilar/ai-workspace/mcp/pr-summary-store/internal/store"
)

const (
	toolSave   = "save_pr_summary"
	toolUpdate = "update_pr_summary"
	toolRead   = "read_pr_summary"
	toolList   = "list_pr_summaries"
	toolPath   = "resolve_pr_summary_path"
)

// Register registers the PR summary tools and their handlers on the server.
func Register(srv *server.MCPServer, st *store.Store) {
	srv.AddTool(mcpgo.NewTool(toolSave,
		mcpgo.WithDescription("Saves a PR summary markdown file into the local store (creates or overwrites). Path is relative to the store root."),
		mcpgo.WithString("path",
			mcpgo.Description("Relative file path, e.g. feature-hu-123.md"),
			mcpgo.Required(),
		),
		mcpgo.WithString("content",
			mcpgo.Description("Full markdown content of the PR summary"),
			mcpgo.Required(),
		),
	), func(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
		return handleSave(ctx, req, st)
	})

	srv.AddTool(mcpgo.NewTool(toolUpdate,
		mcpgo.WithDescription("Updates a section of a saved PR summary. Sections are identified by '##' markdown headings. If the section does not exist it is appended at the end."),
		mcpgo.WithString("path",
			mcpgo.Description("Relative file path of the summary"),
			mcpgo.Required(),
		),
		mcpgo.WithString("section",
			mcpgo.Description("Section heading text without the leading '##', e.g. 'Objetivo del PR'"),
			mcpgo.Required(),
		),
		mcpgo.WithString("new_content",
			mcpgo.Description("New body content for the section"),
			mcpgo.Required(),
		),
		mcpgo.WithString("mode",
			mcpgo.Description("replace: overwrite the section body. append: add to the end of the section body."),
			mcpgo.DefaultString("replace"),
			mcpgo.Enum("replace", "append"),
		),
	), func(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
		return handleUpdate(ctx, req, st)
	})

	srv.AddTool(mcpgo.NewTool(toolRead,
		mcpgo.WithDescription("Reads a saved PR summary markdown file from the store."),
		mcpgo.WithString("path",
			mcpgo.Description("Relative file path of the summary"),
			mcpgo.Required(),
		),
	), func(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
		return handleRead(ctx, req, st)
	})

	srv.AddTool(mcpgo.NewTool(toolList,
		mcpgo.WithDescription("Lists the PR summary markdown files currently in the store."),
	), func(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
		return handleList(ctx, req, st)
	})

	srv.AddTool(mcpgo.NewTool(toolPath,
		mcpgo.WithDescription("Resolves a relative PR summary path to its absolute full path on disk. The file does not need to exist yet."),
		mcpgo.WithString("path",
			mcpgo.Description("Relative file path of the summary"),
			mcpgo.Required(),
		),
	), func(ctx context.Context, req mcpgo.CallToolRequest) (*mcpgo.CallToolResult, error) {
		return handleResolvePath(ctx, req, st)
	})
}

func handleSave(ctx context.Context, req mcpgo.CallToolRequest, st *store.Store) (*mcpgo.CallToolResult, error) {
	path := req.GetString("path", "")
	content := req.GetString("content", "")
	if err := st.Save(path, content); err != nil {
		return nil, err
	}
	return textResult(fmt.Sprintf("Saved %s", path)), nil
}

func handleUpdate(ctx context.Context, req mcpgo.CallToolRequest, st *store.Store) (*mcpgo.CallToolResult, error) {
	path := req.GetString("path", "")
	section := req.GetString("section", "")
	newContent := req.GetString("new_content", "")
	mode := req.GetString("mode", "replace")
	if mode != "replace" && mode != "append" {
		return nil, fmt.Errorf("mode must be 'replace' or 'append', got %q", mode)
	}
	if err := st.Update(path, section, newContent, mode); err != nil {
		return nil, err
	}
	return textResult(fmt.Sprintf("Updated section %q in %s (mode: %s)", section, path, mode)), nil
}

func handleRead(ctx context.Context, req mcpgo.CallToolRequest, st *store.Store) (*mcpgo.CallToolResult, error) {
	path := req.GetString("path", "")
	content, err := st.Read(path)
	if err != nil {
		return nil, err
	}
	return textResult(content), nil
}

func handleList(ctx context.Context, req mcpgo.CallToolRequest, st *store.Store) (*mcpgo.CallToolResult, error) {
	files, err := st.List()
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return textResult("No PR summaries in the store yet."), nil
	}
	payload, err := json.MarshalIndent(files, "", "  ")
	if err != nil {
		return nil, err
	}
	return textResult(string(payload)), nil
}

func handleResolvePath(ctx context.Context, req mcpgo.CallToolRequest, st *store.Store) (*mcpgo.CallToolResult, error) {
	path := req.GetString("path", "")
	full, err := st.Path(path)
	if err != nil {
		return nil, err
	}
	return textResult(full), nil
}

func textResult(text string) *mcpgo.CallToolResult {
	return &mcpgo.CallToolResult{
		Content: []mcpgo.Content{
			mcpgo.TextContent{Type: "text", Text: text},
		},
	}
}
