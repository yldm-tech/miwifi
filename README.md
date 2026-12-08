<p align="center">
  <img src="assets/logo.svg" alt="miwifi logo" width="88" height="88" />
</p>

<h1 align="center">miwifi</h1>

<p align="center">
  A Go monorepo for managing Xiaomi MiWiFi routers via their LuCI JSON API.<br/>
  <a href="https://yldm-tech.github.io/miwifi/">Website &amp; Command Builder</a>
</p>

## Layout

```text
miwifi/
├── DESIGN.md
├── go.work
├── Makefile
├── assets/
│   ├── logo.svg      # Primary square brand mark
│   └── logo-mark.svg # Monochrome transparent symbol
├── apps/
│   ├── cli/          # miwifi CLI (cmd/miwifi + internal/cli)
│   └── site/         # TanStack Start website (Router, Query, Table, Form)
└── packages/
    └── miwifi/       # Reusable zero-dependency Go client and config/Keychain helpers
```

## Build & Install

```bash
make install          # installs to ~/.local/bin/miwifi
make test             # runs tests across all workspace modules
make vet              # runs go vet across all workspace modules
make site-dev         # runs the TanStack Start website locally
make site-build       # prerenders the TanStack Start website
```

## Authentication

```bash
miwifi login --host http://192.168.31.1
```

On macOS, `miwifi login` stores the admin password in Keychain (`miwifi-cli`), caches the active LuCI `stok` per router address (`0600`), and automatically re-authenticates when a session expires. You can also pass `MIWIFI_HOST`, `MIWIFI_PASSWORD`, or `MIWIFI_STOK` via environment variables.

## Scripts and agents

The CLI never waits on input it cannot get. When stdin has no answer (closed, or not a terminal with nothing piped in), a confirmation fails with `confirmation_required` instead of counting as "no", and a password prompt fails with `auth_required` instead of trying an empty password. Typed or piped answers still work, and an explicit `n` still prints `Aborted.` and exits 0.

For unattended use, pass `--yes` for writes (or `--dry-run` to preview), keep passwords in the Keychain (`miwifi login`, `miwifi mesh reboot --save`) or pass them with `MIWIFI_PASSWORD` / `MIWIFI_NODE_PASSWORD`, and add `--json`. With `--json`, a failure is printed to stdout as `{"ok": false, "error": {"code", "message", "hint"}}`.

| Exit | Code | Meaning |
| --- | --- | --- |
| 0 | | Success, or an explicit `n` at a confirmation |
| 1 | `error` | Any other failure, including a router API error |
| 2 | `usage` | Unknown command or wrong arguments |
| 3 | `confirmation_required` | A write needs `--yes` |
| 4 | `auth_required`, `auth_failed` | No usable session or password, or the router rejected the password |
| 5 | `router_unreachable` | The router timed out or refused the connection; safe to retry read commands |
| 6 | `outcome_unknown` | A write was sent but its result could not be confirmed (for example a Mesh join whose status polls timed out and whose node is not yet in the topology); check state before retrying |

## Commands

- `miwifi status [--json]` — Hardware, uptime, CPU/memory, WAN/LAN, and traffic stats
- `miwifi wifi [list] [--show-password] [--json]` — Inspect 2.4G/5G Wi-Fi bands
- `miwifi wifi set --band 2g|5g|all [--ssid ...] [--password ...] [--channel ...] [--bandwidth ...] [--txpwr min|mid|max] [--hidden true|false] [--on true|false] [--bsd true|false] [--dry-run] [--yes]`
- `miwifi wifi ax <on|off> [--dry-run] [--yes]` — Toggle Wi-Fi 6 (802.11ax)
- `miwifi devices [list] [--all] [--json]` — List connected/known devices
- `miwifi devices block|unblock <mac|ip|name> [--dry-run] [--yes]`
- `miwifi devices limit <mac|ip|name> --up <KB/s> --down <KB/s> [--dry-run] [--yes]`
- `miwifi devices unlimit <mac|ip|name> [--dry-run] [--yes]`
- `miwifi qos [status|on|off]`
- `miwifi dhcp [list] [--json]` — DHCP pool and static IP bindings
- `miwifi dhcp bind --mac <MAC> --ip <IP> [--name <name>] [--dry-run] [--yes]`
- `miwifi dhcp unbind <MAC> [--dry-run] [--yes]`
- `miwifi nat [list] [--json]` — Port forwarding rules (single port and port range)
- `miwifi nat add --name <name> --proto tcp|udp|both --ip <lan-ip> (--sport <ext> --dport <int> | --from <start> --to <end>) [--apply] [--dry-run] [--yes]`
- `miwifi nat del --port <ext-port> --proto tcp|udp|both [--apply] [--dry-run] [--yes]`
- `miwifi mesh [--json]` — Mesh topology and leaf nodes
- `miwifi mesh scan [--json]` — Search for nodes that can join this Mesh network (a node shows up only while factory reset and near the main router; a scan takes about 10 seconds)
- `miwifi mesh add <mac|ssid> [--location <room>] [--dry-run] [--yes] [--no-wait] [--timeout 5m]` — Add a scanned node and wait until it joins. Status polls that time out while the router restarts its Wi-Fi are retried; if no final status arrives, the topology decides, and an unconfirmed join exits 6 (`outcome_unknown`) rather than reporting a failure. After the join the main router's WAN link is checked and a warning is printed if it is down. Like the router web UI, it refuses while 5G is off or 9 nodes are already added; `--location` is one of 客厅, 主卧, 次卧, 书房, 厨房, 办公室, 地下室, 卫生间, 阁楼, 阳台, 餐厅
- `miwifi mesh reboot <name|ip> [--node-password <pwd>] [--save] [--dry-run] [--yes]` — Reboot one Mesh node. The main router has no API for this, so the command finds the node in the topology and logs in to the node itself; a node keeps its own admin password, read from `--node-password`, `MIWIFI_NODE_PASSWORD`, the Keychain entry for the node's address (`--save` stores it there), or a prompt
- `miwifi reboot [--yes]` — Reboot the router
- `miwifi api [--method GET|POST] <path> [key=value ...]` — Call any LuCI API endpoint directly
