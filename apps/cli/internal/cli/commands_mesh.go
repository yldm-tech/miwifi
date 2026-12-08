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
		return errors.New("usage: miwifi mesh add <mac|ssid> [--location <room>] [--dry-run] [--yes] [--no-wait] [--timeout 5m]")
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

	status, err := a.waitMeshAdd(ctx, client, cand.MAC, *timeout)
	if err != nil {
		return err
	}
	if status == miwifi.MeshAddFailed {
		return fmt.Errorf("the router reports adding %s failed; move it closer to the main router, factory reset it and retry", cand.SSID)
	}
	if a.JSON {
		return a.writeJSON(map[string]any{"ok": true, "action": "mesh_add", "mac": cand.MAC, "status": status.String()})
	}
	fmt.Fprintf(a.Out, "Mesh node %s added.\n", cand.SSID)
	return nil
}

// waitMeshAdd polls get_addnode_status until the add settles or timeout passes, printing each new stage to stderr.
func (a *App) waitMeshAdd(ctx context.Context, client *miwifi.Client, mac string, timeout time.Duration) (miwifi.MeshAddStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	tick := time.NewTicker(meshAddPollInterval)
	defer tick.Stop()
	last := miwifi.MeshAddStatus(-1)
	for {
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("the node did not finish joining within %s (last stage: %s); check with 'miwifi mesh'", timeout, last)
		case <-tick.C:
		}
		status, err := client.MeshAddStatus(ctx, mac)
		if err != nil {
			if ctx.Err() != nil {
				continue
			}
			return 0, err
		}
		if status.Done() {
			return status, nil
		}
		if status != last {
			fmt.Fprintf(a.Err, "%s...\n", status)
			last = status
		}
	}
}
