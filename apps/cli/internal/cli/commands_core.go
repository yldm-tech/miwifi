package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"sort"
	"strings"

	"github.com/yldm-tech/miwifi/packages/miwifi"
	"github.com/yldm-tech/miwifi/packages/miwifi/config"
)

func (a *App) bindCommonFlags(fs *flag.FlagSet) {
	fs.BoolVar(&a.JSON, "json", a.JSON, "output JSON")
}

func (a *App) cmdLogin(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	host := fs.String("host", a.Host, "router URL")
	password := fs.String("password", a.Password, "router admin password")
	save := fs.Bool("save", runtime.GOOS == "darwin", "save password to macOS Keychain")
	makeDefault := fs.Bool("default", false, "make this host the default for later commands (automatic when no default is configured yet)")
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	targetHost := config.NormalizeHost(*host)
	pwd := *password
	if pwd == "" {
		var err error
		pwd, err = a.readPasswordPrompt(fmt.Sprintf("Password for %s: ", targetHost), "pass --password or set MIWIFI_PASSWORD")
		if err != nil {
			return err
		}
	}
	if pwd == "" {
		return errors.New("password cannot be empty")
	}

	client := miwifi.NewClient(targetHost, "")
	tok, err := client.Login(ctx, pwd)
	if err != nil {
		return err
	}
	if err := config.SaveSession(targetHost, tok); err != nil {
		return fmt.Errorf("save session: %w", err)
	}
	prev, _ := config.Load()
	setDefault := *makeDefault || !config.HasConfig() || prev.Host == targetHost
	if setDefault {
		if err := config.Save(config.Config{Host: targetHost}); err != nil {
			return fmt.Errorf("save config: %w", err)
		}
	}

	savedKeychain := false
	if *save {
		if err := config.SavePassword(targetHost, pwd); err != nil {
			fmt.Fprintf(a.Err, "warning: %v\n", err)
		} else {
			savedKeychain = true
		}
	}

	info, _ := client.InitInfo(ctx)
	if a.JSON {
		return a.writeJSON(map[string]any{
			"host":           targetHost,
			"authenticated":  true,
			"saved_keychain": savedKeychain,
			"default_host":   setDefault,
			"init_info":      info,
		})
	}
	model := ""
	if info != nil {
		model = fmt.Sprintf(" (%s / ROM %s)", info.Hardware, info.ROMVersion)
	}
	fmt.Fprintf(a.Out, "Logged in to %s%s\n", targetHost, model)
	if savedKeychain {
		fmt.Fprintf(a.Out, "Password saved to macOS Keychain; session cached.\n")
	} else {
		fmt.Fprintf(a.Out, "Session cached.\n")
	}
	if !setDefault {
		fmt.Fprintf(a.Out, "Default host is still %s; pass --default to switch, or --host %s per command.\n", prev.Host, targetHost)
	}
	return nil
}

func (a *App) cmdLogout(args []string) error {
	fs := flag.NewFlagSet("logout", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	clearKeychain := fs.Bool("clear-keychain", false, "also delete saved password from macOS Keychain")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if err := config.ClearSession(a.Host); err != nil {
		return err
	}
	if *clearKeychain {
		if err := config.DeletePassword(a.Host); err != nil {
			return err
		}
		fmt.Fprintf(a.Out, "Cleared session cache and Keychain entry for %s\n", a.Host)
		return nil
	}
	fmt.Fprintf(a.Out, "Cleared session cache for %s\n", a.Host)
	return nil
}

func (a *App) cmdStatus(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	client := a.newClient()
	initInfo, _ := client.InitInfo(ctx)
	st, err := client.Status(ctx)
	if err != nil {
		return err
	}
	wan, _ := client.WANInfo(ctx)
	lan, _ := client.LANInfo(ctx)
	mode, modeErr := client.NetMode(ctx)

	if a.JSON {
		out := map[string]any{
			"host":   a.Host,
			"init":   initInfo,
			"status": st,
			"wan":    wan,
			"lan":    lan,
		}
		if modeErr == nil {
			out["netmode"] = int(mode)
			out["mode"] = mode.String()
		}
		return a.writeJSON(out)
	}

	w := a.newTabWriter()
	name := a.Host
	if initInfo != nil && initInfo.RouterName != "" {
		name = fmt.Sprintf("%s (%s)", initInfo.RouterName, a.Host)
	}
	fmt.Fprintf(w, "Router:\t%s\n", name)
	fmt.Fprintf(w, "Hardware:\t%s / ROM %s (%s)\n", st.Hardware.Platform, st.Hardware.Version, st.Hardware.Channel)
	if modeErr == nil {
		fmt.Fprintf(w, "Mode:\t%s\n", mode)
	}
	fmt.Fprintf(w, "Uptime:\t%s\n", formatDurationSeconds(float64(st.UpTime)))
	fmt.Fprintf(w, "CPU:\t%d cores @ %s (load %.2f)\n", st.CPU.Core, st.CPU.Hz, float64(st.CPU.Load))
	fmt.Fprintf(w, "Memory:\t%.0f%% of %s %s\n", float64(st.Mem.Usage)*100, st.Mem.Total, st.Mem.Type)
	fmt.Fprintf(w, "Devices:\t%d online / %d total\n", st.Count.Online, st.Count.All)
	if lan != nil && len(lan.Info.IPv4) > 0 {
		fmt.Fprintf(w, "LAN:\t%s (%s)\n", lan.Info.IPv4[0].IP, lan.Info.MAC)
	}
	if wan != nil {
		wanIP := "-"
		if len(wan.Info.IPv4) > 0 {
			wanIP = wan.Info.IPv4[0].IP
		}
		fmt.Fprintf(w, "WAN:\t%s (%s, gw %s, dns %s, mtu %d)\n",
			wanIP, wan.Info.Details.WANType, wan.Info.GateWay, wan.Info.DNSAddrs, int64(wan.Info.MTU))
	}
	fmt.Fprintf(w, "Speed:\tdown %s  up %s\n", formatSpeed(int64(st.WAN.DownSpeed)), formatSpeed(int64(st.WAN.UpSpeed)))
	fmt.Fprintf(w, "Traffic:\tdown %s  up %s\n", formatBytes(int64(st.WAN.Download)), formatBytes(int64(st.WAN.Upload)))
	return w.Flush()
}

func (a *App) cmdWiFi(ctx context.Context, args []string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return a.cmdWiFiList(ctx, args)
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "list", "ls", "show":
		return a.cmdWiFiList(ctx, rest)
	case "set":
		return a.cmdWiFiSet(ctx, rest)
	case "ax":
		return a.cmdWiFiAX(ctx, rest)
	case "help", "-h", "--help":
		fmt.Fprintln(a.Out, `Usage:
  miwifi wifi [list] [--show-password] [--json]
  miwifi wifi set --band 2g|5g|all [--ssid <name>] [--password <pwd>] [--encryption <enc>]
                  [--channel <ch>] [--bandwidth <bw>] [--txpwr min|mid|max]
                  [--hidden true|false] [--on true|false] [--bsd true|false]
                  [--dry-run] [--yes]
  miwifi wifi ax <on|off> [--dry-run] [--yes]`)
		return nil
	default:
		return usageError(fmt.Sprintf("unknown wifi subcommand %q (use list, set, or ax)", sub))
	}
}

func (a *App) cmdWiFiList(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("wifi list", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	showPwd := fs.Bool("show-password", false, "show plaintext Wi-Fi passwords")
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	client := a.newClient()
	detail, err := client.WiFiDetailAll(ctx)
	if err != nil {
		return err
	}

	if a.JSON {
		if !*showPwd {
			cp := *detail
			cp.Info = append([]miwifi.WiFiBand(nil), detail.Info...)
			for i := range cp.Info {
				cp.Info[i].Password = maskSecret(cp.Info[i].Password)
			}
			return a.writeJSON(&cp)
		}
		return a.writeJSON(detail)
	}

	fmt.Fprintf(a.Out, "Smart Connect (BSD): %v\n", int64(detail.BSD) == 1)
	w := a.newTabWriter()
	fmt.Fprintln(w, "BAND\tSTATE\tSSID\tPASSWORD\tENC\tCH\tBW\tTXPWR\tHIDDEN\tAX")
	bandNames := []string{"2.4G", "5G", "5G-2"}
	for i, b := range detail.Info {
		label := fmt.Sprintf("band%d", i+1)
		if i < len(bandNames) {
			label = bandNames[i]
		}
		state := "off"
		if string(b.Status) == "1" {
			state = "on"
		}
		pwd := maskSecret(b.Password)
		if *showPwd {
			pwd = b.Password
		}
		ch := string(b.Channel)
		if ch == "0" && int64(b.ChannelInfo.Channel) > 0 {
			ch = fmt.Sprintf("auto(%d)", int64(b.ChannelInfo.Channel))
		}
		bw := string(b.Bandwidth)
		if bw == "0" && int64(b.ChannelInfo.Bandwidth) > 0 {
			bw = fmt.Sprintf("auto(%dM)", int64(b.ChannelInfo.Bandwidth))
		} else if bw != "" {
			bw += "M"
		}
		hidden := "no"
		if string(b.Hidden) == "1" {
			hidden = "yes"
		}
		ax := "off"
		if string(b.AX) == "1" {
			ax = "on"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			label, state, b.SSID, pwd, b.Encryption, ch, bw, b.TxPwr, hidden, ax)
	}
	return w.Flush()
}

func (a *App) cmdWiFiSet(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("wifi set", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	band := fs.String("band", "", "target band: 2g, 5g, or all")
	ssid := fs.String("ssid", "", "new SSID")
	password := fs.String("password", "", "new Wi-Fi password")
	encryption := fs.String("encryption", "", "encryption (e.g. mixed-psk, psk2, none)")
	channel := fs.String("channel", "", "channel (0 for auto)")
	bandwidth := fs.String("bandwidth", "", "bandwidth (0 for auto, 20, 40, 80, 160)")
	txpwr := fs.String("txpwr", "", "transmit power: min, mid, max")
	hidden := fs.String("hidden", "", "hide SSID: true/false")
	on := fs.String("on", "", "enable radio: true/false")
	bsd := fs.String("bsd", "", "dual-band smart connect: true/false")
	dryRun := fs.Bool("dry-run", false, "preview changes without applying")
	yes := fs.Bool("yes", false, "skip confirmation prompt")
	a.bindCommonFlags(fs)

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	setFlags := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })

	patch := miwifi.WiFiPatch{Band: *band}
	var err error
	if patch.BSD, err = parseOptionalBool(*bsd); err != nil {
		return err
	}
	if patch.On, err = parseOptionalBool(*on); err != nil {
		return err
	}
	if patch.Hidden, err = parseOptionalBool(*hidden); err != nil {
		return err
	}
	if setFlags["ssid"] {
		patch.SSID = ssid
	}
	if setFlags["password"] {
		patch.Password = password
	}
	if setFlags["encryption"] {
		patch.Encryption = encryption
	}
	if setFlags["channel"] {
		patch.Channel = channel
	}
	if setFlags["bandwidth"] {
		patch.Bandwidth = bandwidth
	}
	if setFlags["txpwr"] {
		switch strings.ToLower(*txpwr) {
		case "min", "mid", "max":
			v := strings.ToLower(*txpwr)
			patch.TxPwr = &v
		default:
			return fmt.Errorf("invalid txpwr %q (use min, mid, or max)", *txpwr)
		}
	}

	hasBandChange := patch.On != nil || patch.SSID != nil || patch.Password != nil ||
		patch.Encryption != nil || patch.Channel != nil || patch.Bandwidth != nil ||
		patch.Hidden != nil || patch.TxPwr != nil
	if !hasBandChange && patch.BSD == nil {
		return errors.New("no Wi-Fi fields specified (run 'miwifi wifi --help')")
	}
	if hasBandChange && *band == "" {
		return errors.New("specify --band 2g, --band 5g, or --band all")
	}

	client := a.newClient()
	cur, err := client.WiFiDetailAll(ctx)
	if err != nil {
		return err
	}
	form, err := miwifi.BuildSetAllWiFiParams(cur, patch)
	if err != nil {
		return err
	}

	preview := map[string]string{}
	for k := range form {
		v := form.Get(k)
		if k == "pwd1" || k == "pwd2" {
			v = maskSecret(v)
		}
		preview[k] = v
	}

	if *dryRun {
		if a.JSON {
			return a.writeJSON(map[string]any{"dry_run": true, "params": preview})
		}
		fmt.Fprintln(a.Out, "Dry run - parameters that would be sent to xqnetwork/set_all_wifi:")
		keys := make([]string, 0, len(preview))
		for k := range preview {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(a.Out, "  %s = %s\n", k, preview[k])
		}
		return nil
	}

	ok, err := a.confirm("Applying Wi-Fi settings will briefly restart Wi-Fi radios. Continue?", *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}
	if err := client.SetAllWiFi(ctx, form); err != nil {
		return err
	}
	if a.JSON {
		return a.writeJSON(map[string]any{"ok": true})
	}
	fmt.Fprintln(a.Out, "Wi-Fi settings updated. Radios may take ~30s to reconnect.")
	return nil
}

func (a *App) cmdWiFiAX(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("wifi ax", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	dryRun := fs.Bool("dry-run", false, "preview without applying")
	yes := fs.Bool("yes", false, "skip confirmation prompt")
	a.bindCommonFlags(fs)
	pos, err := parseFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if len(pos) != 1 {
		return usageError("usage: miwifi wifi ax <on|off> [--dry-run] [--yes]")
	}
	enabled, err := parseBoolFlag(pos[0])
	if err != nil {
		return err
	}
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would set Wi-Fi 6 (802.11ax) = %v\n", enabled)
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Set Wi-Fi 6 (802.11ax) to %v (Wi-Fi will restart)?", enabled), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}
	client := a.newClient()
	if err := client.SetWiFiAX(ctx, enabled); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "Wi-Fi 6 (802.11ax) set to %v.\n", enabled)
	return nil
}

func (a *App) cmdMesh(ctx context.Context, args []string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return a.cmdMeshList(ctx, args)
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "list", "ls":
		return a.cmdMeshList(ctx, rest)
	case "reboot":
		return a.cmdMeshReboot(ctx, rest)
	case "scan":
		return a.cmdMeshScan(ctx, rest)
	case "add":
		return a.cmdMeshAdd(ctx, rest)
	case "help":
		fmt.Fprintln(a.Out, `Usage:
  miwifi mesh [list] [--json]
  miwifi mesh scan [--json]
  miwifi mesh add <mac|ssid> [--location <room>] [--dry-run] [--yes] [--no-wait] [--timeout 5m]
  miwifi mesh reboot <name|ip> [--node-password <pwd>] [--save] [--dry-run] [--yes]`)
		return nil
	default:
		return usageError(fmt.Sprintf("unknown mesh subcommand %q (use list, scan, add, reboot)", sub))
	}
}

// meshNodes flattens the topology into its Mesh nodes, excluding the main router.
func meshNodes(topo *miwifi.TopoGraph) []miwifi.TopoNode {
	var out []miwifi.TopoNode
	var walk func(nodes []miwifi.TopoNode)
	walk = func(nodes []miwifi.TopoNode) {
		for _, n := range nodes {
			out = append(out, n)
			walk(n.Leafs)
		}
	}
	walk(topo.Graph.Leafs)
	return out
}

// resolveMeshNode finds the Mesh node whose name or IP equals target (name match ignores case).
func resolveMeshNode(topo *miwifi.TopoGraph, target string) (miwifi.TopoNode, error) {
	target = strings.TrimSpace(target)
	nodes := meshNodes(topo)
	var matches []miwifi.TopoNode
	for _, n := range nodes {
		if n.IP == target || strings.EqualFold(n.Name, target) {
			matches = append(matches, n)
		}
	}
	switch len(matches) {
	case 1:
		if matches[0].IP == "" {
			return miwifi.TopoNode{}, fmt.Errorf("mesh node %q has no IP address in the topology", matches[0].Name)
		}
		return matches[0], nil
	case 0:
		names := make([]string, 0, len(nodes))
		for _, n := range nodes {
			names = append(names, fmt.Sprintf("%s (%s)", n.Name, n.IP))
		}
		if len(names) == 0 {
			return miwifi.TopoNode{}, errors.New("the router reports no Mesh nodes")
		}
		return miwifi.TopoNode{}, fmt.Errorf("no Mesh node named or addressed %q; known nodes: %s", target, strings.Join(names, ", "))
	default:
		return miwifi.TopoNode{}, fmt.Errorf("%d Mesh nodes match %q; use the node's IP instead", len(matches), target)
	}
}

// cmdMeshReboot reboots one Mesh node. The main router exposes no API to reboot a node, so the command looks the node up in the main router's topology and then logs in to the node itself, which has its own admin password and session.
func (a *App) cmdMeshReboot(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("mesh reboot", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	nodePassword := fs.String("node-password", os.Getenv("MIWIFI_NODE_PASSWORD"), "the Mesh node's admin password (default: Keychain entry for the node, else prompt)")
	save := fs.Bool("save", false, "save the node password to the macOS Keychain under the node's address")
	dryRun := fs.Bool("dry-run", false, "resolve the node without rebooting it")
	yes := fs.Bool("yes", false, "skip confirmation prompt")
	a.bindCommonFlags(fs)
	pos, err := parseFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if len(pos) != 1 {
		return usageError("usage: miwifi mesh reboot <name|ip> [--node-password <pwd>] [--save] [--dry-run] [--yes]")
	}

	topo, err := a.newClient().TopoGraph(ctx)
	if err != nil {
		return err
	}
	node, err := resolveMeshNode(topo, pos[0])
	if err != nil {
		return err
	}
	nodeHost := config.NormalizeHost(node.IP)
	label := fmt.Sprintf("%s (%s, %s)", node.Name, node.Hardware, node.IP)
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would reboot Mesh node %s via %s\n", label, nodeHost)
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Reboot Mesh node %s? Devices on it will drop until it rejoins.", label), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}

	// fresh is a password typed on this run (flag, env or prompt), as opposed to one already in the Keychain; only a fresh one is worth saving.
	pwd, fresh := *nodePassword, *nodePassword != ""
	if pwd == "" {
		if p, err := config.LoadPassword(nodeHost); err == nil {
			pwd = p
		}
	}
	if pwd == "" {
		if tok, _ := config.LoadSession(nodeHost); tok == "" {
			pwd, err = a.readPasswordPrompt(fmt.Sprintf("Admin password for Mesh node %s: ", nodeHost), "pass --node-password or set MIWIFI_NODE_PASSWORD; add --save to keep it in the Keychain")
			if err != nil {
				return err
			}
			fresh = true
		}
	}
	client := a.newHostClient(nodeHost, "", pwd, fmt.Sprintf("not authenticated for Mesh node %s", nodeHost), "pass --node-password or set MIWIFI_NODE_PASSWORD")
	if err := client.Reboot(ctx); err != nil {
		var apiErr *miwifi.APIError
		if errors.As(err, &apiErr) && apiErr.Path == "xqsystem/login" {
			return &CLIError{Code: CodeAuthFailed, Exit: ExitAuth, Err: err, Msg: fmt.Sprintf("log in to Mesh node %s: %v", nodeHost, err), Hint: "a Mesh node keeps its own admin password, which can differ from the main router's; pass --node-password"}
		}
		return err
	}
	if *save && fresh {
		if err := config.SavePassword(nodeHost, pwd); err != nil {
			fmt.Fprintf(a.Err, "warning: %v\n", err)
		}
	}
	if a.JSON {
		return a.writeJSON(map[string]any{"ok": true, "action": "mesh_reboot", "node": node.Name, "host": nodeHost})
	}
	fmt.Fprintf(a.Out, "Reboot triggered for Mesh node %s.\n", label)
	return nil
}

func (a *App) cmdMeshList(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("mesh", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	client := a.newClient()
	topo, err := client.TopoGraph(ctx)
	if err != nil {
		return err
	}
	if a.JSON {
		return a.writeJSON(topo)
	}

	w := a.newTabWriter()
	fmt.Fprintln(w, "ROLE\tNAME\tHARDWARE\tIP\tONLINES\tLINK\tSIGNAL\tLOCALE")
	var walk func(role string, n miwifi.TopoNode)
	walk = func(role string, n miwifi.TopoNode) {
		link := n.LinkType
		if link == "" {
			link = "-"
		}
		sig := string(n.Signal)
		if sig == "" {
			sig = "-"
		} else {
			sig += " dBm"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\t%s\t%s\t%s\n",
			role, n.Name, n.Hardware, n.IP, int64(n.Onlines), link, sig, n.Locale)
		for _, leaf := range n.Leafs {
			walk("mesh-node", leaf)
		}
	}
	walk("main", topo.Graph)
	return w.Flush()
}

func (a *App) cmdReboot(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("reboot", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	yes := fs.Bool("yes", false, "skip confirmation prompt")
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	ok, err := a.confirm(fmt.Sprintf("Reboot router %s? Network will drop during reboot.", a.Host), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}
	client := a.newClient()
	if err := client.Reboot(ctx); err != nil {
		return err
	}
	if a.JSON {
		return a.writeJSON(map[string]any{"ok": true, "action": "reboot"})
	}
	fmt.Fprintf(a.Out, "Reboot triggered for %s.\n", a.Host)
	return nil
}

func (a *App) cmdAPI(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("api", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	method := fs.String("method", http.MethodGet, "HTTP method: GET or POST")
	showSecrets := fs.Bool("show-secrets", false, "print credential-like fields (passwords, keys, tokens) instead of masking them")
	pos, err := parseFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if len(pos) < 1 {
		return usageError("usage: miwifi api [--method GET|POST] [--show-secrets] <api-path> [key=value ...]")
	}
	apiPath := pos[0]
	params := url.Values{}
	for _, kv := range pos[1:] {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return fmt.Errorf("invalid parameter %q (expected key=value)", kv)
		}
		params.Add(k, v)
	}

	m := strings.ToUpper(strings.TrimSpace(*method))
	if m != http.MethodGet && m != http.MethodPost {
		return fmt.Errorf("unsupported method %q (use GET or POST)", m)
	}

	client := a.newClient()
	raw, err := client.Call(ctx, m, apiPath, params)
	if err != nil {
		if len(raw) > 0 {
			fmt.Fprintln(a.Err, a.renderRaw(raw, *showSecrets))
		}
		return err
	}
	var pretty any
	if json.Unmarshal(raw, &pretty) == nil {
		if !*showSecrets {
			pretty = maskSecrets(pretty)
		}
		return a.writeJSON(pretty)
	}
	fmt.Fprintln(a.Out, a.renderRaw(raw, *showSecrets))
	return nil
}

// renderRaw formats a raw API response for printing, masking credential-like JSON fields unless showSecrets; a non-JSON body is printed only when it carries no credential-like text.
func (a *App) renderRaw(raw []byte, showSecrets bool) string {
	if showSecrets {
		return string(raw)
	}
	var v any
	if json.Unmarshal(raw, &v) == nil {
		out, err := json.Marshal(maskSecrets(v))
		if err == nil {
			return string(out)
		}
	}
	if hasSecret(string(raw)) {
		return "(response withheld: it may contain credentials; pass --show-secrets to print it)"
	}
	return string(raw)
}
