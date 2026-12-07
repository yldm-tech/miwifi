# miwifi

A zero-dependency Go CLI for managing Xiaomi MiWiFi routers via their LuCI JSON API.

## Install

```bash
go install github.com/yldm-tech/miwifi/cmd/miwifi@latest
```

Or build locally:

```bash
go build -o ~/.local/bin/miwifi ./cmd/miwifi
```

## Authentication

```bash
miwifi login --host http://192.168.31.1
```

On macOS, `miwifi login` stores the admin password in Keychain (`miwifi-cli`), caches the active LuCI `stok` (`0600`), and automatically re-authenticates when a session expires. You can also pass `MIWIFI_HOST`, `MIWIFI_PASSWORD`, or `MIWIFI_STOK` via environment variables.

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
- `miwifi reboot [--yes]` — Reboot the router
- `miwifi api [--method GET|POST] <path> [key=value ...]` — Call any LuCI API endpoint directly
