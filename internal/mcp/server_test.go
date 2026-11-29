package mcp

import (
	"strings"
	"testing"
	"time"

	"github.com/nlink-jp/mcptool"

	"github.com/nlink-jp/doh-lookup/internal/cache"
	"github.com/nlink-jp/doh-lookup/internal/config"
	"github.com/nlink-jp/doh-lookup/internal/doh"
	"github.com/nlink-jp/doh-lookup/internal/engine"
)

type fakeClient struct{}

func (fakeClient) Query(p doh.Provider, name, rrType string, cd bool) (*doh.Response, error) {
	return &doh.Response{
		Provider: p.Name, Endpoint: p.Endpoint, Name: name, Type: rrType,
		Status: 0, StatusText: "NOERROR", Authenticated: true,
		Answers: []doh.Answer{{Name: name, Type: rrType, TTL: 300, Data: "93.184.216.34"}},
	}, nil
}

func testServerEngine(t *testing.T) *engine.Engine {
	t.Helper()
	cfg := &config.Config{Provider: "cloudflare", Profile: []string{"A"}, CacheTTLFloor: time.Minute, CacheDir: t.TempDir()}
	return &engine.Engine{
		Cfg:    cfg,
		Cache:  &cache.Store{Dir: cfg.CacheDir},
		Client: fakeClient{},
		Now:    func() time.Time { return time.Unix(1_700_000_000, 0) },
	}
}

func TestInitializeAndToolsList(t *testing.T) {
	resps := drive(t, testServerEngine(t),
		`{"jsonrpc":"2.0","id":1,"method":"initialize"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	)
	if len(resps) != 2 {
		t.Fatalf("got %d responses, want 2", len(resps))
	}
	init := resps[0]["result"].(map[string]any)
	if init["serverInfo"].(map[string]any)["name"] != "doh-lookup" {
		t.Errorf("serverInfo name wrong: %v", init["serverInfo"])
	}
	tools := resps[1]["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 3 {
		t.Errorf("got %d tools, want 3 (lookup, cache_status, get_usage)", len(tools))
	}
}

func TestToolsCallLookup(t *testing.T) {
	resps := drive(t, testServerEngine(t),
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"lookup","arguments":{"query":"example.com","types":["A"]}}}`,
	)
	res := resps[0]["result"].(map[string]any)
	content := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(content, `"provider":"cloudflare"`) {
		t.Errorf("lookup result missing provenance: %s", content)
	}
	if !strings.Contains(content, `"status":"NOERROR"`) {
		t.Errorf("lookup result missing status: %s", content)
	}
}

// Every argument the handler checks is refused as invalid_arguments naming it,
// with the engine's own message, before anything reaches the network. A bad
// provider or record type used to come back as network_error.
func TestTheHandlersArgumentChecksNameTheArgument(t *testing.T) {
	for _, c := range []struct {
		args, argument, message string
	}{
		{`{"query":"bad host"}`, "query", "invalid input: control or whitespace character in input"},
		{`{"query":""}`, "query", "provide 'query' (a domain name or IP address)"},
		{`{"query":"example.com","provider":"quad9"}`, "provider", `unknown DoH provider "quad9" (supported: cloudflare, google)`},
		{`{"query":"example.com","types":["A","BOGUS"]}`, "types", ""},
	} {
		te := toolErr(t, open(t, testServerEngine(t)), "lookup", c.args)
		if te.Code != mcptool.CodeInvalidArguments || te.Details["argument"] != c.argument || (c.message != "" && te.Message != c.message) {
			t.Errorf("%s: %+v, want invalid_arguments naming %s", c.args, te, c.argument)
		}
	}
	// An IP ignores types (always PTR), as the engine does.
	if text, isErr := call(t, open(t, testServerEngine(t)), "lookup", `{"query":"192.0.2.1","types":["BOGUS"]}`); isErr {
		t.Errorf("an IP with an unknown type was refused: %s", text)
	}
	// A missing query is mcptool's missing_argument.
	if te := toolErr(t, open(t, testServerEngine(t)), "lookup", `{}`); te.Code != mcptool.CodeMissingArgument || te.Details["argument"] != "query" {
		t.Errorf("no query: %+v", te)
	}
}
