# mcp-gofer

A minimal MCP server written in Go that exposes web search and page reading
to local LLMs via the [Model Context Protocol](https://modelcontextprotocol.io/).

It is a drop-in replacement for the
[mcp-searxng](https://www.npmjs.com/package/mcp-searxng) Node.js package —
same tool names, no Node.js required.

## Tools

| Tool | Description |
|------|-------------|
| `searxng_web_search` | Search the web. Proxies to a SearXNG JSON API and returns titles, URLs, and snippets. |
| `web_url_read` | Fetch a URL and return its readable text content (powered by [go-readability](https://github.com/go-shiori/go-readability)). |

## Prerequisites

- **Go 1.22+** — to build the binary
- **SearXNG** — a running instance reachable over HTTP (local or remote)

### Running SearXNG locally

```bash
cd /path/to/searxng
podman compose up -d   # or: docker compose up -d
```

A minimal `docker-compose.yml` (no Valkey cache required):

```yaml
name: searxng
services:
  core:
    image: docker.io/searxng/searxng:latest
    restart: always
    ports:
      - "8080:8080"
    volumes:
      - ./core-config/:/etc/searxng/:Z
      - core-data:/var/cache/searxng/
volumes:
  core-data:
```

## Installation

```bash
git clone https://github.com/vladermolaev/mcp-gofer
cd mcp-gofer
make install          # builds and copies binary to ~/.local/bin/mcp-gofer
```

Or build in place without installing:

```bash
make build            # produces ./mcp-gofer
```

## Configuration

### Claude Code (`~/.claude/mcp.json`)

```json
{
  "mcpServers": {
    "searxng": {
      "command": "/Users/YOU/.local/bin/mcp-gofer"
    }
  }
}
```

### Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `SEARXNG_URL` | `http://localhost:8080` | Base URL of your SearXNG instance |

Example with a non-default port:

```json
{
  "mcpServers": {
    "searxng": {
      "command": "/Users/YOU/.local/bin/mcp-gofer",
      "env": { "SEARXNG_URL": "http://localhost:9090" }
    }
  }
}
```

## Architecture

```
Claude Code  ──stdio──▶  mcp-gofer  ──HTTP──▶  SearXNG  ──HTTPS──▶  Search engines
```

mcp-gofer speaks the MCP stdio transport (JSON-RPC 2.0 over stdin/stdout).
It adds no caching or state — every tool call is a direct HTTP request to
the SearXNG `/search?format=json` endpoint.
