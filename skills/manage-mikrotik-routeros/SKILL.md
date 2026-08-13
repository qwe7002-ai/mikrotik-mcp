---
name: manage-mikrotik-routeros
description: Inspect, troubleshoot, and safely configure MikroTik RouterOS devices with the mikrotik-mcp tools. Use for RouterOS interfaces, IP addresses, routes, firewall/NAT/mangle rules, DHCP, queues, device health, connection profiles, raw RouterOS API commands, or coordinated operations across multiple MikroTik devices.
---

# Manage MikroTik RouterOS

Operate RouterOS through the bundled `mikrotik-mcp` server. Translate CLI-style requests into structured API operations, minimize configuration changes, and verify the resulting device state.

## Establish the target

1. Call `mikrotik_profiles` to list saved profiles. Prefer a profile over inline credentials.
2. If the intended profile is ambiguous, ask which named profile to use.
3. Call `mikrotik_test_connection` before the first device operation when connectivity or credentials have not already been verified in the current task.
4. If no profile exists, direct the user to enter credentials locally with `mikrotik-mcp tui`; when running from this repository, they can use `go run ./cmd/mikrotik-mcp tui`. Do not ask them to paste a password into chat.

Pass the selected `profile` to every subsequent device tool. Never echo, summarize, log, commit, or send credentials to another service. Recommend API-SSL/TLS for non-loopback devices.

## Translate RouterOS commands

Read [references/routeros-command-mapping.md](references/routeros-command-mapping.md) when translating a CLI command, building raw API words, using a complex print query, or choosing among the MCP tools.

Use full menu and property names; do not carry CLI abbreviations into API calls. Remove the leading slash and terminal command from convenience-tool paths:

- CLI `/system resource print` -> `mikrotik_print` with `path: "system/resource"`.
- CLI `/ip address add address=192.0.2.1/24 interface=ether2` -> `mikrotik_add` with `path: "ip/address"` and matching `props`.
- CLI `/ip firewall filter disable <item>` -> resolve the item `.id`, then call `mikrotik_disable` with `path: "ip/firewall/filter"` and `id: "<returned .id>"`.

Prefer `mikrotik_print`, `mikrotik_add`, `mikrotik_set`, `mikrotik_remove`, `mikrotik_enable`, `mikrotik_disable`, and `mikrotik_move` over `mikrotik_command`. Use `mikrotik_command` only for RouterOS operations that lack a dedicated wrapper or need advanced API query words.

## Inspect before changing

1. Read the relevant menu with `mikrotik_print`; limit large results with `where` and `proplist`.
2. Identify existing records by stable names when the menu supports them, otherwise use the API `.id` returned by `print`. Never guess an `.id` or reuse a CLI row number.
3. Compare the current state with the requested state and make only the necessary change.
4. For firewall, NAT, mangle, and queue rules, inspect surrounding order. Use `mikrotik_move` when placement affects behavior.

For dedicated mutation tools, the JSON argument key is `id`, while its value is the returned RouterOS `.id`: use `{"id":"*3"}`, never `{ ".id":"*3" }`. In a `mikrotik_print.where` filter, `.id` remains a RouterOS property name and may be written as `{ ".id":"*3" }`.

If a request is only to inspect, explain, diagnose, or review, do not mutate the router.

## Apply changes safely

Treat removal, disabling, firewall/NAT edits, address/route changes, service changes, and fleet-wide writes as connectivity-impacting. Before executing one of these operations, state the target profile, menu path, item identity, intended new value or deletion, and likely impact; obtain confirmation unless the user has already explicitly approved that exact change.

Do not work around the server policy that blocks `/system/reboot`, `/system/shutdown`, and `/system/reset-configuration`. Tell the user to perform such lifecycle operations out of band.

For multiple devices, use `mikrotik_multi_command` for the same operation across saved profiles. Default to read-only fleet operations. Require explicit confirmation for a fleet-wide write and report each device's success or failure separately.

## Verify and report

After a write, read the affected menu again and verify the requested property, presence, absence, enabled state, or rule position. Do not blindly retry a failed write; inspect the RouterOS error and current state first.

Report:

- the profile and menu path affected;
- the previous and resulting state, omitting secrets;
- the verification result;
- any per-device error or remaining risk.

Call `mikrotik_help` when the live tool set, server policy, or accepted syntax is unclear; treat its output as authoritative for this installed server version.
