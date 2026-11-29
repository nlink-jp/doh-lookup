// Package mcp is doh-lookup's stdio MCP server, speaking both eras of the
// protocol through nlink-jp/mcp (ADR-0001), on nlink-jp/mcptool's tool
// conventions (ADR-0002), exposing
// doh-lookup's engine as the tools lookup, cache_status, and get_usage. It
// shares the engine with the CLI so their behaviour cannot diverge.
// Diagnostics must go to stderr only; stdout carries the protocol.
package mcp
