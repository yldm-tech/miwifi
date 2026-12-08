package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/yldm-tech/miwifi/packages/miwifi"
)

// wanPollInterval is how often `wan port` checks whether the WAN came back after a switch; tests shorten it.
var wanPollInterval = 5 * time.Second

func (a *App) cmdWAN(ctx context.Context, args []string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return a.cmdWANStatus(ctx, args)
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "status":
		return a.cmdWANStatus(ctx, rest)
	case "port":
		return a.cmdWANPort(ctx, rest)
	case "help":
		fmt.Fprintln(a.Out, `Usage:
  miwifi wan [status] [--json]
  miwifi wan port <2.5G|1G> [--dry-run] [--yes] [--timeout 3m]`)
		return nil
	default:
		return usageError(fmt.Sprintf("unknown wan subcommand %q (use status, port)", sub))
	}
}

// wanState gathers what is needed to tell why the internet is unreachable: which selectable port carries the WAN, whether a cable is linked on the WAN port, and the WAN connection itself.
type wanState struct {
	Port      miwifi.WANPort `json:"port"`
	Linked    bool           `json:"cable_linked"`
	Connected bool           `json:"connected"`
	Proto     string         `json:"proto"`
	IP        string         `json:"ip"`
	Gateway   string         `json:"gateway"`
	UptimeSec int64          `json:"uptime_seconds"`
	Problem   string         `json:"problem,omitempty"`
	Hint      string         `json:"hint,omitempty"`
}

func readWANState(ctx context.Context, client *miwifi.Client) (*wanState, error) {
	info, err := client.WANInfo(ctx)
	if err != nil {
		return nil, err
	}
	linked, err := client.WANLink(ctx)
	if err != nil {
		return nil, err
	}
	port, err := client.ConnectedWANPort(ctx)
	if err != nil {
		return nil, err
	}
	st := &wanState{
		Port:      port,
		Linked:    linked,
		Connected: int64(info.Info.Status) == 1 && port != "",
		Proto:     info.Info.Details.WANType,
		Gateway:   info.Info.GateWay,
		UptimeSec: int64(info.Info.Uptime),
	}
	if len(info.Info.IPv4) > 0 {
		st.IP = info.Info.IPv4[0].IP
	}
	switch {
	case st.Connected:
	case !linked:
		st.Problem = "no cable is linked on the port assigned to the WAN"
		st.Hint = "if the upstream cable is plugged into the other port, either move it or assign the WAN to that port with 'miwifi wan port <2.5G|1G>'"
	default:
		st.Problem = "a cable is linked on the WAN port but the WAN is not connected"
		st.Hint = "check the upstream modem or router and the WAN settings; if the cable is on the port assigned to the LAN, assign the WAN to it with 'miwifi wan port <2.5G|1G>'"
	}
	return st, nil
}

func (a *App) cmdWANStatus(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("wan status", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	st, err := readWANState(ctx, a.newClient())
	if err != nil {
		return err
	}
	if a.JSON {
		return a.writeJSON(st)
	}
	port := string(st.Port)
	if port == "" {
		port = "none connected"
	}
	w := a.newTabWriter()
	fmt.Fprintf(w, "WAN port:\t%s\n", port)
	fmt.Fprintf(w, "Cable:\t%s\n", map[bool]string{true: "linked", false: "not linked"}[st.Linked])
	fmt.Fprintf(w, "Connected:\t%v\n", st.Connected)
	if st.Connected {
		fmt.Fprintf(w, "Address:\t%s (%s, gw %s, up %s)\n", st.IP, st.Proto, st.Gateway, time.Duration(st.UptimeSec)*time.Second)
	}
	if st.Problem != "" {
		fmt.Fprintf(w, "Problem:\t%s\n", st.Problem)
		fmt.Fprintf(w, "Hint:\t%s\n", st.Hint)
	}
	return w.Flush()
}

func parseWANPort(s string) (miwifi.WANPort, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "2.5G", "2.5", "25G":
		return miwifi.WANPort2_5G, nil
	case "1G", "1":
		return miwifi.WANPort1G, nil
	}
	return "", usageError(fmt.Sprintf("unknown WAN port %q (use 2.5G or 1G)", s))
}

// cmdWANPort assigns the WAN to one of the selectable ports, as the web UI's WAN/LAN port switch does, then waits for the WAN to come back on that port.
func (a *App) cmdWANPort(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("wan port", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	dryRun := fs.Bool("dry-run", false, "show the current and target port without switching")
	yes := fs.Bool("yes", false, "skip confirmation prompt")
	timeout := fs.Duration("timeout", 3*time.Minute, "how long to wait for the WAN to connect on the new port")
	a.bindCommonFlags(fs)
	pos, err := parseFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if len(pos) != 1 {
		return usageError("usage: miwifi wan port <2.5G|1G> [--dry-run] [--yes] [--timeout 3m]")
	}
	target, err := parseWANPort(pos[0])
	if err != nil {
		return err
	}
	if !slices.Contains(miwifi.WANPorts, target) {
		return usageError(fmt.Sprintf("unknown WAN port %q", target))
	}

	client := a.newClient()
	before, err := readWANState(ctx, client)
	if err != nil {
		return err
	}
	if before.Connected && before.Port == target {
		fmt.Fprintf(a.Out, "The WAN is already connected on the %s port; nothing to do.\n", target)
		return nil
	}
	other := miwifi.WANPort1G
	if target == miwifi.WANPort1G {
		other = miwifi.WANPort2_5G
	}
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would assign the WAN to the %s port and the %s port to the LAN (currently connected: %s)\n", target, other, orNone(string(before.Port)))
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Assign the WAN to the %s port and the %s port to the LAN? The router restarts its network and every client drops for about a minute.", target, other), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}

	// The router restarts its network while answering, so a timeout here does not mean the switch failed; the wait below decides.
	if err := client.SetWANPort(ctx, target); err != nil && classify(err).Code != CodeUnreachable {
		return err
	}
	st, err := a.waitWANPort(ctx, client, target, *timeout)
	if err != nil {
		return err
	}
	if a.JSON {
		return a.writeJSON(map[string]any{"ok": true, "action": "wan_port", "port": target, "ip": st.IP})
	}
	fmt.Fprintf(a.Out, "The WAN is connected on the %s port (%s).\n", target, st.IP)
	return nil
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

// waitWANPort polls until the WAN is connected on port or timeout passes. Errors while the router restarts its network are expected and retried.
func (a *App) waitWANPort(ctx context.Context, client *miwifi.Client, port miwifi.WANPort, timeout time.Duration) (*wanState, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	tick := time.NewTicker(wanPollInterval)
	defer tick.Stop()
	var last *wanState
	for {
		select {
		case <-ctx.Done():
			msg := fmt.Sprintf("the WAN did not come up on the %s port within %s", port, timeout)
			if last != nil && last.Problem != "" {
				msg += ": " + last.Problem
			}
			return nil, &CLIError{Code: CodeOutcomeUnknown, Exit: ExitOutcomeUnknown, Msg: msg, Hint: "check the upstream cable is on the " + string(port) + " port, then 'miwifi wan'"}
		case <-tick.C:
		}
		st, err := readWANState(ctx, client)
		if err != nil {
			continue
		}
		last = st
		if st.Connected && st.Port == port {
			return st, nil
		}
	}
}
