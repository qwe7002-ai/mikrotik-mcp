# AGENTS.md — mikrotik-mcp

This repository is an **MCP server for managing MikroTik RouterOS devices** over
the binary API, plus a TUI for storing login profiles. If you are an AI coding
agent (Codex CLI, or any tool that reads `AGENTS.md`), read this file so you
actually **use** the server after it is installed — do not stop at building it.

> Why this file exists: the detailed guidance lives as skills under
> `.claude/skills/` (auto-loaded by Claude Code). Codex CLI does **not** read
> `.claude/skills/`, so without this anchor the tools get installed but never
> used. The essentials are inlined below; a Codex-native copy also lives in
> `.codex/skills/use-mikrotik-mcp/SKILL.md`.

## Install this server into Codex CLI

The server speaks MCP over **stdio** (the default `serve` subcommand).

1. Build the binary from the repo root and note its absolute path:

   ```sh
   go build -o mikrotik-mcp ./cmd/mikrotik-mcp
   ./mikrotik-mcp version
   realpath ./mikrotik-mcp        # absolute path for the next step
   ```

2. Register it with Codex (stdio transport):

   ```sh
   codex mcp add mikrotik-mcp -- /ABSOLUTE/PATH/TO/mikrotik-mcp serve
   ```

   Or add it manually to `~/.codex/config.toml` (user) or `.codex/config.toml`
   (project, trusted only):

   ```toml
   [mcp_servers.mikrotik-mcp]
   command = "/ABSOLUTE/PATH/TO/mikrotik-mcp"
   args = ["serve"]
   ```

3. Save a login profile **in a terminal, not in chat** (masks the password):

   ```sh
   ./mikrotik-mcp tui        # press `a` to add, ctrl+s to save
   ```

   Profiles are written to `~/.config/mikrotik-mcp/profiles.json` (`0600`).
   Restart Codex so the `mikrotik_*` tools load, then verify with
   `mikrotik_test_connection`.

For a central instance driving **multiple** devices over HTTPS, see
control-center mode in `README.md` and register it in Codex as a remote server:
`codex mcp add mikrotik-mcp --url https://<host>:8443/mcp` (with the bearer
token) — supply the device per call via the `profile` argument.

## Using the tools (do this, don't just install)

Whenever the user asks to query or change a MikroTik / RouterOS device
(interfaces, IP addresses, firewall/NAT, routes, DHCP, queues), operate through
the `mikrotik_*` tools rather than shelling into the device.

- **Connect with a profile, not inline secrets.** Call `mikrotik_profiles` to
  list saved names; pass `profile: "<name>"` to every device call. If none
  exist, tell the user to run `mikrotik-mcp tui` — never ask for a password in
  chat.
- **The live reference is `mikrotik_help`.** Call it (optionally with `topic`)
  when syntax is unclear or you suspect the tool set changed.
- **Workflow:** `mikrotik_print` (read) → find the item's `.id` → `mikrotik_set`
  / `mikrotik_add` / `mikrotik_remove` / `mikrotik_enable` / `mikrotik_disable`
  / `mikrotik_move`. Never guess an `.id`; read it from a `print` first.
- **Paths** have no leading slash and no `/print`, e.g. `"ip/address"`,
  `"ip/firewall/filter"`, `"system/resource"`.
- **Value coercion in `props{}`/`where{}`:** bool → `yes`/`no`, array → comma
  string, numbers verbatim. For the `mikrotik_command` escape hatch you write
  raw API words yourself (`=key=value`, `?key=value`, `=.id=*1`).
- **Fleet:** `mikrotik_multi_command` runs one command across many profiles
  (`profiles: ["*"]` for all).

## Safety (non-negotiable)

- **Blocked by policy** (will error): `/system/reboot`, `/system/shutdown`,
  `/system/reset-configuration` and any sub-path. Do not try to work around it;
  tell the user these must be done out-of-band.
- **Confirm before destructive changes.** `remove`, `disable`, and firewall /
  address / route edits can cut the device off (especially when you are
  connected through the interface being edited). Summarize the exact change and
  target `.id`, get confirmation, then apply.
- **Never** echo, log, summarize, or commit a password, and never forward
  host/user/password to any web search or cloud tool. Prefer `use_tls=true` for
  any non-loopback host.

## Building / testing this repo

```sh
go build ./...
go test ./...
go build -o mikrotik-mcp ./cmd/mikrotik-mcp
```
