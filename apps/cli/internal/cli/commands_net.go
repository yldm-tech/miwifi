package cli

import (
	"context"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"net"
	"sort"
	"strings"

	"github.com/yldm-tech/miwifi/packages/miwifi"
)

func (a *App) cmdDevices(ctx context.Context, args []string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return a.cmdDevicesList(ctx, args)
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "list", "ls":
		return a.cmdDevicesList(ctx, rest)
	case "block":
		return a.cmdDeviceAccess(ctx, rest, false)
	case "unblock", "allow":
		return a.cmdDeviceAccess(ctx, rest, true)
	case "limit":
		return a.cmdDeviceLimit(ctx, rest)
	case "unlimit":
		return a.cmdDeviceUnlimit(ctx, rest)
	case "help", "-h", "--help":
		fmt.Fprintln(a.Out, `Usage:
  miwifi devices [list] [--all] [--json]
  miwifi devices block <mac|ip|name> [--dry-run] [--yes]
  miwifi devices unblock <mac|ip|name> [--dry-run] [--yes]
  miwifi devices limit <mac|ip|name> --up <KB/s> --down <KB/s> [--dry-run] [--yes]
  miwifi devices unlimit <mac|ip|name> [--dry-run] [--yes]`)
		return nil
	default:
		return usageError(fmt.Sprintf("unknown devices subcommand %q (use list, block, unblock, limit, unlimit)", sub))
	}
}

func (a *App) cmdDevicesList(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("devices list", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	showAll := fs.Bool("all", false, "include offline devices")
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	client := a.newClient()
	list, err := client.Devices(ctx)
	if err != nil {
		return err
	}

	filtered := make([]miwifi.Device, 0, len(list.List))
	for _, d := range list.List {
		if *showAll || d.Online == 1 {
			filtered = append(filtered, d)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].Online != filtered[j].Online {
			return filtered[i].Online > filtered[j].Online
		}
		return compareIPv4(filtered[i].PrimaryIP(), filtered[j].PrimaryIP())
	})

	if a.JSON {
		return a.writeJSON(filtered)
	}

	w := a.newTabWriter()
	fmt.Fprintln(w, "NAME\tIP\tMAC\tSTATE\tWAN\tDOWN\tUP\tONLINE")
	for _, d := range filtered {
		state := "offline"
		if d.Online == 1 {
			state = "online"
		}
		wan := "allow"
		if d.Authority.WAN == 0 {
			wan = "blocked"
		}
		ip := d.PrimaryIP()
		if ip == "" {
			ip = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			d.DisplayName(),
			ip,
			d.MAC,
			state,
			wan,
			formatSpeed(int64(d.Statistics.DownSpeed)),
			formatSpeed(int64(d.Statistics.UpSpeed)),
			formatDurationSeconds(float64(d.Statistics.Online)),
		)
	}
	return w.Flush()
}

// resolveDeviceTarget accepts a MAC address, IPv4 address, or device name (exact/case-insensitive match).
func resolveDeviceTarget(ctx context.Context, client *miwifi.Client, query string) (mac string, label string, err error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return "", "", errors.New("device target (MAC, IP, or name) is required")
	}
	if _, parseErr := net.ParseMAC(q); parseErr == nil {
		return strings.ToUpper(q), strings.ToUpper(q), nil
	}
	list, err := client.Devices(ctx)
	if err != nil {
		return "", "", err
	}
	var matches []miwifi.Device
	lq := strings.ToLower(q)
	for _, d := range list.List {
		if strings.EqualFold(d.PrimaryIP(), q) ||
			strings.EqualFold(d.Name, q) ||
			strings.EqualFold(d.OrigName, q) ||
			strings.Contains(strings.ToLower(d.DisplayName()), lq) {
			matches = append(matches, d)
		}
	}
	if len(matches) == 0 {
		return "", "", fmt.Errorf("no device matched %q", q)
	}
	if len(matches) > 1 {
		// Prefer exact match if one exists.
		for _, m := range matches {
			if strings.EqualFold(m.PrimaryIP(), q) || strings.EqualFold(m.Name, q) || strings.EqualFold(m.OrigName, q) {
				return strings.ToUpper(m.MAC), fmt.Sprintf("%s (%s)", m.DisplayName(), m.MAC), nil
			}
		}
		names := make([]string, 0, len(matches))
		for _, m := range matches {
			names = append(names, fmt.Sprintf("%s [%s / %s]", m.DisplayName(), m.PrimaryIP(), m.MAC))
		}
		return "", "", fmt.Errorf("ambiguous target %q matched multiple devices: %s", q, strings.Join(names, ", "))
	}
	m := matches[0]
	return strings.ToUpper(m.MAC), fmt.Sprintf("%s (%s)", m.DisplayName(), m.MAC), nil
}

func (a *App) cmdDeviceAccess(ctx context.Context, args []string, allow bool) error {
	name := "devices block"
	action := "block WAN access for"
	if allow {
		name = "devices unblock"
		action = "allow WAN access for"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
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
		return usageError(fmt.Sprintf("usage: miwifi %s <mac|ip|name> [--dry-run] [--yes]", name))
	}

	client := a.newClient()
	mac, label, err := resolveDeviceTarget(ctx, client, pos[0])
	if err != nil {
		return err
	}
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would %s %s\n", action, label)
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Confirm %s %s?", action, label), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}
	if err := client.SetDeviceWANAccess(ctx, mac, allow); err != nil {
		return err
	}
	if a.JSON {
		return a.writeJSON(map[string]any{"ok": true, "mac": mac, "allow_wan": allow})
	}
	fmt.Fprintf(a.Out, "Updated WAN access for %s (allow=%v).\n", label, allow)
	return nil
}

func (a *App) cmdDeviceLimit(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("devices limit", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	up := fs.Float64("up", 0, "max upload speed in KB/s (0 = unlimited)")
	down := fs.Float64("down", 0, "max download speed in KB/s (0 = unlimited)")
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
		return usageError("usage: miwifi devices limit <mac|ip|name> --up <KB/s> --down <KB/s>")
	}
	if *up < 0 || *down < 0 {
		return errors.New("--up and --down must be >= 0")
	}

	client := a.newClient()
	mac, label, err := resolveDeviceTarget(ctx, client, pos[0])
	if err != nil {
		return err
	}
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would set QoS limit for %s (up=%.0f KB/s, down=%.0f KB/s)\n", label, *up, *down)
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Set QoS limit for %s (up=%.0f KB/s, down=%.0f KB/s)?", label, *up, *down), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}
	if err := client.SetQoSLimit(ctx, mac, *up, *down); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "QoS limit applied for %s.\n", label)
	return nil
}

func (a *App) cmdDeviceUnlimit(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("devices unlimit", flag.ContinueOnError)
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
		return usageError("usage: miwifi devices unlimit <mac|ip|name>")
	}

	client := a.newClient()
	mac, label, err := resolveDeviceTarget(ctx, client, pos[0])
	if err != nil {
		return err
	}
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would clear QoS limit for %s\n", label)
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Clear QoS limit for %s?", label), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}
	if err := client.ClearQoSLimit(ctx, mac); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "Cleared QoS limit for %s.\n", label)
	return nil
}

func (a *App) cmdQoS(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("qos", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	a.bindCommonFlags(fs)
	pos, err := parseFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	client := a.newClient()
	if len(pos) == 0 || pos[0] == "status" {
		info, err := client.QoSInfo(ctx)
		if err != nil {
			return err
		}
		if a.JSON {
			return a.writeJSON(info)
		}
		fmt.Fprintf(a.Out, "QoS Enabled: %v (mode=%d, up=%.1f Mbps, down=%.1f Mbps)\n",
			info.Status.On == 1, info.Status.Mode, float64(info.Band.Upload), float64(info.Band.Download))
		if len(info.List) == 0 {
			fmt.Fprintln(a.Out, "No per-device QoS rules.")
			return nil
		}
		w := a.newTabWriter()
		fmt.Fprintln(w, "NAME\tMAC\tMAX_UP(KB/s)\tMAX_DOWN(KB/s)")
		for _, item := range info.List {
			up := float64(item.QoS.MaxUp)
			if up == 0 {
				up = float64(item.QoS.UpMax)
			}
			down := float64(item.QoS.MaxDown)
			if down == 0 {
				down = float64(item.QoS.DownMax)
			}
			fmt.Fprintf(w, "%s\t%s\t%.0f\t%.0f\n", item.Name, item.MAC, up, down)
		}
		return w.Flush()
	}

	on, err := parseBoolFlag(pos[0])
	if err != nil {
		return usageError("usage: miwifi qos [status|on|off]")
	}
	if err := client.SetQoSSwitch(ctx, on); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "QoS switched %s.\n", map[bool]string{true: "on", false: "off"}[on])
	return nil
}

func (a *App) cmdDHCP(ctx context.Context, args []string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return a.cmdDHCPList(ctx, args)
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "list", "ls":
		return a.cmdDHCPList(ctx, rest)
	case "bind", "add":
		return a.cmdDHCPBind(ctx, rest)
	case "unbind", "del", "rm":
		return a.cmdDHCPUnbind(ctx, rest)
	case "help", "-h", "--help":
		fmt.Fprintln(a.Out, `Usage:
  miwifi dhcp [list] [--json]
  miwifi dhcp bind --mac <MAC> --ip <IP> [--name <name>] [--dry-run] [--yes]
  miwifi dhcp unbind <MAC> [--dry-run] [--yes]`)
		return nil
	default:
		return usageError(fmt.Sprintf("unknown dhcp subcommand %q (use list, bind, or unbind)", sub))
	}
}

func (a *App) cmdDHCPList(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("dhcp list", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	client := a.newClient()
	pool, err := client.LANDHCP(ctx)
	if err != nil {
		return err
	}
	binds, err := client.MACBindList(ctx)
	if err != nil {
		return err
	}
	if a.JSON {
		return a.writeJSON(map[string]any{
			"pool":     pool.Info,
			"bindings": binds.List,
		})
	}

	lanIP := ""
	if len(pool.Info.LANIP) > 0 {
		lanIP = pool.Info.LANIP[0].IP
	}
	end := int64(pool.Info.Start) + int64(pool.Info.Limit) - 1
	fmt.Fprintf(a.Out, "DHCP Server: %s (LAN %s, pool .%d-.%d, lease %s)\n",
		map[bool]string{true: "enabled", false: "disabled"}[int64(pool.Info.Ignore) == 0],
		lanIP, int64(pool.Info.Start), end, pool.Info.LeaseTime)

	if len(binds.List) == 0 {
		fmt.Fprintln(a.Out, "No static IP bindings.")
		return nil
	}
	sort.Slice(binds.List, func(i, j int) bool {
		return compareIPv4(binds.List[i].IP, binds.List[j].IP)
	})
	w := a.newTabWriter()
	fmt.Fprintln(w, "IP\tMAC\tNAME")
	for _, b := range binds.List {
		fmt.Fprintf(w, "%s\t%s\t%s\n", b.IP, b.MAC, b.Name)
	}
	return w.Flush()
}

func (a *App) cmdDHCPBind(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("dhcp bind", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	mac := fs.String("mac", "", "client MAC address")
	ip := fs.String("ip", "", "static IPv4 address")
	name := fs.String("name", "", "friendly device name (defaults to MAC)")
	dryRun := fs.Bool("dry-run", false, "preview without applying")
	yes := fs.Bool("yes", false, "skip confirmation prompt")
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if _, err := net.ParseMAC(*mac); err != nil {
		return fmt.Errorf("invalid --mac %q: %w", *mac, err)
	}
	if parsedIP := net.ParseIP(*ip); parsedIP == nil || parsedIP.To4() == nil {
		return fmt.Errorf("invalid --ip %q (must be IPv4)", *ip)
	}
	normMAC := strings.ToUpper(strings.TrimSpace(*mac))
	devName := strings.TrimSpace(*name)
	if devName == "" {
		devName = normMAC
	}
	entry := miwifi.MACBind{MAC: normMAC, IP: strings.TrimSpace(*ip), Name: devName}
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would bind %s -> %s (%s)\n", entry.MAC, entry.IP, entry.Name)
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Bind DHCP static IP %s -> %s (%s)?", entry.MAC, entry.IP, entry.Name), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}
	client := a.newClient()
	if err := client.MACBind(ctx, []miwifi.MACBind{entry}); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "Bound %s -> %s (%s).\n", entry.MAC, entry.IP, entry.Name)
	return nil
}

func (a *App) cmdDHCPUnbind(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("dhcp unbind", flag.ContinueOnError)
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
		return usageError("usage: miwifi dhcp unbind <MAC> [--dry-run] [--yes]")
	}
	mac := strings.ToUpper(strings.TrimSpace(pos[0]))
	if _, err := net.ParseMAC(mac); err != nil {
		return fmt.Errorf("invalid MAC %q: %w", mac, err)
	}
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would unbind static DHCP entry for %s\n", mac)
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Remove static DHCP binding for %s?", mac), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}
	client := a.newClient()
	if err := client.MACUnbind(ctx, mac); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "Removed static DHCP binding for %s.\n", mac)
	return nil
}

func (a *App) cmdNAT(ctx context.Context, args []string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return a.cmdNATList(ctx, args)
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "list", "ls":
		return a.cmdNATList(ctx, rest)
	case "add":
		return a.cmdNATAdd(ctx, rest)
	case "del", "rm", "delete":
		return a.cmdNATDel(ctx, rest)
	case "apply":
		return a.cmdNATApply(ctx, rest)
	case "help", "-h", "--help":
		fmt.Fprintln(a.Out, `Usage:
  miwifi nat [list] [--json]
  miwifi nat add --name <name> --proto tcp|udp|both --ip <lan-ip> --sport <ext> --dport <int> [--apply] [--dry-run] [--yes]
  miwifi nat add --name <name> --proto tcp|udp|both --ip <lan-ip> --from <start> --to <end> [--apply] [--dry-run] [--yes]
  miwifi nat del --port <ext-port> --proto tcp|udp|both [--apply] [--dry-run] [--yes]
  miwifi nat apply`)
		return nil
	default:
		return usageError(fmt.Sprintf("unknown nat subcommand %q (use list, add, del, or apply)", sub))
	}
}

func (a *App) cmdNATList(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("nat list", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	client := a.newClient()
	single, err := client.PortForwardList(ctx, 1)
	if err != nil {
		return err
	}
	ranges, err := client.PortForwardList(ctx, 2)
	if err != nil {
		return err
	}
	if a.JSON {
		return a.writeJSON(map[string]any{
			"ports":  single.List,
			"ranges": ranges.List,
		})
	}
	if len(single.List) == 0 && len(ranges.List) == 0 {
		fmt.Fprintln(a.Out, "No port forwarding rules configured.")
		return nil
	}
	w := a.newTabWriter()
	fmt.Fprintln(w, "TYPE\tNAME\tPROTO\tEXTERNAL\tTARGET")
	for _, r := range single.List {
		fmt.Fprintf(w, "port\t%s\t%s\t%s\t%s:%s\n", r.Name, protoName(int(r.Proto)), string(r.SrcPort), r.Dest.IP, string(r.Dest.Port))
	}
	for _, r := range ranges.List {
		ext := string(r.SrcPort)
		if string(r.FPort) != "" || string(r.TPort) != "" {
			ext = fmt.Sprintf("%s-%s", string(r.FPort), string(r.TPort))
		}
		fmt.Fprintf(w, "range\t%s\t%s\t%s\t%s\n", r.Name, protoName(int(r.Proto)), ext, r.Dest.IP)
	}
	return w.Flush()
}

func (a *App) cmdNATAdd(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("nat add", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	name := fs.String("name", "", "rule name")
	protoStr := fs.String("proto", "tcp", "protocol: tcp, udp, or both")
	ip := fs.String("ip", "", "target LAN IPv4")
	sport := fs.Int("sport", 0, "external port (single-port rule)")
	dport := fs.Int("dport", 0, "internal port (single-port rule)")
	fport := fs.Int("from", 0, "start port (port-range rule)")
	tport := fs.Int("to", 0, "end port (port-range rule)")
	apply := fs.Bool("apply", true, "apply firewall reload immediately after adding")
	dryRun := fs.Bool("dry-run", false, "preview without applying")
	yes := fs.Bool("yes", false, "skip confirmation prompt")
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if strings.TrimSpace(*name) == "" {
		return errors.New("--name is required")
	}
	proto, err := parseProto(*protoStr)
	if err != nil {
		return err
	}
	if parsed := net.ParseIP(*ip); parsed == nil || parsed.To4() == nil {
		return fmt.Errorf("invalid --ip %q", *ip)
	}

	isRange := *fport > 0 || *tport > 0
	isSingle := *sport > 0 || *dport > 0
	if isRange == isSingle {
		return errors.New("specify either (--sport and --dport) OR (--from and --to)")
	}
	if isSingle && (*sport <= 0 || *sport > 65535 || *dport <= 0 || *dport > 65535) {
		return errors.New("--sport and --dport must be between 1 and 65535")
	}
	if isRange && (*fport <= 0 || *tport > 65535 || *fport > *tport) {
		return errors.New("--from and --to must be valid ports with --from <= --to")
	}

	desc := fmt.Sprintf("%s (%s %d -> %s:%d)", *name, protoName(proto), *sport, *ip, *dport)
	if isRange {
		desc = fmt.Sprintf("%s (%s %d-%d -> %s)", *name, protoName(proto), *fport, *tport, *ip)
	}
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would add NAT rule %s (apply=%v)\n", desc, *apply)
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Add NAT port forwarding rule %s?", desc), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}

	client := a.newClient()
	if isRange {
		err = client.AddPortRangeForward(ctx, *name, proto, *fport, *tport, *ip)
	} else {
		err = client.AddPortForward(ctx, *name, proto, *sport, *ip, *dport)
	}
	if err != nil {
		return err
	}
	if *apply {
		if err := client.ApplyPortForward(ctx); err != nil {
			return fmt.Errorf("rule added but apply failed: %w", err)
		}
	}
	fmt.Fprintf(a.Out, "Added NAT rule %s.\n", desc)
	return nil
}

func (a *App) cmdNATDel(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("nat del", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	port := fs.Int("port", 0, "external port (or start port for range)")
	protoStr := fs.String("proto", "tcp", "protocol: tcp, udp, or both")
	apply := fs.Bool("apply", true, "apply firewall reload immediately after deleting")
	dryRun := fs.Bool("dry-run", false, "preview without applying")
	yes := fs.Bool("yes", false, "skip confirmation prompt")
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *port <= 0 || *port > 65535 {
		return errors.New("--port must be between 1 and 65535")
	}
	proto, err := parseProto(*protoStr)
	if err != nil {
		return err
	}
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would delete NAT rule port=%d proto=%s (apply=%v)\n", *port, protoName(proto), *apply)
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Delete NAT rule port=%d proto=%s?", *port, protoName(proto)), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}
	client := a.newClient()
	if err := client.DeletePortForward(ctx, *port, proto); err != nil {
		return err
	}
	if *apply {
		if err := client.ApplyPortForward(ctx); err != nil {
			return fmt.Errorf("rule deleted but apply failed: %w", err)
		}
	}
	fmt.Fprintf(a.Out, "Deleted NAT rule port=%d proto=%s.\n", *port, protoName(proto))
	return nil
}

func (a *App) cmdNATApply(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("nat apply", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	client := a.newClient()
	if err := client.ApplyPortForward(ctx); err != nil {
		return err
	}
	fmt.Fprintln(a.Out, "Applied NAT port forwarding rules.")
	return nil
}

func compareIPv4(a, b string) bool {
	pa := net.ParseIP(a).To4()
	pb := net.ParseIP(b).To4()
	if pa != nil && pb != nil {
		return binary.BigEndian.Uint32(pa) < binary.BigEndian.Uint32(pb)
	}
	return a < b
}

