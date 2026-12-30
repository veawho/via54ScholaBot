package schola

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"sort"
	"strings"

	"github.com/veawho/via54ScholaBot/internal/version"
)

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type mcpCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func mcpToolDefinitions() []mcpToolDef {
	return []mcpToolDef{
		{
			Name:        "schola_sources",
			Description: "List all registered via54ScholaBot data sources with their categories.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "schola_academic",
			Description: "Search academic sources (pubmed, openalex, s2, arxiv, crossref).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":   map[string]any{"type": "string", "description": "Search query"},
					"limit":   map[string]any{"type": "integer", "description": "Max hits per source (default 5)"},
					"sources": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional source subset"},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "schola_report",
			Description: "Search regulatory and clinical trial report sources (sec, openfda, clinicaltrials).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":   map[string]any{"type": "string", "description": "Search query"},
					"limit":   map[string]any{"type": "integer", "description": "Max hits per source (default 5)"},
					"sources": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional source subset"},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "schola_lit",
			Description: "Resolve open-access full text URL for a DOI via Unpaywall.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"doi": map[string]any{"type": "string", "description": "DOI identifier (e.g. 10.1056/NEJMoa1234)"},
				},
				"required": []string{"doi"},
			},
		},
		{
			Name:        "schola_research",
			Description: "Run full multi-source deep research orchestration and return structured report + Markdown.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"question": map[string]any{"type": "string", "description": "Research question"},
					"scope":    map[string]any{"type": "string", "description": "all | academic | report | literature"},
					"depth":    map[string]any{"type": "integer", "description": "Research depth 1..3 (default 1)"},
					"lang":     map[string]any{"type": "string", "description": "zh | en (default zh)"},
				},
				"required": []string{"question"},
			},
		},
	}
}

func mcpTextResult(text string, isError bool) map[string]any {
	return map[string]any{
		"content": []map[string]any{
			{"type": "text", "text": text},
		},
		"isError": isError,
	}
}

func searchSourceSubset(ctx context.Context, orch *Orchestrator, names []string, query string, limit int) map[string]any {
	if limit <= 0 {
		limit = 5
	}
	var hits []SourceHit
	errs := map[string]string{}
	for _, name := range names {
		src, ok := orch.Sources[name]
		if !ok {
			errs[name] = "unknown source"
			continue
		}
		res, err := src.Search(ctx, query, SearchOptions{Limit: limit})
		if err != nil {
			errs[name] = err.Error()
			continue
		}
		for i := range res {
			res[i].Score = rankScore(res[i])
		}
		hits = append(hits, res...)
	}
	deduped := Dedupe(hits, limit*len(names))
	return map[string]any{
		"query":  query,
		"total":  len(deduped),
		"hits":   deduped,
		"errors": errs,
	}
}

func dispatchMCPTool(ctx context.Context, orch *Orchestrator, name string, rawArgs json.RawMessage) map[string]any {
	switch name {
	case "schola_sources":
		keys := make([]string, 0, len(orch.Sources))
		for k := range orch.Sources {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([]map[string]string, 0, len(keys))
		for _, k := range keys {
			out = append(out, map[string]string{
				"name": k,
				"kind": orch.Sources[k].Kind().String(),
			})
		}
		b, _ := json.MarshalIndent(map[string]any{"count": len(out), "sources": out}, "", "  ")
		return mcpTextResult(string(b), false)

	case "schola_academic", "schola_report":
		var args struct {
			Query   string   `json:"query"`
			Limit   int      `json:"limit"`
			Sources []string `json:"sources"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return mcpTextResult("invalid arguments: "+err.Error(), true)
		}
		if strings.TrimSpace(args.Query) == "" {
			return mcpTextResult("query is required", true)
		}
		chosen := args.Sources
		if len(chosen) == 0 {
			if name == "schola_academic" {
				chosen = []string{"pubmed", "openalex", "s2", "arxiv", "crossref"}
			} else {
				chosen = []string{"sec", "openfda", "clinicaltrials"}
			}
		}
		payload := searchSourceSubset(ctx, orch, chosen, args.Query, args.Limit)
		b, _ := json.MarshalIndent(payload, "", "  ")
		return mcpTextResult(string(b), false)

	case "schola_lit":
		var args struct {
			DOI string `json:"doi"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return mcpTextResult("invalid arguments: "+err.Error(), true)
		}
		if strings.TrimSpace(args.DOI) == "" {
			return mcpTextResult("doi is required", true)
		}
		src, ok := orch.Sources["unpaywall"]
		if !ok {
			return mcpTextResult("unpaywall source unavailable", true)
		}
		hits, err := src.Search(ctx, strings.TrimSpace(args.DOI), SearchOptions{Limit: 1})
		if err != nil {
			return mcpTextResult(err.Error(), true)
		}
		b, _ := json.MarshalIndent(map[string]any{"doi": args.DOI, "hits": hits}, "", "  ")
		return mcpTextResult(string(b), false)

	case "schola_research":
		var args struct {
			Question string `json:"question"`
			Scope    string `json:"scope"`
			Depth    int    `json:"depth"`
			Lang     string `json:"lang"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return mcpTextResult("invalid arguments: "+err.Error(), true)
		}
		if args.Depth <= 0 {
			args.Depth = 1
		}
		if args.Lang == "" {
			args.Lang = "zh"
		}
		rep, err := orch.Research(ctx, ResearchTask{
			Question: args.Question,
			Scope:    args.Scope,
			Depth:    args.Depth,
			Lang:     args.Lang,
		})
		if err != nil {
			return mcpTextResult(err.Error(), true)
		}
		b, _ := json.MarshalIndent(map[string]any{
			"report":   rep,
			"markdown": RenderMarkdown(rep),
		}, "", "  ")
		return mcpTextResult(string(b), false)

	default:
		return mcpTextResult("unknown tool: "+name, true)
	}
}

// ServeMCP serves newline-delimited JSON-RPC 2.0 MCP protocol over r/w.
func ServeMCP(ctx context.Context, r io.Reader, w io.Writer, orch *Orchestrator) error {
	if orch == nil {
		orch = NewOrchestrator(nil, nil, nil)
	}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(w)

	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\ufeff"))
		if line == "" {
			continue
		}
		var req mcpRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(mcpResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &mcpError{Code: -32700, Message: "parse error: " + err.Error()},
			})
			continue
		}
		// Notifications have no id and expect no response.
		if len(req.ID) == 0 || string(req.ID) == "null" {
			continue
		}

		resp := mcpResponse{JSONRPC: "2.0", ID: req.ID}
		switch req.Method {
		case "initialize":
			resp.Result = map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo": map[string]any{
					"name":    "via54-schola",
					"version": version.Short(),
				},
			}
		case "ping":
			resp.Result = map[string]any{}
		case "tools/list":
			resp.Result = map[string]any{"tools": mcpToolDefinitions()}
		case "tools/call":
			var params mcpCallParams
			if err := json.Unmarshal(req.Params, &params); err != nil {
				resp.Error = &mcpError{Code: -32602, Message: "invalid params: " + err.Error()}
			} else {
				resp.Result = dispatchMCPTool(ctx, orch, params.Name, params.Arguments)
			}
		default:
			resp.Error = &mcpError{Code: -32601, Message: "method not found: " + req.Method}
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}
