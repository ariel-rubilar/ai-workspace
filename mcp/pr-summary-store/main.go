package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/mark3labs/mcp-go/server"

	"github.com/arubilar/ai-workspace/mcp/pr-summary-store/internal/mcp"
	"github.com/arubilar/ai-workspace/mcp/pr-summary-store/internal/store"
)

const envStoreDir = "PR_SUMMARY_DIR"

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

	srv := server.NewMCPServer(
		"pr-summary-store",
		"1.0.0",
		server.WithToolCapabilities(true),
	)
	mcp.Register(srv, store.New(abs))

	if err := server.ServeStdio(srv); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
