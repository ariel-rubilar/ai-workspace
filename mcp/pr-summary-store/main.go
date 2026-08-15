package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const (
	toolSave    = "save_pr_summary"
	toolUpdate  = "update_pr_summary"
	toolRead    = "read_pr_summary"
	toolList    = "list_pr_summaries"
	envStoreDir = "PR_SUMMARY_DIR"
)

func main() {
	root := os.Getenv(envStoreDir)
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("failed to resolve home dir: %v", err)
		}
		root = filepath.Join(home, "pr-summaries")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		log.Fatalf("failed to resolve store dir %q: %v", root, err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		log.Fatalf("failed to create store dir %q: %v", abs, err)
	}
	log.Printf("PR summary store root: %s", abs)

	store := &Store{root: abs}

	srv := server.NewMCPServer(
		"pr-summary-store",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	srv.AddTool(mcp.NewTool(toolSave,
		mcp.WithDescription("Saves a PR summary markdown file into the local store (creates or overwrites). Path is relative to the store root."),
		mcp.WithString("path",
			mcp.Description("Relative file path, e.g. feature-hu-123.md"),
			mcp.Required(),
		),
		mcp.WithString("content",
			mcp.Description("Full markdown content of the PR summary"),
			mcp.Required(),
		),
	), store.handleSave)

	srv.AddTool(mcp.NewTool(toolUpdate,
		mcp.WithDescription("Updates a section of a saved PR summary. Sections are identified by '##' markdown headings. If the section does not exist it is appended at the end."),
		mcp.WithString("path",
			mcp.Description("Relative file path of the summary"),
			mcp.Required(),
		),
		mcp.WithString("section",
			mcp.Description("Section heading text without the leading '##', e.g. 'Objetivo del PR'"),
			mcp.Required(),
		),
		mcp.WithString("new_content",
			mcp.Description("New body content for the section"),
			mcp.Required(),
		),
		mcp.WithString("mode",
			mcp.Description("replace: overwrite the section body. append: add to the end of the section body."),
			mcp.DefaultString("replace"),
			mcp.Enum("replace", "append"),
		),
	), store.handleUpdate)

	srv.AddTool(mcp.NewTool(toolRead,
		mcp.WithDescription("Reads a saved PR summary markdown file from the store."),
		mcp.WithString("path",
			mcp.Description("Relative file path of the summary"),
			mcp.Required(),
		),
	), store.handleRead)

	srv.AddTool(mcp.NewTool(toolList,
		mcp.WithDescription("Lists the PR summary markdown files currently in the store."),
	), store.handleList)

	if err := server.ServeStdio(srv); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

type Store struct {
	root string
}

func (s *Store) resolve(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path must not be empty")
	}
	if filepath.IsAbs(path) {
		return "", fmt.Errorf("path must be relative, got absolute path %q", path)
	}
	clean := filepath.Clean(path)
	full := filepath.Join(s.root, clean)
	rel, err := filepath.Rel(s.root, full)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes store root: %q", path)
	}
	if filepath.Ext(clean) != ".md" {
		return "", fmt.Errorf("path must point to a .md file: %q", path)
	}
	return full, nil
}

func (s *Store) save(path, content string) error {
	full, err := s.resolve(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, []byte(content), 0o644)
}

func (s *Store) read(path string) (string, error) {
	full, err := s.resolve(path)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *Store) list() ([]string, error) {
	var files []string
	err := filepath.WalkDir(s.root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(d.Name(), ".md") {
			rel, err := filepath.Rel(s.root, path)
			if err != nil {
				return err
			}
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func (s *Store) update(path, section, newContent, mode string) error {
	full, err := s.resolve(path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return err
	}
	updated, changed := updateSection(string(data), section, newContent, mode)
	if err := os.WriteFile(full, []byte(updated), 0o644); err != nil {
		return err
	}
	if !changed {
		return fmt.Errorf("section %q not found; appended it at the end", section)
	}
	return nil
}

const headingPrefix = "## "

func updateSection(content, section, newContent, mode string) (string, bool) {
	target := headingPrefix + strings.TrimSpace(section)
	lines := strings.Split(content, "\n")
	startIdx := -1
	for i, line := range lines {
		if line == target {
			startIdx = i
			break
		}
	}

	// Section not found: append it at the end.
	if startIdx == -1 {
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += "\n" + target + "\n" + newContent + "\n"
		return content, false
	}

	// Find end of section body: next line starting with "## ".
	endIdx := len(lines)
	for i := startIdx + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], headingPrefix) {
			endIdx = i
			break
		}
	}

	var body []string
	for _, l := range lines[startIdx+1 : endIdx] {
		if strings.TrimSpace(l) != "" {
			body = append(body, l)
		}
	}

	var newBody string
	switch mode {
	case "append":
		if len(body) > 0 {
			newBody = strings.Join(body, "\n") + "\n" + strings.Trim(newContent, "\n")
		} else {
			newBody = strings.Trim(newContent, "\n")
		}
	default:
		newBody = strings.Trim(newContent, "\n")
	}

	out := append([]string{}, lines[:startIdx]...)
	out = append(out, target)
	out = append(out, newBody)
	if endIdx < len(lines) && strings.HasPrefix(lines[endIdx], headingPrefix) {
		out = append(out, "")
	}
	out = append(out, lines[endIdx:]...)
	return strings.Join(out, "\n"), true
}

func (s *Store) handleSave(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path := req.GetString("path", "")
	content := req.GetString("content", "")
	if err := s.save(path, content); err != nil {
		return nil, err
	}
	return textResult(fmt.Sprintf("Saved %s", path)), nil
}

func (s *Store) handleUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path := req.GetString("path", "")
	section := req.GetString("section", "")
	newContent := req.GetString("new_content", "")
	mode := req.GetString("mode", "replace")
	if mode != "replace" && mode != "append" {
		return nil, fmt.Errorf("mode must be 'replace' or 'append', got %q", mode)
	}
	if err := s.update(path, section, newContent, mode); err != nil {
		return nil, err
	}
	return textResult(fmt.Sprintf("Updated section %q in %s (mode: %s)", section, path, mode)), nil
}

func (s *Store) handleRead(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path := req.GetString("path", "")
	content, err := s.read(path)
	if err != nil {
		return nil, err
	}
	return textResult(content), nil
}

func (s *Store) handleList(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	files, err := s.list()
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

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{Type: "text", Text: text},
		},
	}
}
