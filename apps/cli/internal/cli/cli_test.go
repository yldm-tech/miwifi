package cli

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yldm-tech/miwifi/packages/miwifi"
	"github.com/yldm-tech/miwifi/packages/miwifi/config"
)

func TestCLIReadAndDryRunCommands(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/luci/api/xqsystem/init_info":
			w.Write([]byte(`{"code":0,"hardware":"RA72","romversion":"1.0.122","routername":"miwifi"}`))
		case "/cgi-bin/luci/;stok=tok123/api/xqnetwork/wifi_detail_all":
			w.Write([]byte(`{"code":0,"bsd":0,"info":[
				{"status":"1","ssid":"Home2G","password":"secret123","encryption":"mixed-psk","channel":"0","bandwidth":"0","hidden":"0","txpwr":"max","ax":"1","channelInfo":{"channel":6,"bandwidth":40}},
				{"status":"1","ssid":"Home5G","password":"secret456","encryption":"mixed-psk","channel":"36","bandwidth":"80","hidden":"0","txpwr":"max","ax":"1","channelInfo":{"channel":36,"bandwidth":80}}
			]}`))
		case "/cgi-bin/luci/;stok=tok123/api/misystem/devicelist":
			w.Write([]byte(`{"code":0,"list":[
				{"mac":"AA:BB:CC:DD:EE:01","name":"MacBook","online":1,"authority":{"wan":1},"ip":[{"ip":"192.168.31.10","active":1}],"statistics":{"downspeed":"1024","upspeed":"512","online":"3600"}},
				{"mac":"AA:BB:CC:DD:EE:02","name":"OldPhone","online":0,"authority":{"wan":0},"ip":[{"ip":"192.168.31.11","active":0}],"statistics":{"downspeed":"0","upspeed":"0","online":"0"}}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	run := func(args ...string) (string, error) {
		var out, errBuf bytes.Buffer
		app := &App{In: strings.NewReader(""), Out: &out, Err: &errBuf}
		full := append([]string{"--host", srv.URL, "--stok", "tok123"}, args...)
		err := app.Execute(context.Background(), full)
		return out.String(), err
	}

	// Wi-Fi list masks passwords by default.
	out, err := run("wifi")
	if err != nil {
		t.Fatalf("wifi failed: %v", err)
	}
	if strings.Contains(out, "secret123") || !strings.Contains(out, "se*****23") {
		t.Fatalf("expected masked password in wifi output, got:\n%s", out)
	}

	// Wi-Fi dry-run previews merged params without posting.
	out, err = run("wifi", "set", "--band", "5g", "--ssid", "New5G", "--dry-run")
	if err != nil {
		t.Fatalf("wifi set --dry-run failed: %v", err)
	}
	if !strings.Contains(out, "ssid2 = New5G") || !strings.Contains(out, "ssid1 = Home2G") {
		t.Fatalf("unexpected dry-run output:\n%s", out)
	}

	// Devices list filters offline by default and resolves name for dry-run block.
	out, err = run("devices")
	if err != nil {
		t.Fatalf("devices failed: %v", err)
	}
	if !strings.Contains(out, "MacBook") || strings.Contains(out, "OldPhone") {
		t.Fatalf("unexpected devices output:\n%s", out)
	}

	out, err = run("devices", "block", "MacBook", "--dry-run")
	if err != nil {
		t.Fatalf("devices block --dry-run failed: %v", err)
	}
	if !strings.Contains(out, "AA:BB:CC:DD:EE:01") {
		t.Fatalf("expected resolved MAC in dry-run output, got:\n%s", out)
	}
}

func TestMeshRebootLogsInToTheNodeItself(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("HOME", cache)
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("XDG_CONFIG_HOME", cache)
	t.Setenv("MIWIFI_NODE_PASSWORD", "")

	var nodeReboots, nodeLogins, mainReboots int
	node := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/luci/web":
			w.Write([]byte(`<script>var deviceId = 'aa:bb:cc:dd:ee:ff'; key: 'a2ffa5c9be07488bbb04a3a47d3c5f6a'; newEncryptMode = 1; CryptoJS.SHA256</script>`))
		case "/cgi-bin/luci/api/xqsystem/login":
			nodeLogins++
			r.ParseForm()
			want := miwifi.HashPassword("node-pass", miwifi.DefaultPublicKey, r.FormValue("nonce"), true)
			if r.FormValue("password") != want {
				w.Write([]byte(`{"code":401,"msg":"not auth"}`))
				return
			}
			w.Write([]byte(`{"code":0,"token":"node-tok"}`))
		case "/cgi-bin/luci/;stok=node-tok/api/xqsystem/reboot":
			nodeReboots++
			w.Write([]byte(`{"code":0}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer node.Close()
	nodeAddr := strings.TrimPrefix(node.URL, "http://")

	main := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/luci/;stok=main-tok/api/misystem/topo_graph":
			w.Write([]byte(`{"code":0,"graph":{"name":"main","ip":"192.168.31.1","hardware":"RA72","leafs":[
				{"name":"studio_plus","ip":"` + nodeAddr + `","hardware":"RD03","leafs":null}
			]}}`))
		case "/cgi-bin/luci/;stok=main-tok/api/xqsystem/reboot":
			mainReboots++
			w.Write([]byte(`{"code":0}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer main.Close()

	run := func(stdin string, args ...string) (string, error) {
		var out, errBuf bytes.Buffer
		app := &App{In: strings.NewReader(stdin), Out: &out, Err: &errBuf}
		err := app.Execute(context.Background(), append([]string{"--host", main.URL, "--stok", "main-tok"}, args...))
		return out.String() + errBuf.String(), err
	}

	out, err := run("", "mesh", "reboot", "STUDIO_PLUS", "--dry-run")
	if err != nil {
		t.Fatalf("dry run failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "would reboot Mesh node studio_plus") || nodeLogins+nodeReboots != 0 {
		t.Fatalf("dry run touched the node or printed the wrong target:\n%s", out)
	}

	if _, err := run("", "mesh", "reboot", "nope", "--yes"); err == nil || !strings.Contains(err.Error(), "studio_plus") {
		t.Fatalf("unknown node should list known nodes, got %v", err)
	}

	_, err = run("", "mesh", "reboot", "studio_plus", "--yes", "--node-password", "wrong")
	if ce := classify(err); err == nil || ce.Code != CodeAuthFailed || ce.Exit != ExitAuth || !strings.Contains(ce.Hint, "own admin password") {
		t.Fatalf("wrong node password should be auth_failed with a hint about separate credentials, got %v", err)
	}

	// The password is read from the prompt when neither flag, env, Keychain nor cached session supplies one.
	out, err = run("node-pass\n", "mesh", "reboot", nodeAddr, "--yes")
	if err != nil {
		t.Fatalf("mesh reboot failed: %v\n%s", err, out)
	}
	if nodeReboots != 1 || mainReboots != 0 {
		t.Fatalf("node reboots = %d, main reboots = %d; want 1 and 0", nodeReboots, mainReboots)
	}

	// The node token is cached under the node's host without evicting other hosts.
	if got, _ := config.LoadSession(node.URL); got != "node-tok" {
		t.Fatalf("cached node token = %q, want node-tok", got)
	}
	logins := nodeLogins
	if _, err := run("", "mesh", "reboot", "studio_plus", "--yes"); err != nil {
		t.Fatalf("second reboot with cached node session failed: %v", err)
	}
	if nodeLogins != logins || nodeReboots != 2 {
		t.Fatalf("second reboot should reuse the cached node session (logins %d -> %d, reboots %d)", logins, nodeLogins, nodeReboots)
	}
}
