# Repository instructions

## Scope

This repository implements a Go MCP server for MikroTik RouterOS, a local
profile TUI, and a Codex plugin that bundles the server with its RouterOS
workflow skill.

Keep this file focused on developing and validating the repository. End-user
device-operation guidance belongs in
`skills/manage-mikrotik-routeros/SKILL.md` and its references.

## Code map

- `cmd/mikrotik-mcp/`: CLI entry point and MCP server construction.
- `internal/tools/`: MCP tool schemas, handlers, command policy, and help text.
- `internal/rosclient/`: RouterOS binary API connection layer.
- `internal/config/`: saved profile persistence and validation.
- `internal/tui/`: interactive profile manager.
- `internal/controlcenter/`: HTTPS Streamable HTTP transport.
- `internal/winbox/`: WinBox address-book import.
- `.codex-plugin/plugin.json`: Codex plugin manifest.
- `.mcp.json`: bundled stdio MCP server configuration.
- `skills/manage-mikrotik-routeros/`: distributed RouterOS workflow skill.

## Build and test

Use the Go version declared in `go.mod`.

After changing Go code:

```sh
gofmt -w <changed-go-files>
go test ./...
go build -o mikrotik-mcp ./cmd/mikrotik-mcp
./mikrotik-mcp version
```

Build the binary outside the repository or remove it before committing. Do not
commit generated binaries, profiles, credentials, certificates, or test logs.

After changing plugin or skill files:

- Parse `.codex-plugin/plugin.json` and `.mcp.json` as JSON.
- Run the built-in plugin and skill validators when available.
- Run `git diff --check`.
- Keep the plugin version aligned with the server version in
  `cmd/mikrotik-mcp/main.go`.

## Plugin conventions

- Keep distributable skills under the plugin-root `skills/` directory.
- Do not add repository skills under `.codex/skills`; current repo-scoped skill
  discovery uses `.agents/skills`, while this project's RouterOS workflow is
  already distributed by the plugin.
- Keep `.mcp.json` server names aligned with skill tool dependencies.
- Do not document a second `codex mcp add` setup path as the default; the plugin
  already bundles the stdio MCP server.
- When a tool name, argument, policy, or behavior changes, update the MCP help
  text, README, bundled skill, references, and tests together.

## Router and credential safety

- Never place real RouterOS passwords or tokens in source, fixtures, commands,
  logs, diffs, or chat output.
- Use temporary `MIKROTIK_MCP_CONFIG` paths in automated tests.
- Do not connect to or mutate a real router during repository tests unless the
  user explicitly supplies the target and authorizes that exact operation.
- Preserve the blocked-command policy for reboot, shutdown, and factory reset.
- Keep read-before-write, stable `.id`, rule-order, and post-write verification
  guidance consistent across the server and bundled skill.
