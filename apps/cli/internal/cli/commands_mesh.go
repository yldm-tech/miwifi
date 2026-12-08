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

// meshWeakRSSI is the signal below which the router web UI tells the user to move a scanned node closer to the main router.
const meshWeakRSSI = -60

// meshAddPollInterval matches the router web UI, which polls get_addnode_status every 10 seconds; tests shorten it.
var meshAddPollInterval = 10 * time.Second

func (a *App) cmdMeshScan(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("mesh scan", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	a.bindCommonFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	list, err := a.newClient().ScanMeshNodes(ctx)
	if err != nil {
		return err
	}
	if a.JSON {
		if list == nil {
			list = []miwifi.MeshCandidate{}
		}
		return a.writeJSON(list)
	}
	if len(list) == 0 {
		fmt.Fprintln(a.Out, "No Mesh nodes found. A node only appears while it is factory reset and powered on near the main router.")
		return nil
	}
	w := a.newTabWriter()
	fmt.Fprintln(w, "MAC\tSSID\tMODEL\tSIGNAL\tNOTE")
	for _, c := range list {
		note := "-"
		if int64(c.RSSI) < meshWeakRSSI {
			note = "move closer to the main router"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%d dBm\t%s\n", c.MAC, c.SSID, c.Model, int64(c.RSSI), note)
	}
	return w.Flush()
}

// resolveMeshCandidate finds the scanned node whose MAC or SSID equals target (both ignore case).
func resolveMeshCandidate(list []miwifi.MeshCandidate, target string) (miwifi.MeshCandidate, error) {
	target = strings.TrimSpace(target)
	var matches []miwifi.MeshCandidate
	for _, c := range list {
		if strings.EqualFold(c.MAC, target) || strings.EqualFold(c.SSID, target) {
			matches = append(matches, c)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		if len(list) == 0 {
			return miwifi.MeshCandidate{}, errors.New("the scan found no Mesh nodes to add; factory reset the node and power it on near the main router, then retry")
		}
		found := make([]string, 0, len(list))
		for _, c := range list {
			found = append(found, fmt.Sprintf("%s (%s)", c.SSID, c.MAC))
		}
		return miwifi.MeshCandidate{}, fmt.Errorf("no scanned Mesh node matches %q; found: %s", target, strings.Join(found, ", "))
	default:
		return miwifi.MeshCandidate{}, fmt.Errorf("%d scanned Mesh nodes match %q; use the MAC instead", len(matches), target)
	}
}

// cmdMeshAdd adds a scanned node to the Mesh network the way the router web UI does: refuse when 5G is off or the node limit is reached, scan, start add_mesh_node, then poll get_addnode_status until it settles.
func (a *App) cmdMeshAdd(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("mesh add", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	location := fs.String("location", miwifi.MeshLocations[0], "where the node is placed: "+strings.Join(miwifi.MeshLocations, ", "))
	dryRun := fs.Bool("dry-run", false, "run the checks and scan without adding the node")
	yes := fs.Bool("yes", false, "skip confirmation prompt")
	noWait := fs.Bool("no-wait", false, "return once adding has started instead of waiting for the result")
	timeout := fs.Duration("timeout", 5*time.Minute, "how long to wait for the node to join")
	a.bindCommonFlags(fs)
	pos, err := parseFlags(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if len(pos) != 1 {
		return usageError("usage: miwifi mesh add <mac|ssid> [--location <room>] [--dry-run] [--yes] [--no-wait] [--timeout 5m]")
	}
	if !slices.Contains(miwifi.MeshLocations, *location) {
		return fmt.Errorf("unknown location %q; use one of: %s", *location, strings.Join(miwifi.MeshLocations, ", "))
	}

	client := a.newClient()
	wifi, err := client.WiFiDetailAll(ctx)
	if err != nil {
		return err
	}
	if len(wifi.Info) < 2 || string(wifi.Info[1].Status) != "1" {
		return errors.New("the 5G band is off; Mesh needs it for backhaul, so turn it on first (miwifi wifi set --band 5g --on true)")
	}
	topo, err := client.TopoGraph(ctx)
	if err != nil {
		return err
	}
	if n := int(topo.Graph.ReNumber); n >= miwifi.MaxMeshNodes {
		return fmt.Errorf("the router already has %d Mesh nodes, the most it allows", n)
	}

	list, err := client.ScanMeshNodes(ctx)
	if err != nil {
		return err
	}
	cand, err := resolveMeshCandidate(list, pos[0])
	if err != nil {
		return err
	}
	label := fmt.Sprintf("%s (%s, %s, %d dBm)", cand.SSID, cand.Model, cand.MAC, int64(cand.RSSI))
	if int64(cand.RSSI) < meshWeakRSSI {
		fmt.Fprintf(a.Err, "warning: %s has a weak signal; the router recommends moving it closer before adding\n", cand.SSID)
	}
	if *dryRun {
		fmt.Fprintf(a.Out, "Dry run: would add Mesh node %s at %s\n", label, *location)
		return nil
	}
	ok, err := a.confirm(fmt.Sprintf("Add Mesh node %s at %s? The node takes the main router's Wi-Fi settings.", label, *location), *yes)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(a.Out, "Aborted.")
		return nil
	}

	before := leafNames(topo)
	if err := client.AddMeshNode(ctx, cand.MAC, *location); err != nil {
		return err
	}
	if *noWait {
		if a.JSON {
			return a.writeJSON(map[string]any{"ok": true, "action": "mesh_add", "mac": cand.MAC, "status": "started"})
		}
		fmt.Fprintf(a.Out, "Adding Mesh node %s started; check progress with 'miwifi mesh'.\n", cand.SSID)
		return nil
	}

	status, settled := a.waitMeshAdd(ctx, client, cand.MAC, *timeout)
	if settled && status == miwifi.MeshAddFailed {
		return fmt.Errorf("the router reports adding %s failed; move it closer to the main router, factory reset it and retry (a node already set up, for example as a wireless repeater, only joins after a factory reset; `miwifi --host <node> status` shows its Mode)", cand.SSID)
	}
	if !settled {
		// The router restarts its radios while joining a node, so status polls can time out even when the join succeeds. Decide from the topology instead of reporting a failure.
		joined, err := a.meshNodeJoined(ctx, client, cand.SSID, before)
		if err != nil || joined == "" {
			a.warnWAN(ctx, client)
			return &CLIError{
				Code: CodeOutcomeUnknown,
				Exit: ExitOutcomeUnknown,
				Msg:  fmt.Sprintf("could not confirm whether %s joined within %s (last stage: %s)", cand.SSID, *timeout, status),
				Hint: "the join may still finish; check 'miwifi mesh' in a few minutes before retrying, since a retry can disturb a join in progress",
			}
		}
		cand.SSID = joined
	}
	wanUp := a.warnWAN(ctx, client)
	if a.JSON {
		return a.writeJSON(map[string]any{"ok": true, "action": "mesh_add", "mac": cand.MAC, "node": cand.SSID, "status": miwifi.MeshAddSucceeded.String(), "wan_up": wanUp})
	}
	fmt.Fprintf(a.Out, "Mesh node %s added.\n", cand.SSID)
	return nil
}

// waitMeshAdd polls get_addnode_status until the add settles or timeout passes, printing each new stage to stderr. It returns settled=false when the deadline passes without a final status; failed polls (timeouts, dropped connections) are expected while the router restarts its radios for the join, so they are retried rather than treated as the outcome.
func (a *App) waitMeshAdd(ctx context.Context, client *miwifi.Client, mac string, timeout time.Duration) (status miwifi.MeshAddStatus, settled bool) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	tick := time.NewTicker(meshAddPollInterval)
	defer tick.Stop()
	last := miwifi.MeshAddStatus(-1)
	unreachable := false
	for {
		select {
		case <-ctx.Done():
			return last, false
		case <-tick.C:
		}
		st, err := client.MeshAddStatus(ctx, mac)
		if err != nil {
			if !unreachable && ctx.Err() == nil {
				fmt.Fprintln(a.Err, "router not answering (expected while it restarts Wi-Fi for the join); still waiting...")
				unreachable = true
			}
			continue
		}
		unreachable = false
		if st.Done() {
			return st, true
		}
		if st != last {
			fmt.Fprintf(a.Err, "%s...\n", st)
			last = st
		}
	}
}

// leafNames is the set of Mesh node names in the topology.
func leafNames(topo *miwifi.TopoGraph) map[string]bool {
	out := map[string]bool{}
	for _, n := range meshNodes(topo) {
		out[n.Name] = true
	}
	return out
}

// meshNodeJoined re-reads the topology (with a fresh deadline, since the wait may have used up the caller's) and returns the name of the joined node: the one named ssid, else a node absent from before. The topology has no MAC field and a joined node can report a different MAC than the scan, so names are the only link.
func (a *App) meshNodeJoined(ctx context.Context, client *miwifi.Client, ssid string, before map[string]bool) (string, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	topo, err := client.TopoGraph(ctx)
	if err != nil {
		return "", err
	}
	var fresh []string
	for _, n := range meshNodes(topo) {
		if n.Name == ssid {
			return n.Name, nil
		}
		if !before[n.Name] {
			fresh = append(fresh, n.Name)
		}
	}
	if len(fresh) == 1 {
		return fresh[0], nil
	}
	return "", nil
}

// warnWAN checks the main router's WAN after a join and warns on stderr when it is not connected, since a join can leave the uplink down: in one real case the WAN was moved off the port the upstream cable was in. It reports whether the WAN is connected; a failed check is reported as not connected.
func (a *App) warnWAN(ctx context.Context, client *miwifi.Client) bool {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	st, err := readWANState(ctx, client)
	if err != nil {
		fmt.Fprintf(a.Err, "warning: could not check the WAN after the join: %v\n", err)
		return false
	}
	if !st.Connected {
		fmt.Fprintf(a.Err, "warning: the main router's WAN is not connected after the join: %s\nhint: %s\n", st.Problem, st.Hint)
		return false
	}
	return true
}
