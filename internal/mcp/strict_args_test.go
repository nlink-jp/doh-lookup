package mcp

import (
	"testing"

	"github.com/nlink-jp/mcptool"
)

// Org ADR-021 §4, now enforced by mcptool (ADR-0002): every tool refuses an
// argument it does not declare, naming it, before anything is resolved.
func TestUnknownArgumentIsRefusedByName(t *testing.T) {
	cases := []struct {
		tool  string
		args  string
		field string
	}{
		{"lookup", `{"query":"example.com","type":["A"]}`, "type"},
		{"lookup", `{"query":"example.com","providers":"google"}`, "providers"},
		{"lookup", `{"query":"example.com","no_cache":true}`, "no_cache"},
		{"cache_status", `{"verbose":true}`, "verbose"},
		{"get_usage", `{"topic":"dnssec"}`, "topic"},
		// The schema names are lower case; another case is another name.
		{"lookup", `{"Query":"example.com"}`, "Query"},
	}
	for _, tc := range cases {
		t.Run(tc.tool+"/"+tc.field, func(t *testing.T) {
			te := toolErr(t, open(t, testServerEngine(t)), tc.tool, tc.args)
			if te.Code != mcptool.CodeInvalidArguments || te.Details["argument"] != tc.field {
				t.Errorf("%s: %+v, want invalid_arguments naming %q", tc.tool, te, tc.field)
			}
		})
	}
}

// A wrong-typed argument is refused as malformed, naming it.
func TestMalformedArgumentsAreRefused(t *testing.T) {
	for _, c := range []struct{ args, argument string }{
		{`{"query":7}`, "query"},
		{`{"query":"example.com","types":"A"}`, "types"},
		{`{"query":"example.com","cd":"yes"}`, "cd"},
	} {
		te := toolErr(t, open(t, testServerEngine(t)), "lookup", c.args)
		if te.Code != mcptool.CodeInvalidArguments || te.Details["argument"] != c.argument {
			t.Errorf("%s: %+v, want invalid_arguments naming %q", c.args, te, c.argument)
		}
	}
}

// An omitted, empty or null arguments object still means none.
func TestOmittedArgumentsStillMeanNone(t *testing.T) {
	cl := open(t, testServerEngine(t))
	for _, args := range []string{``, `{}`, `null`} {
		if text, isErr := call(t, cl, "cache_status", args); isErr {
			t.Errorf("cache_status with arguments %q was refused: %s", args, text)
		}
	}
}
