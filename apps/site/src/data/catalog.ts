export type CommandCategory = "Auth" | "Inspect" | "Wi-Fi" | "Devices" | "Network" | "System";

export interface CLICommand {
  id: string;
  command: string;
  category: CommandCategory;
  mode: "read" | "write";
  supportsJSON: boolean;
  supportsDryRun: boolean;
  summary: string;
  example: string;
}

export interface LuCIEndpoint {
  id: string;
  method: "GET" | "POST";
  path: string;
  auth: "public" | "stok";
  cliCommand: string;
  sdkMethod: string;
  purpose: string;
}

export interface TerminalSample {
  id: string;
  label: string;
  command: string;
  output: string;
}

export const CLI_COMMANDS: CLICommand[] = [
  {
    id: "login",
    command: "miwifi login",
    category: "Auth",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "Authenticate with router password, cache stok (0600), and save credentials to macOS Keychain.",
    example: "miwifi login --host http://192.168.31.1",
  },
  {
    id: "logout",
    command: "miwifi logout",
    category: "Auth",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: false,
    summary: "Clear cached session token and optionally remove the saved Keychain password.",
    example: "miwifi logout --clear-keychain",
  },
  {
    id: "status",
    command: "miwifi status",
    category: "Inspect",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "Hardware platform, ROM version, uptime, CPU/memory, LAN/WAN IP, and traffic counters.",
    example: "miwifi status --json",
  },
  {
    id: "mesh",
    command: "miwifi mesh",
    category: "Inspect",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "Inspect main router and Mesh leaf nodes with IP, signal strength, and client count.",
    example: "miwifi mesh",
  },
  {
    id: "wifi-list",
    command: "miwifi wifi list",
    category: "Wi-Fi",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "List 2.4G/5G radios, channels, bandwidth, transmit power, Wi-Fi 6, and masked passwords.",
    example: "miwifi wifi list --show-password",
  },
  {
    id: "wifi-set",
    command: "miwifi wifi set",
    category: "Wi-Fi",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: true,
    summary: "Patch a single band or both bands while preserving untouched fields and the other radio.",
    example: "miwifi wifi set --band 5g --channel 36 --bandwidth 80 --dry-run",
  },
  {
    id: "wifi-ax",
    command: "miwifi wifi ax",
    category: "Wi-Fi",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "Toggle Wi-Fi 6 (802.11ax) mode on or off.",
    example: "miwifi wifi ax on --dry-run",
  },
  {
    id: "devices-list",
    command: "miwifi devices list",
    category: "Devices",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "List online or all known clients sorted by IPv4 with speed, uptime, and WAN status.",
    example: "miwifi devices --all",
  },
  {
    id: "devices-block",
    command: "miwifi devices block",
    category: "Devices",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: true,
    summary: "Revoke WAN internet access by MAC, IPv4, or device name.",
    example: "miwifi devices block LivingRoomTV --dry-run",
  },
  {
    id: "devices-unblock",
    command: "miwifi devices unblock",
    category: "Devices",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: true,
    summary: "Restore WAN internet access for a previously blocked client.",
    example: "miwifi devices unblock LivingRoomTV --yes",
  },
  {
    id: "devices-limit",
    command: "miwifi devices limit",
    category: "Devices",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "Apply per-device QoS upload and download limits in KB/s.",
    example: "miwifi devices limit 192.168.31.42 --up 500 --down 2000 --dry-run",
  },
  {
    id: "devices-unlimit",
    command: "miwifi devices unlimit",
    category: "Devices",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "Remove per-device QoS bandwidth limits.",
    example: "miwifi devices unlimit 192.168.31.42 --yes",
  },
  {
    id: "qos",
    command: "miwifi qos",
    category: "Devices",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "Inspect QoS switch, bandwidth caps, and active per-device limits, or toggle on/off.",
    example: "miwifi qos status",
  },
  {
    id: "dhcp-list",
    command: "miwifi dhcp list",
    category: "Network",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "Show DHCP address pool, lease duration, and static IP-to-MAC bindings sorted by IPv4.",
    example: "miwifi dhcp",
  },
  {
    id: "dhcp-bind",
    command: "miwifi dhcp bind",
    category: "Network",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "Add a static DHCP IPv4 reservation for a MAC address.",
    example: "miwifi dhcp bind --mac AA:BB:CC:DD:EE:01 --ip 192.168.31.50 --name nas --dry-run",
  },
  {
    id: "dhcp-unbind",
    command: "miwifi dhcp unbind",
    category: "Network",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "Delete a static DHCP reservation by MAC address.",
    example: "miwifi dhcp unbind AA:BB:CC:DD:EE:01 --yes",
  },
  {
    id: "nat-list",
    command: "miwifi nat list",
    category: "Network",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "List configured single-port and port-range NAT forwarding rules.",
    example: "miwifi nat --json",
  },
  {
    id: "nat-add",
    command: "miwifi nat add",
    category: "Network",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "Add a single-port or port-range forwarding rule and reload the firewall.",
    example: "miwifi nat add --name ssh --proto tcp --ip 192.168.31.50 --sport 2222 --dport 22 --dry-run",
  },
  {
    id: "nat-del",
    command: "miwifi nat del",
    category: "Network",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "Remove an existing NAT port forwarding rule by external port and protocol.",
    example: "miwifi nat del --port 2222 --proto tcp --yes",
  },
  {
    id: "reboot",
    command: "miwifi reboot",
    category: "System",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "Trigger a router reboot with explicit confirmation or --yes.",
    example: "miwifi reboot --yes",
  },
  {
    id: "api",
    command: "miwifi api",
    category: "System",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "Call any authenticated MiWiFi LuCI API endpoint directly with GET or POST parameters.",
    example: "miwifi api xqnetwork/wan_info",
  },
];

export const LUCI_ENDPOINTS: LuCIEndpoint[] = [
  { id: "init_info", method: "GET", path: "/api/xqsystem/init_info", auth: "public", cliCommand: "status / login", sdkMethod: "Client.InitInfo(ctx)", purpose: "Hardware platform, ROM version, router name, Mesh support" },
  { id: "login", method: "POST", path: "/api/xqsystem/login", auth: "public", cliCommand: "login", sdkMethod: "Client.Login(ctx, password)", purpose: "SHA1/SHA256 nonce challenge returning active stok" },
  { id: "status", method: "GET", path: "/api/misystem/status", auth: "stok", cliCommand: "status", sdkMethod: "Client.Status(ctx)", purpose: "CPU load, memory usage, uptime, WAN speeds and totals" },
  { id: "wan_info", method: "GET", path: "/api/xqnetwork/wan_info", auth: "stok", cliCommand: "status", sdkMethod: "Client.WANInfo(ctx)", purpose: "WAN link state, IPv4/IPv6, gateway, DNS, MTU" },
  { id: "lan_info", method: "GET", path: "/api/xqnetwork/lan_info", auth: "stok", cliCommand: "status", sdkMethod: "Client.LANInfo(ctx)", purpose: "LAN IPv4 subnet and MAC address" },
  { id: "lan_dhcp", method: "GET", path: "/api/xqnetwork/lan_dhcp", auth: "stok", cliCommand: "dhcp list", sdkMethod: "Client.LANDHCP(ctx)", purpose: "DHCP pool start/limit, lease duration, enabled state" },
  { id: "wifi_detail_all", method: "GET", path: "/api/xqnetwork/wifi_detail_all", auth: "stok", cliCommand: "wifi list", sdkMethod: "Client.WiFiDetailAll(ctx)", purpose: "All radio bands, BSD smart connect, channel, bandwidth, power" },
  { id: "set_all_wifi", method: "POST", path: "/api/xqnetwork/set_all_wifi", auth: "stok", cliCommand: "wifi set", sdkMethod: "Client.SetAllWiFi(ctx, form)", purpose: "Atomically update merged dual-band Wi-Fi configuration" },
  { id: "set_wifi_ax", method: "POST", path: "/api/xqnetwork/set_wifi_ax", auth: "stok", cliCommand: "wifi ax", sdkMethod: "Client.SetWiFiAX(ctx, enabled)", purpose: "Toggle 802.11ax (Wi-Fi 6) radio capability" },
  { id: "devicelist", method: "GET", path: "/api/misystem/devicelist", auth: "stok", cliCommand: "devices list", sdkMethod: "Client.Devices(ctx)", purpose: "Connected and offline clients with IP, speed, WAN authority" },
  { id: "set_mac_filter", method: "GET", path: "/api/xqsystem/set_mac_filter", auth: "stok", cliCommand: "devices block/unblock", sdkMethod: "Client.SetDeviceWANAccess(ctx, mac, allow)", purpose: "Allow or block WAN access for a client MAC" },
  { id: "qos_info", method: "GET", path: "/api/misystem/qos_info", auth: "stok", cliCommand: "qos status", sdkMethod: "Client.QoSInfo(ctx)", purpose: "QoS master switch, line speed, and per-device limits" },
  { id: "qos_switch", method: "GET", path: "/api/misystem/qos_switch", auth: "stok", cliCommand: "qos on/off", sdkMethod: "Client.SetQoSSwitch(ctx, on)", purpose: "Enable or disable QoS engine" },
  { id: "qos_limits", method: "POST", path: "/api/misystem/qos_limits", auth: "stok", cliCommand: "devices limit", sdkMethod: "Client.SetQoSLimit(ctx, mac, up, down)", purpose: "Set per-device upload/download ceiling in KB/s" },
  { id: "qos_offlimit", method: "GET", path: "/api/misystem/qos_offlimit", auth: "stok", cliCommand: "devices unlimit", sdkMethod: "Client.ClearQoSLimit(ctx, mac)", purpose: "Clear per-device QoS ceiling" },
  { id: "macbind_info", method: "GET", path: "/api/xqnetwork/macbind_info", auth: "stok", cliCommand: "dhcp list", sdkMethod: "Client.MACBindList(ctx)", purpose: "List DHCP static IP-to-MAC leases" },
  { id: "mac_bind", method: "POST", path: "/api/xqnetwork/mac_bind", auth: "stok", cliCommand: "dhcp bind", sdkMethod: "Client.MACBind(ctx, entries)", purpose: "Create static DHCP lease bindings" },
  { id: "mac_unbind", method: "POST", path: "/api/xqnetwork/mac_unbind", auth: "stok", cliCommand: "dhcp unbind", sdkMethod: "Client.MACUnbind(ctx, mac)", purpose: "Remove a static DHCP lease binding" },
  { id: "portforward", method: "GET", path: "/api/xqnetwork/portforward", auth: "stok", cliCommand: "nat list", sdkMethod: "Client.PortForwardList(ctx, ftype)", purpose: "List single-port (ftype=1) or range (ftype=2) NAT rules" },
  { id: "add_redirect", method: "POST", path: "/api/xqnetwork/add_redirect", auth: "stok", cliCommand: "nat add", sdkMethod: "Client.AddPortForward(...)", purpose: "Add single-port NAT forwarding rule" },
  { id: "add_range_redirect", method: "POST", path: "/api/xqnetwork/add_range_redirect", auth: "stok", cliCommand: "nat add --from --to", sdkMethod: "Client.AddPortRangeForward(...)", purpose: "Add port-range NAT forwarding rule" },
  { id: "delete_redirect", method: "POST", path: "/api/xqnetwork/delete_redirect", auth: "stok", cliCommand: "nat del", sdkMethod: "Client.DeletePortForward(ctx, port, proto)", purpose: "Delete NAT forwarding rule by external port and proto" },
  { id: "redirect_apply", method: "GET", path: "/api/xqnetwork/redirect_apply", auth: "stok", cliCommand: "nat apply", sdkMethod: "Client.ApplyPortForward(ctx)", purpose: "Reload firewall to apply staged NAT changes" },
  { id: "topo_graph", method: "GET", path: "/api/misystem/topo_graph", auth: "stok", cliCommand: "mesh", sdkMethod: "Client.TopoGraph(ctx)", purpose: "Main router and Mesh leaf topology with signal strength" },
  { id: "reboot", method: "GET", path: "/api/xqsystem/reboot", auth: "stok", cliCommand: "reboot", sdkMethod: "Client.Reboot(ctx)", purpose: "Trigger a full router reboot" },
];

export const TERMINAL_SAMPLES: TerminalSample[] = [
  {
    id: "status",
    label: "status",
    command: "miwifi status",
    output: `Router:    studio-gw (http://192.168.31.1)
Hardware:  RA72 / ROM 1.0.122 (release)
Uptime:    100d 1h 47m
CPU:       2 cores @ 1000MHz (load 0.04)
Memory:    56% of 512MB DDR3
Devices:   12 online / 48 total
LAN:       192.168.31.1 (64:64:4A:00:11:22)
WAN:       192.168.0.2 (dhcp, gw 192.168.0.1, dns 192.168.0.1, mtu 1500)
Speed:     down 286.5 KB/s  up 1.20 MB/s
Traffic:   down 10.00 TB  up 5.27 TB`,
  },
  {
    id: "wifi",
    label: "wifi",
    command: "miwifi wifi",
    output: `Smart Connect (BSD): true
BAND  STATE  SSID       PASSWORD    ENC   CH   BW   TXPWR  HIDDEN  AX
2.4G  on     StudioNet  st******42  psk2  11   20M  max    no      on
5G    on     StudioNet  st******42  psk2  149  80M  max    no      on`,
  },
  {
    id: "devices",
    label: "devices",
    command: "miwifi devices",
    output: `NAME           IP              MAC                STATE   WAN    DOWN        UP         ONLINE
nas            192.168.31.10   90:09:D0:00:00:10  online  allow  539 B/s     934 B/s    57d 8h
workstation    192.168.31.20   84:2F:57:00:00:20  online  allow  233.8 KB/s  1.13 MB/s  4h 12m
build-node     192.168.31.30   20:A5:CB:00:00:30  online  allow  1.0 KB/s    7.0 KB/s   12d 3h
home-speaker   192.168.31.41   F0:B3:EC:00:00:41  online  allow  65 B/s      65 B/s     11m`,
  },
  {
    id: "dhcp",
    label: "dhcp",
    command: "miwifi dhcp",
    output: `DHCP Server: enabled (LAN 192.168.31.1, pool .100-.199, lease 720m)
IP             MAC                NAME
192.168.31.10  90:09:D0:00:00:10  nas
192.168.31.20  84:2F:57:00:00:20  workstation
192.168.31.30  20:A5:CB:00:00:30  build-node`,
  },
  {
    id: "mesh",
    label: "mesh",
    command: "miwifi mesh",
    output: `ROLE       NAME         HARDWARE  IP             ONLINES  LINK      SIGNAL   LOCALE
main       studio-gw    RA72      192.168.31.1   9        -         -        Office
mesh-node  studio-east  RD03      192.168.31.57  3        wireless  -62 dBm  Living`,
  },
];

export async function fetchCommandsCatalog(): Promise<CLICommand[]> {
  return CLI_COMMANDS;
}

export async function fetchLuCIEndpoints(): Promise<LuCIEndpoint[]> {
  return LUCI_ENDPOINTS;
}

export async function fetchTerminalSamples(): Promise<TerminalSample[]> {
  return TERMINAL_SAMPLES;
}
