export type CommandCategory = "认证" | "状态" | "Wi-Fi" | "设备" | "网络" | "系统";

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
    category: "认证",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "使用管理密码登录路由器，以 0600 权限缓存 stok，并将密码写入 macOS 钥匙串；已有默认路由器时不改默认，加 --default 才切换。",
    example: "miwifi login --host http://192.168.31.1",
  },
  {
    id: "logout",
    command: "miwifi logout",
    category: "认证",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: false,
    summary: "清除本地会话缓存，可选同时删除 macOS 钥匙串中保存的密码。",
    example: "miwifi logout --clear-keychain",
  },
  {
    id: "status",
    command: "miwifi status",
    category: "状态",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "查看硬件型号、固件版本、工作模式、运行时长、CPU/内存、LAN/WAN IP 与实时及累计流量。",
    example: "miwifi status --json",
  },
  {
    id: "mesh",
    command: "miwifi mesh",
    category: "状态",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "查看主路由与 Mesh 子节点的 IP、在线设备数、链路方式与信号强度。",
    example: "miwifi mesh",
  },
  {
    id: "wifi-list",
    command: "miwifi wifi list",
    category: "Wi-Fi",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "查看 2.4G/5G 频段状态、信道、频宽、发射功率、Wi-Fi 6 及脱敏密码。",
    example: "miwifi wifi list --show-password",
  },
  {
    id: "wifi-set",
    command: "miwifi wifi set",
    category: "Wi-Fi",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: true,
    summary: "按频段增量修改配置，自动保留未改动字段及另一频段的现有参数。",
    example: "miwifi wifi set --band 5g --channel 36 --bandwidth 80 --dry-run",
  },
  {
    id: "wifi-ax",
    command: "miwifi wifi ax",
    category: "Wi-Fi",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "开启或关闭 Wi-Fi 6（802.11ax）模式。",
    example: "miwifi wifi ax on --dry-run",
  },
  {
    id: "devices-list",
    command: "miwifi devices list",
    category: "设备",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "按 IPv4 排序列出在线或全部终端，展示上下行速率、在线时长与外网权限。",
    example: "miwifi devices --all",
  },
  {
    id: "devices-block",
    command: "miwifi devices block",
    category: "设备",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: true,
    summary: "按 MAC、IPv4 或设备名禁止指定终端访问外网。",
    example: "miwifi devices block LivingRoomTV --dry-run",
  },
  {
    id: "devices-unblock",
    command: "miwifi devices unblock",
    category: "设备",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: true,
    summary: "恢复已封禁终端的外网访问权限。",
    example: "miwifi devices unblock LivingRoomTV --yes",
  },
  {
    id: "devices-limit",
    command: "miwifi devices limit",
    category: "设备",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "为指定终端设置 QoS 上行与下行限速上限（单位 KB/s）。",
    example: "miwifi devices limit 192.168.31.42 --up 500 --down 2000 --dry-run",
  },
  {
    id: "devices-unlimit",
    command: "miwifi devices unlimit",
    category: "设备",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "清除指定终端的 QoS 限速规则。",
    example: "miwifi devices unlimit 192.168.31.42 --yes",
  },
  {
    id: "qos",
    command: "miwifi qos",
    category: "设备",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "查看 QoS 总开关、带宽配置与终端限速列表，或直接切换 on/off。",
    example: "miwifi qos status",
  },
  {
    id: "dhcp-list",
    command: "miwifi dhcp list",
    category: "网络",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "查看 DHCP 地址池、租约时长，以及按 IPv4 排序的静态 IP-MAC 绑定表。",
    example: "miwifi dhcp",
  },
  {
    id: "dhcp-bind",
    command: "miwifi dhcp bind",
    category: "网络",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "为指定 MAC 地址添加静态 DHCP IPv4 租约绑定。",
    example: "miwifi dhcp bind --mac AA:BB:CC:DD:EE:01 --ip 192.168.31.50 --name nas --dry-run",
  },
  {
    id: "dhcp-unbind",
    command: "miwifi dhcp unbind",
    category: "网络",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "按 MAC 地址删除已有的静态 DHCP 绑定记录。",
    example: "miwifi dhcp unbind AA:BB:CC:DD:EE:01 --yes",
  },
  {
    id: "nat-list",
    command: "miwifi nat list",
    category: "网络",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "列出已配置的单端口与端口范围 NAT 转发规则。",
    example: "miwifi nat --json",
  },
  {
    id: "nat-add",
    command: "miwifi nat add",
    category: "网络",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "新增单端口或端口范围转发规则，并自动重载防火墙生效。",
    example: "miwifi nat add --name ssh --proto tcp --ip 192.168.31.50 --sport 2222 --dport 22 --dry-run",
  },
  {
    id: "nat-del",
    command: "miwifi nat del",
    category: "网络",
    mode: "write",
    supportsJSON: false,
    supportsDryRun: true,
    summary: "按外部端口与协议删除已配置的 NAT 转发规则。",
    example: "miwifi nat del --port 2222 --proto tcp --yes",
  },
  {
    id: "wan",
    command: "miwifi wan",
    category: "网络",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "查看 WAN 用的是 2.5G 还是 1G 网口、网线是否连接、是否联网；断网时说明原因和下一步。",
    example: "miwifi wan",
  },
  {
    id: "wan-port",
    command: "miwifi wan port",
    category: "网络",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: true,
    summary: "把 WAN 切到指定网口（另一个网口作为 LAN），并等待 WAN 重新联网；网络会中断约 1 分钟。",
    example: "miwifi wan port 2.5G --dry-run",
  },
  {
    id: "logs",
    command: "miwifi logs",
    category: "系统",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "下载路由器日志包，或用 --grep 按时间顺序搜索系统日志；含凭据的行不会输出。断电重启前先拉日志。",
    example: "miwifi logs --grep 'wan state|wanlan_swap' --since 3h",
  },
  {
    id: "reboot",
    command: "miwifi reboot",
    category: "系统",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "触发路由器重启，必须经过交互确认或显式传入 --yes。",
    example: "miwifi reboot --yes",
  },
  {
    id: "mesh-scan",
    command: "miwifi mesh scan",
    category: "状态",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "搜索可加入 Mesh 的节点，信号弱于 -60 dBm 时提示靠近主路由；节点需处于恢复出厂状态。",
    example: "miwifi mesh scan",
  },
  {
    id: "mesh-add",
    command: "miwifi mesh add",
    category: "系统",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: true,
    summary: "把扫描到的节点加入 Mesh 并等待组网完成；5G 关闭或已满 9 个节点时拒绝执行。",
    example: "miwifi mesh add 44:F7:70:28:14:1B --location 书房",
  },
  {
    id: "mesh-reboot",
    command: "miwifi mesh reboot",
    category: "系统",
    mode: "write",
    supportsJSON: true,
    supportsDryRun: true,
    summary: "按名字或 IP 重启单个 Mesh 子节点；子节点有自己的管理密码，可用 --node-password 传入或 --save 存入钥匙串。",
    example: "miwifi mesh reboot xiaomi_plus --dry-run",
  },
  {
    id: "api",
    command: "miwifi api",
    category: "系统",
    mode: "read",
    supportsJSON: true,
    supportsDryRun: false,
    summary: "以 GET 或 POST 直调任意已鉴权的 MiWiFi LuCI API 端点。",
    example: "miwifi api xqnetwork/wan_info",
  },
];

export const LUCI_ENDPOINTS: LuCIEndpoint[] = [
  { id: "init_info", method: "GET", path: "/api/xqsystem/init_info", auth: "public", cliCommand: "status / login", sdkMethod: "Client.InitInfo(ctx)", purpose: "获取硬件型号、固件版本、路由器名与 Mesh 支持状态" },
  { id: "login", method: "POST", path: "/api/xqsystem/login", auth: "public", cliCommand: "login", sdkMethod: "Client.Login(ctx, password)", purpose: "SHA1/SHA256 nonce 挑战认证，返回有效 stok" },
  { id: "status", method: "GET", path: "/api/misystem/status", auth: "stok", cliCommand: "status", sdkMethod: "Client.Status(ctx)", purpose: "获取 CPU 负载、内存占用、运行时长与 WAN 速率流量" },
  { id: "wan_info", method: "GET", path: "/api/xqnetwork/wan_info", auth: "stok", cliCommand: "status", sdkMethod: "Client.WANInfo(ctx)", purpose: "获取 WAN 链路状态、IPv4/IPv6、网关、DNS 与 MTU" },
  { id: "lan_info", method: "GET", path: "/api/xqnetwork/lan_info", auth: "stok", cliCommand: "status", sdkMethod: "Client.LANInfo(ctx)", purpose: "获取 LAN IPv4 网段与 MAC 地址" },
  { id: "get_netmode", method: "GET", path: "/api/xqnetwork/get_netmode", auth: "stok", cliCommand: "status", sdkMethod: "Client.NetMode(ctx)", purpose: "工作模式：0 普通路由器、1 无线中继、2 有线中继、4 Mesh 主路由（已设成中继的节点要恢复出厂才能加入 Mesh）" },
  { id: "lan_dhcp", method: "GET", path: "/api/xqnetwork/lan_dhcp", auth: "stok", cliCommand: "dhcp list", sdkMethod: "Client.LANDHCP(ctx)", purpose: "获取 DHCP 地址池起止范围、租约时长与开关状态" },
  { id: "wifi_detail_all", method: "GET", path: "/api/xqnetwork/wifi_detail_all", auth: "stok", cliCommand: "wifi list", sdkMethod: "Client.WiFiDetailAll(ctx)", purpose: "获取全部频段参数、双频合一、信道、频宽与功率" },
  { id: "set_all_wifi", method: "POST", path: "/api/xqnetwork/set_all_wifi", auth: "stok", cliCommand: "wifi set", sdkMethod: "Client.SetAllWiFi(ctx, form)", purpose: "原子提交合并后的双频 Wi-Fi 完整配置" },
  { id: "set_wifi_ax", method: "POST", path: "/api/xqnetwork/set_wifi_ax", auth: "stok", cliCommand: "wifi ax", sdkMethod: "Client.SetWiFiAX(ctx, enabled)", purpose: "开启或关闭 802.11ax（Wi-Fi 6）" },
  { id: "devicelist", method: "GET", path: "/api/misystem/devicelist", auth: "stok", cliCommand: "devices list", sdkMethod: "Client.Devices(ctx)", purpose: "获取在线及历史终端列表、IP、实时速率与外网权限" },
  { id: "set_mac_filter", method: "GET", path: "/api/xqsystem/set_mac_filter", auth: "stok", cliCommand: "devices block/unblock", sdkMethod: "Client.SetDeviceWANAccess(ctx, mac, allow)", purpose: "允许或禁止指定 MAC 访问外网" },
  { id: "qos_info", method: "GET", path: "/api/misystem/qos_info", auth: "stok", cliCommand: "qos status", sdkMethod: "Client.QoSInfo(ctx)", purpose: "获取 QoS 总开关、线路带宽与终端限速配置" },
  { id: "qos_switch", method: "GET", path: "/api/misystem/qos_switch", auth: "stok", cliCommand: "qos on/off", sdkMethod: "Client.SetQoSSwitch(ctx, on)", purpose: "开启或关闭 QoS 限速引擎" },
  { id: "qos_limits", method: "POST", path: "/api/misystem/qos_limits", auth: "stok", cliCommand: "devices limit", sdkMethod: "Client.SetQoSLimit(ctx, mac, up, down)", purpose: "按 MAC 设置上下行限速上限（KB/s）" },
  { id: "qos_offlimit", method: "GET", path: "/api/misystem/qos_offlimit", auth: "stok", cliCommand: "devices unlimit", sdkMethod: "Client.ClearQoSLimit(ctx, mac)", purpose: "清除指定 MAC 的 QoS 限速规则" },
  { id: "macbind_info", method: "GET", path: "/api/xqnetwork/macbind_info", auth: "stok", cliCommand: "dhcp list", sdkMethod: "Client.MACBindList(ctx)", purpose: "获取静态 DHCP IP-MAC 绑定列表" },
  { id: "mac_bind", method: "POST", path: "/api/xqnetwork/mac_bind", auth: "stok", cliCommand: "dhcp bind", sdkMethod: "Client.MACBind(ctx, entries)", purpose: "写入静态 DHCP IP 绑定" },
  { id: "mac_unbind", method: "POST", path: "/api/xqnetwork/mac_unbind", auth: "stok", cliCommand: "dhcp unbind", sdkMethod: "Client.MACUnbind(ctx, mac)", purpose: "解除指定 MAC 的静态 DHCP 绑定" },
  { id: "portforward", method: "GET", path: "/api/xqnetwork/portforward", auth: "stok", cliCommand: "nat list", sdkMethod: "Client.PortForwardList(ctx, ftype)", purpose: "获取单端口（ftype=1）或端口范围（ftype=2）转发规则" },
  { id: "add_redirect", method: "POST", path: "/api/xqnetwork/add_redirect", auth: "stok", cliCommand: "nat add", sdkMethod: "Client.AddPortForward(...)", purpose: "新增单端口 NAT 转发规则" },
  { id: "add_range_redirect", method: "POST", path: "/api/xqnetwork/add_range_redirect", auth: "stok", cliCommand: "nat add --from --to", sdkMethod: "Client.AddPortRangeForward(...)", purpose: "新增端口范围 NAT 转发规则" },
  { id: "delete_redirect", method: "POST", path: "/api/xqnetwork/delete_redirect", auth: "stok", cliCommand: "nat del", sdkMethod: "Client.DeletePortForward(ctx, port, proto)", purpose: "按外部端口与协议删除 NAT 转发规则" },
  { id: "redirect_apply", method: "GET", path: "/api/xqnetwork/redirect_apply", auth: "stok", cliCommand: "nat apply", sdkMethod: "Client.ApplyPortForward(ctx)", purpose: "重载防火墙使端口转发规则生效" },
  { id: "topo_graph", method: "GET", path: "/api/misystem/topo_graph", auth: "stok", cliCommand: "mesh", sdkMethod: "Client.TopoGraph(ctx)", purpose: "获取主路由与 Mesh 子节点拓扑及信号强度" },
  { id: "scan_mesh_node", method: "GET", path: "/api/xqnetwork/scan_mesh_node", auth: "stok", cliCommand: "mesh scan", sdkMethod: "Client.ScanMeshNodes(ctx)", purpose: "搜索可加入 Mesh 的未配置节点（MAC、SSID、型号、信号）" },
  { id: "add_mesh_node", method: "POST", path: "/api/xqnetwork/add_mesh_node", auth: "stok", cliCommand: "mesh add", sdkMethod: "Client.AddMeshNode(ctx, mac, location)", purpose: "开始把节点加入 Mesh，参数 mac 与 locate（房间名）" },
  { id: "get_addnode_status", method: "GET", path: "/api/xqnetwork/get_addnode_status", auth: "stok", cliCommand: "mesh add", sdkMethod: "Client.MeshAddStatus(ctx, mac)", purpose: "查询添加进度：0 成功、1 连接中、2 同步配置、3 扩展网络、4 失败" },
  { id: "wan_link", method: "GET", path: "/api/xqnetwork/wan_link", auth: "stok", cliCommand: "wan", sdkMethod: "Client.WANLink(ctx)", purpose: "WAN 口是否插着网线（link 1/0）" },
  { id: "get_wan_port_status", method: "GET", path: "/api/xqnetwork/get_wan_port_status", auth: "stok", cliCommand: "wan", sdkMethod: "Client.WANPortConnected(ctx, port)", purpose: "参数 mode=2.5G|1G；该网口承载 WAN 且已联网时返回 code 1，否则 99" },
  { id: "set_wan_lan_swap", method: "POST", path: "/api/xqnetwork/set_wan_lan_swap", auth: "stok", cliCommand: "wan port", sdkMethod: "Client.SetWANPort(ctx, port)", purpose: "参数 mode=2.5G|1G；切换 WAN 网口，网络重启约 1 分钟" },
  { id: "sys_log", method: "GET", path: "/api/misystem/sys_log", auth: "stok", cliCommand: "logs", sdkMethod: "Client.DownloadSystemLog(ctx)", purpose: "打包日志并返回下载路径；日志包含 Wi-Fi 密钥等凭据" },
  { id: "reboot", method: "GET", path: "/api/xqsystem/reboot", auth: "stok", cliCommand: "reboot", sdkMethod: "Client.Reboot(ctx)", purpose: "触发路由器完整重启" },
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
main       studio-gw    RA72      192.168.31.1   9        -         -        书房
mesh-node  studio-east  RD03      192.168.31.57  3        wireless  -62 dBm  客厅`,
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
