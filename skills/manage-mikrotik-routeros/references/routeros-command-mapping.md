# RouterOS CLI and API mapping

Use this reference to convert RouterOS CLI concepts into `mikrotik-mcp` calls. The MCP server talks to the RouterOS binary API, whose commands closely follow the CLI hierarchy but use API sentences and words rather than terminal input.

Official references:

- [RouterOS Command Line Interface](https://help.mikrotik.com/docs/spaces/ROS/pages/328134/Command+Line+Interface)
- [RouterOS API manual](https://manual.mikrotik.com/docs/developer-guides/api/)

## Path conversion

RouterOS menus are hierarchical. CLI path words may be separated by spaces or slashes, but API command paths use slash-separated full names.

| CLI | MCP operation | Effective API command |
| --- | --- | --- |
| `/interface print` | `mikrotik_print path="interface"` | `/interface/print` |
| `/ip address print` | `mikrotik_print path="ip/address"` | `/ip/address/print` |
| `/ip address add ...` | `mikrotik_add path="ip/address"` | `/ip/address/add` |
| `/ip route set ...` | `mikrotik_set path="ip/route"` | `/ip/route/set` |
| `/ip firewall filter remove ...` | `mikrotik_remove path="ip/firewall/filter"` | `/ip/firewall/filter/remove` |
| `/interface ethernet monitor ... once` | `mikrotik_command` | `/interface/ethernet/monitor` |

Use full names even when an abbreviated CLI form would be accepted interactively. Do not include `/print`, `/add`, `/set`, `/remove`, `/enable`, `/disable`, or `/move` in a convenience tool's `path`.

## Choose the tool

| Intent | Tool | Important arguments |
| --- | --- | --- |
| List or inspect | `mikrotik_print` | `path`, optional equality `where`, optional `proplist` |
| Add an item | `mikrotik_add` | `path`, `props` |
| Change an item | `mikrotik_set` | `path`, `id` containing a stable `.id`, `props` |
| Remove an item | `mikrotik_remove` | `path`, `id` containing a stable `.id` |
| Enable or disable | `mikrotik_enable` / `mikrotik_disable` | `path`, `id` containing a stable `.id` |
| Reorder a rule | `mikrotik_move` | `path`, `id`, optional `destination`; both values are stable `.id`s |
| Unsupported or advanced command | `mikrotik_command` | full API `command`, raw `words` |
| Same command on many profiles | `mikrotik_multi_command` | `profiles`, full API `command`, raw `words` |

JSON booleans in `props` and `where` become RouterOS `yes`/`no`. Arrays become comma-separated values. Use strings for RouterOS units and compound values such as `"10M"`, `"30s"`, or `"192.0.2.1/24"`.

## Item identity

CLI row numbers are session-local and can change after another `print`. Prefer a stable item name when RouterOS supports it. For list mutations through this MCP, first call `mikrotik_print` and use the returned `.id` such as `*3`. The dedicated mutation tools name this input argument `id`, so pass `{"id":"*3"}` rather than `{ ".id":"*3" }`. Re-read immediately before high-impact changes if concurrent administrators may be editing the router.

## Raw API words

The first word of an API sentence is the command. Additional words commonly use these forms:

- `=name=value` sets an argument or property.
- `=.id=*3` identifies an item when using a raw command.
- `=numbers=ether1` selects an item for commands such as monitor.
- `=.proplist=name,running,disabled` limits properties returned by `print`.
- `?name=value` adds an equality query to `print`.
- `?#...` combines query results with API stack operations.

Only API `print` handles query words. The CLI `where` expression is not sent literally through the binary API. Use `mikrotik_print.where` for simple equality filters and `mikrotik_command` for advanced queries.

Examples:

```text
mikrotik_print path="interface" proplist=[".id","name","type","running","disabled"]

mikrotik_command command="/ip/route/print" words=["?dst-address=0.0.0.0/0","=.proplist=.id,dst-address,gateway,active"]

mikrotik_command command="/interface/print" words=["?type=ether","?type=vlan","?#|","=.proplist=.id,name,type,running"]

mikrotik_command command="/interface/ethernet/monitor" words=["=numbers=ether1","=once="]
```

Query word order is significant. RouterOS API queries do not support regular expressions; do not translate CLI `~` matching into an API query.

## Common workflows

### Set an address comment

1. Print `ip/address` filtered by the exact address or interface.
2. Read the matching `.id`; stop if more than one plausible record remains.
3. Call `mikrotik_set` with that `.id` and `props: {"comment":"..."}`.
4. Print the item again to verify the comment.

### Add an ordered firewall rule

1. Print `ip/firewall/filter` with `.id`, `chain`, match properties, `action`, `comment`, and `disabled`.
2. Check for an equivalent rule to avoid duplicates.
3. Add the rule with a distinctive comment.
4. If necessary, call `mikrotik_move` with the new `.id` and the destination `.id`.
5. Print the surrounding rules to verify order and enabled state.

### Handle errors

RouterOS returns `!trap` for failed API sentences. Treat the surfaced message as a failed operation. Do not assume a timeout means the write did not occur; inspect the current state before retrying.
