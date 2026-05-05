package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var httpClient = &http.Client{
	Timeout: 15 * time.Second,
}

const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

func main() {
	log.SetOutput(os.Stderr)

	s := server.NewMCPServer("mcp-gofer", "0.1.0")

	s.AddTool(
		mcp.NewTool("searxng_web_search",
			mcp.WithDescription("Search the web using DuckDuckGo. Returns titles, URLs, and snippets."),
			mcp.WithString("query",
				mcp.Required(),
				mcp.Description("Search query"),
			),
			mcp.WithNumber("max_results",
				mcp.Description("Maximum results to return (default: 10)"),
			),
		),
		handleSearch,
	)

	s.AddTool(
		mcp.NewTool("web_url_read",
			mcp.WithDescription("Fetch and return the readable text content of a web page."),
			mcp.WithString("url",
				mcp.Required(),
				mcp.Description("URL to fetch"),
			),
		),
		handleFetch,
	)

	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func handleSearch(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query := mcp.ParseString(req, "query", "")
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("query is required")
	}

	maxResults := mcp.ParseInt(req, "max_results", 10)
	if maxResults <= 0 {
		maxResults = 10
	}

	results, err := search(ctx, query, maxResults)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	if len(results) == 0 {
		return mcp.NewToolResultText("No results found."), nil
	}

	var sb strings.Builder
	for i, r := range results {
		fmt.Fprintf(&sb, "%d. %s\n   URL: %s\n   %s\n\n", i+1, r.Title, r.URL, r.Snippet)
	}

	return mcp.NewToolResultText(sb.String()), nil
}

func handleFetch(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	rawURL := mcp.ParseString(req, "url", "")
	if strings.TrimSpace(rawURL) == "" {
		return nil, fmt.Errorf("url is required")
	}

	text, err := fetchURL(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("fetch failed: %w", err)
	}

	return mcp.NewToolResultText(text), nil
}
