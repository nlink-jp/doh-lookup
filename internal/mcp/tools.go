package mcp

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/nlink-jp/mcptool"

	"github.com/nlink-jp/doh-lookup/internal/doh"
	"github.com/nlink-jp/doh-lookup/internal/engine"
	"github.com/nlink-jp/doh-lookup/internal/query"
)

// usageMarkdown is the operating manual returned by the get_usage tool. Its
// coherence with the real tools/results is pinned by usage_test.go.
//
//go:embed usage.md
var usageMarkdown string

// Instructions is the hint a client receives when it opens the server (the
// MCP `instructions` field, in initialize or server/discover) that makes
// get_usage discoverable and steers clients away from common errors.
const Instructions = "doh-lookup collects a domain's DNS records over DoH (DNS over HTTPS) from a public " +
	"resolver (Cloudflare or Google), out-of-band over HTTPS so investigative queries stay distinguishable " +
	"from ordinary DNS. Call the lookup tool with a single domain or IP; a domain is forward-resolved (the " +
	"configured record-type profile, or an explicit list) and an IP is reverse-resolved (PTR). Every result " +
	"states the resolver, endpoint, and DNSSEC AD flag. Tool errors are structured JSON ({code, message}). " +
	"Call get_usage for the full tool reference and error-recovery table. No credentials are required."

// obj builds a tool's input schema. Every schema goes through here so that
// org ADR-021 §10's `additionalProperties: false` is set once instead of being
// remembered per tool — the next tool added gets the closed schema for free.
func obj(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

// toolsList returns the advertised tool set with JSON Schema for each input.
func toolsList() []map[string]any {
	return []map[string]any{
		{
			"name":        "get_usage",
			"description": "Return this server's operating manual (markdown): the tools, the result schema, and the error-recovery table. Call it once before first use.",
			"inputSchema": obj(map[string]any{}),
		},
		{
			"name":        "lookup",
			"description": "Collect DNS records for a domain (forward) or IP (PTR reverse) over DoH. A domain with no explicit types uses the configured profile (A/AAAA/MX/TXT/NS/SOA/CAA). The result records which resolver/endpoint answered and the DNSSEC AD flag. Answers are cached locally, honoring DNS TTLs.",
			"inputSchema": obj(map[string]any{
				"query":    map[string]any{"type": "string", "description": "Domain name (IDN ok) or IP address."},
				"types":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Record types (e.g. [\"A\",\"MX\"]). Ignored for IPs (always PTR). Default: the configured profile."},
				"provider": map[string]any{"type": "string", "enum": []string{"cloudflare", "google"}, "description": "DoH provider (default: configured, usually cloudflare)."},
				"cd":       map[string]any{"type": "boolean", "description": "Checking disabled: return records even if DNSSEC validation fails."},
				"refresh":  map[string]any{"type": "boolean", "description": "Bypass the local cache and re-query."},
				"raw":      map[string]any{"type": "boolean", "description": "Include each resolver's raw JSON response."},
			}, "query"),
		},
		{
			"name":        "cache_status",
			"description": "Report the local answer-cache state: entry count, TTL floor, and the default provider.",
			"inputSchema": obj(map[string]any{}),
		},
	}
}

// register adds every tool of toolsList to ms, in order, each with its
// arguments decoded by mcptool before the handler runs (ADR-0002).
func (s *server) register(ms *mcptool.Server) error {
	handlers := map[string]func(t mcptool.Tool) error{
		"get_usage": func(t mcptool.Tool) error {
			return mcptool.AddNoArgs(ms, t, func(context.Context) (any, error) { return mcptool.Text(usageMarkdown), nil })
		},
		"lookup": func(t mcptool.Tool) error { return mcptool.Add(ms, t, s.toolLookup) },
		"cache_status": func(t mcptool.Tool) error {
			return mcptool.AddNoArgs(ms, t, func(context.Context) (any, error) { return s.toolCacheStatus(), nil })
		},
	}
	for _, def := range toolsList() {
		name, _ := def["name"].(string)
		desc, _ := def["description"].(string)
		schema, err := json.Marshal(def["inputSchema"])
		if err != nil {
			return fmt.Errorf("tool %s: %w", name, err)
		}
		add, ok := handlers[name]
		if !ok {
			return fmt.Errorf("tool %s has no handler", name)
		}
		if err := add(mcptool.Tool{Name: name, Description: desc, InputSchema: schema}); err != nil {
			return fmt.Errorf("tool %s: %w", name, err)
		}
	}
	return nil
}

// lookupArgs are lookup's arguments; their names are its schema's. query is
// required: mcptool refuses a call without it.
type lookupArgs struct {
	Query    string   `json:"query"`
	Types    []string `json:"types"`
	Provider string   `json:"provider"`
	CD       bool     `json:"cd"`
	Refresh  bool     `json:"refresh"`
	Raw      bool     `json:"raw"`
}

// argErr is an argument error the handler finds: invalid_arguments naming
// the argument (ADR-0002).
func argErr(name, msg string) error {
	return mcptool.NewError(mcptool.CodeInvalidArguments, msg).With("argument", name)
}

func (s *server) toolLookup(_ context.Context, a lookupArgs) (any, error) {
	if a.Query == "" {
		return nil, argErr("query", "provide 'query' (a domain name or IP address)")
	}
	// The engine's own checks, in its order, before it is called: each names
	// the argument at fault, and nothing reaches the network. A bad provider
	// or record type used to come back as network_error.
	target, err := query.Classify(a.Query)
	if err != nil {
		return nil, argErr("query", err.Error())
	}
	if a.Provider != "" {
		if _, err := doh.ProviderByName(a.Provider, ""); err != nil {
			return nil, argErr("provider", err.Error())
		}
	}
	if target.Kind != query.KindIP {
		for _, ty := range a.Types {
			if _, _, err := doh.NormalizeType(ty); err != nil {
				return nil, argErr("types", err.Error())
			}
		}
	}
	res, err := s.e.Lookup(a.Query, engine.Options{
		Types:    a.Types,
		Provider: a.Provider,
		CD:       a.CD,
		Refresh:  a.Refresh,
		Raw:      a.Raw,
	})
	switch {
	case errors.Is(err, query.ErrInvalid):
		return nil, argErr("query", err.Error())
	case errors.Is(err, engine.ErrNotFound):
		// NXDOMAIN is a valid, informative answer for a DNS tool: return the
		// populated result (status NXDOMAIN), not a bare error.
		return res, nil
	case err != nil:
		return nil, mcptool.NewError(CodeNetworkError, err.Error())
	}
	return res, nil
}

func (s *server) toolCacheStatus() any {
	return map[string]any{
		"cache_dir":         s.e.Cfg.CacheDir,
		"entries":           s.e.Cache.Count(),
		"ttl_floor_seconds": int(s.e.Cfg.CacheTTLFloor.Seconds()),
		"provider":          s.e.Cfg.Provider,
		"profile":           s.e.Cfg.Profile,
	}
}
