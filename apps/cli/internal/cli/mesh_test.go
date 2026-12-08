package cli

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

type fakeMeshRouter struct {
	fiveG     string
	renumber  int
	scan      string
	statuses  []int
	adds      int
	addLocate string
}

func (f *fakeMeshRouter) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/luci/;stok=tok/api/xqnetwork/wifi_detail_all":
			w.Write([]byte(`{"code":0,"bsd":1,"info":[{"status":"1","ssid":"home"},{"status":"` + f.fiveG + `","ssid":"home"}]}`))
		case "/cgi-bin/luci/;stok=tok/api/misystem/topo_graph":
			w.Write([]byte(`{"code":0,"graph":{"name":"home","ip":"192.168.31.1","hardware":"RA72","renumber":` + strconv.Itoa(f.renumber) + `,"leafs":[]}}`))
		case "/cgi-bin/luci/;stok=tok/api/xqnetwork/scan_mesh_node":
			w.Write([]byte(f.scan))
		case "/cgi-bin/luci/;stok=tok/api/xqnetwork/add_mesh_node":
			r.ParseForm()
			f.adds++
			f.addLocate = r.PostForm.Get("locate")
			w.Write([]byte(`{"code":0}`))
		case "/cgi-bin/luci/;stok=tok/api/xqnetwork/get_addnode_status":
			s := f.statuses[0]
			if len(f.statuses) > 1 {
				f.statuses = f.statuses[1:]
			}
			w.Write([]byte(`{"code":0,"status":` + strconv.Itoa(s) + `}`))
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}
}

func runMesh(t *testing.T, url string, args ...string) (string, error) {
	t.Helper()
	var out, errBuf bytes.Buffer
	app := &App{In: strings.NewReader(""), Out: &out, Err: &errBuf}
	err := app.Execute(context.Background(), append([]string{"--host", url, "--stok", "tok"}, args...))
	return out.String() + errBuf.String(), err
}

const oneCandidate = `{"code":0,"list":[{"mac":"44:F7:70:28:14:18","rssi":-42,"ssid":"Xiaomi_1418","model":"RD03"}]}`

func TestMeshScanListsCandidatesAndFlagsWeakSignal(t *testing.T) {
	f := &fakeMeshRouter{scan: `{"code":0,"list":[{"mac":"AA:AA:AA:AA:AA:01","rssi":-45,"ssid":"near","model":"RD03"},{"mac":"AA:AA:AA:AA:AA:02","rssi":-72,"ssid":"far","model":"RD03"}]}`}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()

	out, err := runMesh(t, srv.URL, "mesh", "scan")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out, "\n")
	if len(lines) < 3 || !strings.Contains(lines[1], "near") || strings.Contains(lines[1], "closer") || !strings.Contains(lines[2], "move closer") {
		t.Fatalf("unexpected scan output:\n%s", out)
	}

	f.scan = `{"code":0,"list":[]}`
	if out, _ := runMesh(t, srv.URL, "mesh", "scan"); !strings.Contains(out, "factory reset") {
		t.Fatalf("empty scan should explain how to make a node visible:\n%s", out)
	}
}

func TestMeshAddChecksScansAddsAndWaits(t *testing.T) {
	meshAddPollInterval = time.Millisecond
	defer func() { meshAddPollInterval = 10 * time.Second }()

	f := &fakeMeshRouter{fiveG: "0", scan: oneCandidate, statuses: []int{1, 2, 3, 0}}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()

	if _, err := runMesh(t, srv.URL, "mesh", "add", "Xiaomi_1418", "--yes"); err == nil || !strings.Contains(err.Error(), "5G") {
		t.Fatalf("5G off should be refused, got %v", err)
	}
	f.fiveG = "1"
	f.renumber = 9
	if _, err := runMesh(t, srv.URL, "mesh", "add", "Xiaomi_1418", "--yes"); err == nil || !strings.Contains(err.Error(), "9 Mesh nodes") {
		t.Fatalf("node limit should be refused, got %v", err)
	}
	f.renumber = 1
	if _, err := runMesh(t, srv.URL, "mesh", "add", "Xiaomi_1418", "--location", "garage", "--yes"); err == nil || !strings.Contains(err.Error(), "unknown location") {
		t.Fatalf("unknown location should be refused, got %v", err)
	}
	if _, err := runMesh(t, srv.URL, "mesh", "add", "nope", "--yes"); err == nil || !strings.Contains(err.Error(), "Xiaomi_1418") {
		t.Fatalf("unknown target should list scanned nodes, got %v", err)
	}
	out, err := runMesh(t, srv.URL, "mesh", "add", "44:f7:70:28:14:18", "--dry-run")
	if err != nil || !strings.Contains(out, "would add Mesh node Xiaomi_1418") || f.adds != 0 {
		t.Fatalf("dry run = %v, adds = %d:\n%s", err, f.adds, out)
	}
	if _, err := runMesh(t, srv.URL, "mesh", "add", "Xiaomi_1418"); classify(err).Code != CodeConfirmationRequired || f.adds != 0 {
		t.Fatalf("no input at the confirmation should be confirmation_required without adding, got %v (adds %d)", err, f.adds)
	}

	out, err = runMesh(t, srv.URL, "mesh", "add", "Xiaomi_1418", "--location", "书房", "--yes")
	if err != nil {
		t.Fatalf("mesh add failed: %v\n%s", err, out)
	}
	if f.adds != 1 || f.addLocate != "书房" {
		t.Fatalf("adds = %d, locate = %q", f.adds, f.addLocate)
	}
	for _, want := range []string{"connecting to the node...", "syncing Mesh configuration...", "extending the Mesh network...", "Mesh node Xiaomi_1418 added."} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "added...") {
		t.Fatalf("final status should not be printed as a progress stage:\n%s", out)
	}
}

func TestMeshAddReportsFailureAndTimeout(t *testing.T) {
	meshAddPollInterval = time.Millisecond
	defer func() { meshAddPollInterval = 10 * time.Second }()

	f := &fakeMeshRouter{fiveG: "1", scan: oneCandidate, statuses: []int{1, 4}}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()

	if _, err := runMesh(t, srv.URL, "mesh", "add", "Xiaomi_1418", "--yes"); err == nil || !strings.Contains(err.Error(), "failed") {
		t.Fatalf("status 4 should be reported as failure, got %v", err)
	}

	f.statuses = []int{2}
	if _, err := runMesh(t, srv.URL, "mesh", "add", "Xiaomi_1418", "--yes", "--timeout", "30ms"); err == nil || !strings.Contains(err.Error(), "syncing Mesh configuration") {
		t.Fatalf("timeout should name the last stage, got %v", err)
	}

	out, err := runMesh(t, srv.URL, "mesh", "add", "Xiaomi_1418", "--yes", "--no-wait")
	if err != nil || !strings.Contains(out, "started") {
		t.Fatalf("--no-wait = %v:\n%s", err, out)
	}
}
