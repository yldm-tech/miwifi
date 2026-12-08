package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// fakeWANRouter models the selectable WAN port: the upstream cable sits in cablePort, and wanPort is the port assigned to the WAN. The WAN connects only when they match.
type fakeWANRouter struct {
	cablePort string
	wanPort   string
	swaps     []string
	logBundle []byte
}

func (f *fakeWANRouter) connected() bool { return f.cablePort == f.wanPort }

func (f *fakeWANRouter) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/luci/;stok=tok/api/xqnetwork/wan_info":
			status := "0"
			if f.connected() {
				status = "1"
			}
			w.Write([]byte(`{"code":0,"info":{"status":` + status + `,"link":1,"gateWay":"192.168.0.1","uptime":42,"details":{"wanType":"dhcp"},"ipv4":[{"ip":"192.168.0.2","mask":"255.255.255.0"}]}}`))
		case "/cgi-bin/luci/;stok=tok/api/xqnetwork/wan_link":
			// The cable on the LAN-assigned port still shows link on some firmware; model the RA72 incident where the WAN port has link from the bridge but no WAN.
			w.Write([]byte(`{"code":0,"link":1}`))
		case "/cgi-bin/luci/;stok=tok/api/xqnetwork/get_wan_port_status":
			if f.connected() && r.URL.Query().Get("mode") == f.wanPort {
				w.Write([]byte(`{"code":1}`))
				return
			}
			w.Write([]byte(`{"code":99}`))
		case "/cgi-bin/luci/;stok=tok/api/xqnetwork/set_wan_lan_swap":
			r.ParseForm()
			f.swaps = append(f.swaps, r.PostForm.Get("mode"))
			f.wanPort = r.PostForm.Get("mode")
			w.Write([]byte(`{"code":0}`))
		case "/cgi-bin/luci/;stok=tok/api/misystem/sys_log":
			w.Write([]byte(`{"code":0,"path":"192.168.31.1/backup/log/2026-12-08--15:21:25.tar.gz"}`))
		case "/backup/log/2026-12-08--15:21:25.tar.gz":
			w.Write(f.logBundle)
		case "/cgi-bin/luci/;stok=tok/api/misystem/newstatus":
			w.Write([]byte(`{"code":0,"2g":{"ssid":"home","pssswd":"hunter22"},"5g":{"ssid":"home"},"count":3}`))
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}
}

func TestWANStatusExplainsPortMismatch(t *testing.T) {
	f := &fakeWANRouter{cablePort: "2.5G", wanPort: "1G"}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()

	out, err := runMesh(t, srv.URL, "wan")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"none connected", "Connected:  false", "not connected", "miwifi wan port"} {
		if !strings.Contains(out, want) {
			t.Fatalf("wan status missing %q:\n%s", want, out)
		}
	}

	f.wanPort = "2.5G"
	out, err = runMesh(t, srv.URL, "--json", "wan")
	var st wanState
	if err != nil || json.Unmarshal([]byte(out), &st) != nil {
		t.Fatalf("wan --json: %v\n%s", err, out)
	}
	if !st.Connected || st.Port != "2.5G" || st.IP != "192.168.0.2" || st.Problem != "" {
		t.Fatalf("connected state = %+v", st)
	}
}

func TestWANPortSwitchesAndWaits(t *testing.T) {
	wanPollInterval = time.Millisecond
	defer func() { wanPollInterval = 5 * time.Second }()

	f := &fakeWANRouter{cablePort: "2.5G", wanPort: "1G"}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()

	out, err := runMesh(t, srv.URL, "wan", "port", "2.5G", "--dry-run")
	if err != nil || !strings.Contains(out, "would assign the WAN to the 2.5G port and the 1G port to the LAN") || len(f.swaps) != 0 {
		t.Fatalf("dry run = %v, swaps %v:\n%s", err, f.swaps, out)
	}
	if _, err := runMesh(t, srv.URL, "wan", "port", "2.5G"); classify(err).Code != CodeConfirmationRequired || len(f.swaps) != 0 {
		t.Fatalf("no input should need confirmation, got %v (swaps %v)", err, f.swaps)
	}
	if _, err := runMesh(t, srv.URL, "wan", "port", "10G", "--yes"); classify(err).Code != CodeUsage {
		t.Fatalf("unknown port should be a usage error, got %v", err)
	}

	out, err = runMesh(t, srv.URL, "wan", "port", "2.5g", "--yes")
	if err != nil || len(f.swaps) != 1 || f.swaps[0] != "2.5G" || !strings.Contains(out, "connected on the 2.5G port (192.168.0.2)") {
		t.Fatalf("switch = %v, swaps %v:\n%s", err, f.swaps, out)
	}

	// Already on the target port: nothing is sent.
	out, _ = runMesh(t, srv.URL, "wan", "port", "2.5G", "--yes")
	if len(f.swaps) != 1 || !strings.Contains(out, "nothing to do") {
		t.Fatalf("repeat switch should be a no-op, swaps %v:\n%s", f.swaps, out)
	}

	// Switching to a port without the cable never connects: outcome_unknown, not success.
	_, err = runMesh(t, srv.URL, "wan", "port", "1G", "--yes", "--timeout", "30ms")
	if ce := classify(err); ce.Code != CodeOutcomeUnknown || ce.Exit != ExitOutcomeUnknown {
		t.Fatalf("switch to a port without the cable = %+v", ce)
	}
}

func makeBundle(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		data := []byte(body)
		if strings.HasSuffix(name, ".gz") {
			var z bytes.Buffer
			zw := gzip.NewWriter(&z)
			zw.Write(data)
			zw.Close()
			data = z.Bytes()
		}
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(data)), Typeflag: tar.TypeReg})
		tw.Write(data)
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func TestLogsSavesBundleAndGrepsSyslogOnly(t *testing.T) {
	now := time.Now()
	old := now.Add(-5*time.Hour).Format("2006-01-02T15:04:05") + "+09:00"
	recent := now.Add(-10*time.Minute).Format("2006-01-02T15:04:05") + "+09:00"
	bundle := makeBundle(t, map[string]string{
		"data/usr/log/messages":      recent + " XiaoQiang wanlan_swap: toWan\n" + recent + " XiaoQiang hostapd: wpa_passphrase=hunter22 eth1\n",
		"data/usr/log/messages.1.gz": old + " XiaoQiang netifd: Network device 'eth1' link is down\n",
		"tmp/run/hostapd-wl1.conf":   "eth1 wpa_passphrase=hunter22\n",
	})
	f := &fakeWANRouter{cablePort: "2.5G", wanPort: "2.5G", logBundle: bundle}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()

	// Saving writes the bundle with 0600 permissions.
	p := filepath.Join(t.TempDir(), "logs.tar.gz")
	if _, err := runMesh(t, srv.URL, "logs", "--out", p); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil || fi.Mode().Perm() != 0o600 || fi.Size() != int64(len(bundle)) {
		t.Fatalf("saved bundle: %v, %v", fi, err)
	}

	// Grep reads rotated syslog in time order, skips config files, and withholds credential lines.
	out, err := runMesh(t, srv.URL, "logs", "--grep", "eth1|wanlan")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "hunter22") {
		t.Fatalf("credential leaked:\n%s", out)
	}
	if !regexp.MustCompile(`(?s)link is down.*toWan`).MatchString(out) || !strings.Contains(out, "1 matching lines withheld") {
		t.Fatalf("unexpected grep output:\n%s", out)
	}

	out, _ = runMesh(t, srv.URL, "logs", "--grep", "eth1|wanlan", "--since", "1h")
	if strings.Contains(out, "link is down") || !strings.Contains(out, "toWan") {
		t.Fatalf("--since should drop older lines:\n%s", out)
	}
	if _, err := runMesh(t, srv.URL, "logs", "--since", "1h"); classify(err).Code != CodeUsage {
		t.Fatalf("--since without --grep should be a usage error, got %v", err)
	}
}

func TestAPIMasksSecretsUnlessAsked(t *testing.T) {
	f := &fakeWANRouter{}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()

	out, err := runMesh(t, srv.URL, "api", "misystem/newstatus")
	if err != nil || strings.Contains(out, "hunter22") || !strings.Contains(out, `"pssswd": "***"`) || !strings.Contains(out, `"ssid": "home"`) {
		t.Fatalf("api should mask the misspelled password field, got %v:\n%s", err, out)
	}
	out, _ = runMesh(t, srv.URL, "api", "--show-secrets", "misystem/newstatus")
	if !strings.Contains(out, "hunter22") {
		t.Fatalf("--show-secrets should print the field:\n%s", out)
	}
}

func TestMaskSecretsKeys(t *testing.T) {
	in := map[string]any{"password": "a", "pssswd": "b", "wpa_psk": "c", "token": "d", "keyword": "kept", "ssid": "kept", "nested": []any{map[string]any{"pwd": 1.0}}, "keys": map[string]any{"ssid": "kept"}}
	got, _ := json.Marshal(maskSecrets(in))
	s := string(got)
	for _, leaked := range []string{`"a"`, `"b"`, `"c"`, `"d"`, `:1`} {
		if strings.Contains(s, leaked) {
			t.Fatalf("%s leaked in %s", leaked, s)
		}
	}
	if strings.Count(s, "kept") != 3 {
		t.Fatalf("non-secret values should be kept: %s", s)
	}
}
