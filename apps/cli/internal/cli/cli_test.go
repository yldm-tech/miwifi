package cli

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
