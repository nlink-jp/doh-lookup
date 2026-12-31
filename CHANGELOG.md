# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.1] - 2026-12-31

### Fixed

- Release archives no longer contain the absolute paths of the machine that built
  them (`go build -trimpath`), and `make verify-release` refuses an
  archive that does.
- Linux archives record `root:root` as the owner of every file. They named the
  account that built them.
- Built with Go 1.27.5, which `go.mod` now requires (it was 1.27.4). The
  published binaries were built with Go 1.27.4, whose standard library has
  GO-2026-7038, GO-2026-7049, GO-2026-7051 and GO-2026-7052.

## [0.4.0] - 2026-11-29

### Changed

- **The MCP tools run on the organization's tool-conventions module,
  nlink-jp/mcptool** (ADR-0002, organization ADR-031): arguments are decoded
  before a tool runs and the server is run by mcptool's `serve.Run`. What a
  client sees:
  - **Argument errors have mcptool's two codes**: `query` left out (or
    `null`) is `missing_argument`; an empty or unusable `query`, an unknown
    argument or a wrong type is `invalid_arguments` — in place of
    `invalid_input`. `details.argument` names the argument; the messages are
    today's, except that a missing `query` is worded `missing required
    argument "query"` and an unknown or wrong-typed argument `unknown argument
    "…"` / `argument "…" must be …`.
  - Results are JSON on one line (no indentation), and `<`, `>` and `&` arrive
    unescaped in result values (a TXT record's text, the `raw` answers) and in
    error messages that echo the caller's text. The values are the same.
  - With several problems in one call, the first one reported may change
    (unknown → missing → type).

### Fixed

- An unknown `provider` or record type in `types` was answered as
  `network_error`, as if the resolver had failed; it is `invalid_arguments`
  naming the argument, refused before any query is sent.
- A result that could not be encoded was coded `network_error`; it is
  `internal_error`.
- A provider named with padding (`" google"`) was accepted but skipped the
  configured endpoint (`[provider] google_url`) and went to the public one;
  it now takes the configured endpoint like `google` does.
- A default provider or query profile the engine cannot use (`[provider]
  default`, `[query] profile`, `DOH_LOOKUP_PROVIDER`, `DOH_LOOKUP_PROFILE`) is
  refused when the configuration loads, naming the setting (and the file's
  path for a file value). It used to load, and every lookup that fell back to
  it failed as `network_error`, which no retry fixes. As with a bad value of
  any other setting, every command — lookups, `cache` and `mcp` — now stops
  at start with exit 2, including calls that would not have used the default.
- The configured provider is trimmed as well as lower-cased: `cache status`
  and `cache_status` reported `DOH_LOOKUP_PROVIDER=" google"` with its spaces.

## [0.3.0] - 2026-11-28

### Added

- **The MCP server speaks both eras of the protocol** (ADR-0001): the
  2026-07-28 revision, whose clients probe with `server/discover`, as well as
  the earlier `initialize` handshake (2025-11-25, 2025-06-18, 2024-11-05). The
  protocol layer is now the organization's shared module nlink-jp/mcp
  (organization ADR-030); the tools, their arguments and their results are
  unchanged.

### Changed

- Protocol details now follow the module:
  - `tools/list`, `tools/call` and unknown methods before `initialize` are
    refused with -32602 (an unknown method was -32601);
  - `arguments` that is not an object is refused with -32602 before reaching
    the tool;
  - a request with `"id":null`, or without `"jsonrpc":"2.0"`, gets -32600;
  - messages are read one per line (up to 16 MiB) instead of as a JSON stream;
  - a parse error or a batch no longer ends the server (a batch gets -32600);
  - a panic in a tool is answered -32603 and the server goes on (it crashed);
  - up to 256 calls wait behind a running one; more are refused with -32603
    "server busy";
  - `notifications/cancelled` now cancels the call.
    A cancelled `lookup` still runs to its end — the engine takes no context —
    and its answer is dropped; the cache is written whole to a temporary file
    and renamed, so no entry is ever partial; a temp file left by a process
    ended part-way (a SIGTERM past the shutdown grace) is removed by `cache
    clear`.

  Requests piped in are still all answered before the server exits at end of
  input.
- `mcp.Serve` takes a context first, cancelled by SIGINT and SIGTERM in the
  `mcp` subcommand.

### Fixed

- An argument spelt in another case (`{"Query": ...}`) was accepted as the declared one; it is now refused by name.
- SIGINT or SIGTERM ended the MCP server by killing the process; a signal now ends it through its context, so its cleanup runs.
- `cache clear` left behind the temp file a write leaves when the process ends part-way (a SIGTERM past the shutdown grace, a crash); it now removes it too.

## [0.2.2] - 2026-11-27

### Changed

- `make vuln` — and so `make package` — scans every platform in `PLATFORMS`,
  with the environment `build-all` builds each with. It scanned the host's
  build alone, so an advisory in a Linux- or Windows-only package could not
  stop a release.

### Fixed

- **`initialize` no longer echoes back whichever protocol version the client
  asks for.** The server answers with the requested revision only when it
  satisfies it (2025-11-25, 2025-06-18 or 2024-11-05), and with 2025-11-25
  otherwise, as the MCP lifecycle requires. A client asking for 2026-07-28 was
  told the server spoke it, while the server went on speaking the
  handshake-based protocol. 2025-03-26 is not offered: it requires accepting
  JSON-RPC batches, which this server does not.

## [0.2.1] - 2026-11-14

### Security

- **Rebuilt with Go 1.27.4, which `go.mod` now requires** (it was `go 1.25.0`).
  No code of the tool changed. v0.2.0 was built with Go 1.27.1; `govulncheck
  -mode binary` finds 10 standard-library advisories in its darwin-arm64
  binary, in `crypto/tls`, `crypto/x509`, `net/http` and `net/textproto`:
  GO-2026-6603, GO-2026-6605, GO-2026-6607, GO-2026-6608, GO-2026-6610,
  GO-2026-6611, GO-2026-6613, GO-2026-6617, GO-2026-6809, GO-2026-6859. All are
  fixed by Go 1.27.4. Binary mode shows that an affected function is linked
  into the binary, not that the tool calls it; each advisory is described at
  `https://pkg.go.dev/vuln/<ID>`.

### Changed

- `make package` runs `govulncheck ./...` first (`make vuln`) and stops on a
  finding, so a release cannot be built past one.

### Fixed

- **`make verify-release` now fails closed.** Its last block chained unzip, the
  packaged binary's `--version` and `spctl` with `&&` and ended the whole chain
  in `|| true`, so a zip that did not unpack or a binary that did not run exited
  0 and the upload proceeded. Each step is now judged on its own, the packaged
  binary's `--version` must contain the tag being released, and only the
  informational `spctl` line may be ignored. Matches the org template
  (CONVENTIONS.md §Code Signing → Verifying a release).
- **The Linux archives no longer carry macOS file metadata.** macOS `tar` wrote
  each bundled file's extended attributes (`com.apple.provenance`, and a Dropbox
  attribute where the tree is synced) into the `.tar.gz` twice: as AppleDouble
  `._` members, which GNU tar extracts as stray `._<name>` files beside the real
  ones, and as `LIBARCHIVE.xattr.*` / `SCHILY.xattr.*` pax headers, which it
  reports as unknown keywords. `make package` now archives with
  `COPYFILE_DISABLE=1 tar --no-xattrs`; each setting stops one of the two.
  Archives already published still carry them; the files themselves are
  unaffected.

### Internal

- `make verify-release` also judges each Linux archive: no AppleDouble or other
  macOS metadata members — listed with `--options 'tar:!mac-ext'`, because a
  plain macOS listing folds `._` members away — no extended attributes as pax
  headers, and exactly the canonical binary, `README.md` and `LICENSE`, compared
  in the C locale.
- The Linux-archive check in `make verify-release` reads each archive's pax
  headers with Python's `tarfile` instead of grepping the decompressed stream,
  which also matched file text that names the keywords (a bundled CHANGELOG,
  for one).

## [0.2.0] - 2026-09-21

### Changed

- **An MCP tool call carrying an argument the tool does not declare now fails
  instead of being quietly ignored.** This is a deliberate behaviour change,
  required by org ADR-021 §4. Until now a misspelt argument was dropped and the
  call ran without it: send `type` instead of `types` and the configured
  profile's records come back looking like the record types that were asked
  for, and a misspelt `provider` sends the query to a different resolver than
  the one named — which is the very thing an out-of-band lookup is chosen to
  control. Every tool — including `get_usage` and `cache_status`, which take no
  arguments — now decodes with `DisallowUnknownFields` and refuses the call,
  naming the offending field:
  `{"code":"invalid_input","message":"arguments: json: unknown field \"type\""}`.

  A malformed argument object is refused for the same reason. The decode error
  used to be discarded along with the unknown field, so `{"query": 1}` ran as
  if no target had been named and came back with "provide 'query'", an answer
  that contradicted the request. It now reports the type mismatch.

  Nothing runs before the arguments decode, so a rejected call sends no DNS
  query. Omitting `arguments`, or sending `{}` or `null`, still means "no
  arguments" and is not an error. There is no compatibility shim: an argument
  name this server does not declare has never meant anything, so the only fix
  is to correct it.

### Fixed

- **Every MCP tool input schema is closed.** The schemas omitted
  `additionalProperties: false`, so a mistyped argument read as a legitimate one
  to any client that validates against them. Schemas are now built through a
  single `obj()` helper that sets the flag, and an arch test fails if a tool's
  schema omits it — org ADR-021 §10 requires the test as well as the flag,
  because a rule stated only in prose is re-decided by whoever adds the next
  tool.

## [0.1.2] - 2026-09-21

### Fixed

- A number in the config file was accepted when it was not one. `NaN` passed the
  range check — it fails every comparison, so "reject what is below the floor"
  lets it through — and `Inf` or `1e300` overflowed the duration it became.
  Ranges are now stated from the inside, with a ceiling.

- `make check` is green again: `make lint` failed on errcheck findings for every
  `fmt.Fprint*` write to the CLI's own stdout/stderr, and on deliberate discards
  that did not say they were deliberate. No behaviour change.
  - `.golangci.yml` excludes only `fmt.Fprint*` from errcheck, so errcheck stays
    meaningful everywhere else (the atomic write checks its `Close`).
  - Every other unchecked return is now `_ =` with the reason beside it.

### Added

- `make verify-release` refuses to publish a darwin zip that carries no
  notarization marker, or one rebuilt after its marker. The vendored Homebrew
  templates and packaging scripts are in sync with the org canonical.

## [0.1.1] - 2026-07-18

### Fixed

- Accept underscore-prefixed DNS labels. The input validation gate applied
  strict hostname (LDH) rules, which rejected legitimate query targets such as
  `_dmarc.example.com`, `selector._domainkey.example.com`, and the
  `_service._proto` labels of SRV/TLSA records. Underscore is a valid DNS
  label octet and is now accepted in any label position; the CRLF/control-
  character injection gate is unchanged.

## [0.1.0] - 2026-07-17

### Added

- Initial release.
- CLI + local MCP server that collects a domain's DNS records over DoH from a
  public resolver (Cloudflare / Google, JSON DoH API). Every query goes
  out-of-band over HTTPS/443 and each result states which resolver and endpoint
  answered plus the DNSSEC AD flag — so investigative lookups stay explicitly
  distinguishable from ordinary DNS, with an audit trail, and never touch the
  organization's DNS infrastructure.
- `lookup` command: forward lookup for domains (default profile
  `A/AAAA/MX/TXT/NS/SOA/CAA`, or an explicit `--type` list) and PTR reverse
  lookup for IPs; bulk targets via arguments, `--input`, or stdin; `--json`
  (JSON Lines for bulk), `--raw`, `--provider`, `--cd`/`--no-dnssec`,
  `--refresh`, `--timeout`. Exit codes: `0` at least one target resolved,
  `1` every target NXDOMAIN, `2` error.
- Always sets the DNSSEC DO bit so the AD flag is meaningful (Cloudflare only
  sets AD when DO is present); the resulting RRSIG/NSEC proof records are
  filtered from normalized output unless requested by name.
- `cache` command (`status` / `clear`); per-answer cache honoring each record's
  DNS TTL with a configurable floor.
- `mcp` — local stdio MCP server (JSON-RPC 2.0, standard library only) exposing
  `lookup`, `cache_status`, and `get_usage`. `get_usage` returns an embedded
  operating manual, advertised via the initialize `instructions` field.
- Input validation gate (RFC hostname rules, control-char/CRLF rejection)
  before any network I/O; in-house RFC 3492 punycode for IDN.
- EDNS Client Subnet suppressed by default so the investigator's network is not
  leaked. Sectioned-TOML config + `DOH_LOOKUP_*` environment overrides.
  Zero credentials, zero external dependencies.

[0.4.0]: https://github.com/nlink-jp/doh-lookup/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/nlink-jp/doh-lookup/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/nlink-jp/doh-lookup/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/nlink-jp/doh-lookup/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/nlink-jp/doh-lookup/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/nlink-jp/doh-lookup/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/nlink-jp/doh-lookup/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/nlink-jp/doh-lookup/releases/tag/v0.1.0
