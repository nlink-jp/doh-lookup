# ADR-0002: The tool conventions come from nlink-jp/mcptool

| Field | Value |
|-------|-------|
| Status | **Accepted** (2026-11-29) |
| Date | 2026-11-29 |
| Binds | doh-lookup |
| Decision makers | nlink-jp maintainers |
| Triggered by | Organization ADR-031 (the MCP tool conventions live in one module, and the servers stop copying them). Issue nlink-jp/doh-lookup#2 |

## Context

ADR-0001 moved the protocol layer onto nlink-jp/mcp. The conventions above it stayed copied into this repository:
- the shell in `internal/mcp/server.go` (`toolResult`, `textResult`, the dispatch), with `errorResult` and `jsonResult`;
- `decodeArgs` and `argNames`;
- the serving hooks (`notifyContext`, `mcpStdin`, `mcpStdout`);
- the tests of the three probe clients and of a client over a pipe.

doh-lookup is in family B (lookups with structured errors); its reference is shodan-lookup (its ADR-0002).

## Decision

Follow mcptool's migration policy (`docs/en/migration.md`, up to v0.1.5). What applies here:

1. **Registering the tools (policy §2.1)**:
   - `lookup` is registered with `mcptool.Add` over a struct of its arguments.
   - `get_usage` and `cache_status` are registered with `AddNoArgs`. Their schemas carry an empty `properties: {}`, kept as they are.
   - The schema and the struct name the same set (registration checks it).
2. **Handlers and errors (policy §2.2)**: the argument errors move from today's `invalid_input` to mcptool's two codes (the operator's decision, 2026-11-28).

| Failure | Today's code | From now on | details |
|---|---|---|---|
| `query` left out or `null` | `invalid_input` | `missing_argument` (mcptool) | `argument: "query"` |
| `query` empty, or neither a domain nor an IP | `invalid_input` | `invalid_arguments` | `argument: "query"` |
| An unknown name or a wrong type | `invalid_input` | `invalid_arguments` (mcptool) | `argument: <name>` |
| An unknown `provider` | `network_error` | `invalid_arguments` | `argument: "provider"` |
| An unknown record type in `types` | `network_error` | `invalid_arguments` | `argument: "types"` |
| The DoH query failed | `network_error` | `network_error` (as today) | — |
| A result that cannot be encoded | `network_error` | `internal_error` (mcptool) | — |

   - The messages are today's, the engine's checks' included. A call without `query` is refused by mcptool, so its message becomes mcptool's `missing required argument "query"`.
   - The handler checks `provider` and `types` before the engine is called, in the engine's own order (`query` → `provider` → `types`). An IP ignores `types` (always PTR), so for an IP `types` is not checked (as in the engine).
3. **Serving (policy §2.3)**: `cmdMCP` builds the server with `mcp.New(e, version)` and runs it with `serve.Run`. `notifyContext`, `mcpStdin` and `mcpStdout` go; the signal test uses the `serve.NotifyContext` hook, and the streams go in through `serve.Options`. mcptool's default options (`Workers` 1, `QueueDepth` 256, a logger of Warn and above to stderr) are today's values (ADR-0001's decision 2). A cancelled `lookup` still runs to its end and its answer is dropped, as ADR-0001's decision 5 has it (the engine takes no context).
4. **Tests (policy §5)**:
   - The tool tests run on `tooltest`. The tests written as hand-made request lines stay, over a helper (`drive`) that turns each line into a call of a `tooltest` client.
   - One `tooltest.ProbeMatrix` and one `tooltest.SchemaContract` (no tool returns a path).
   - The test of arguments that are not an object goes (nlink-jp/mcp tests it).
   - Before and after are compared with `mcpsnap` (the before is v0.3.0; every call it sends is refused at decoding, so no DNS query is made).
5. **Dependency**: add `github.com/nlink-jp/mcptool` v0.1.5 (the floor is v0.1.1; ADR-031 §3).
6. **Version**: a minor bump (v0.4.0).

## What a client sees change (from mcptool's detailed design §5.1)

- The value's JSON is one line (no more indentation). The values are the same.
- `<`, `>` and `&` arrive unescaped in result values: a record's `data` (TXT records and other text written by the other side), the echoed `query`, and the `raw` answers carry them as they are, not as `\u003c`, `\u003e` or `\u0026`; so do error messages that echo the caller's text. The values are the same.
- The argument errors' codes are as in the table above, with the name in `details.argument`; an unknown name or a wrong type is worded `unknown argument "…"` / `argument "…" must be …`.
- With several problems in one call, the first one reported may change (unknown → missing → type).
- A result that cannot be encoded (none of today's results can fail to) is mcptool's `internal_error`, not `network_error` with `encode result: …`.
- The manual's (`usage.md`) recovery table is rewritten with the codes above.

These changes share one commit: each follows from swapping the shell for mcptool, and none can be had without the others.

## Defects found (closed by the migration)

- An unknown `provider` or record type in `types` came back as `network_error`, not as an argument error, and the recovery table read it as "retry after a delay" (2 above).
- A result that could not be encoded was coded `network_error` (one of policy §4's "wrong code for a failure to write the result").

Found by the pre-release verification, older than the migration (each closed in a `fix:` commit of its own):

- The endpoint override (`[provider] google_url` and the like) lower-cased the `provider` name but did not trim it: `" google"` was accepted as google and went to the public endpoint, past the configured one.
- A default `provider` or profile type the engine cannot use (config file or environment) loaded, and every lookup relying on it failed as `network_error`. It is now refused when the setting is read, with the engine's own checks, naming the setting (`DOH_LOOKUP_PROVIDER`, `[provider] default` and so on, with the file's path for a file). As with a bad value of any other setting (`DOH_LOOKUP_TIMEOUT_SECONDS` and the rest), every command stops at start: lookups, `cache` and `mcp`. Calls that do not rely on the default (a lookup with `--provider`, an IP lookup, `get_usage`) stop too; noticing at start is preferred to running on a bad setting. The provider read is trimmed as well (`cache_status` reported a padded name).

## Consequences

- `internal/mcp` keeps only the tools, their schemas and the list of codes.
- A defect in a convention is fixed once in mcptool and reaches this server by a floor raise.

## Alternatives considered

| Option | Why not |
|---|---|
| Keep the shell and call mcptool inside it | The copy stays, and ADR-031 §6's check (no `ToolServer` built outside mcptool) fails |
| Let the engine return the `provider` / `types` errors and copy a code onto them | The engine's errors carry no type; they would be told apart by wording |

## References

- Organization ADR-031, ADR-030, ADR-021 §4
- nlink-jp/mcptool v0.1.5: `docs/en/migration.md`, `docs/en/design.md` §5.1
- ADR-0001, shodan-lookup's ADR-0002
- Issue nlink-jp/doh-lookup#2
