package mcp

// The code of doh-lookup's tool errors beside mcptool's own invalid_arguments,
// missing_argument and internal_error (ADR-0002). usage.md's recovery table
// lists every one; usage_test.go pins that.
const (
	CodeNetworkError = "network_error" // the DoH resolver could not be reached or answered badly
)
