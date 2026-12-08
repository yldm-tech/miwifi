package cli

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yldm-tech/miwifi/packages/miwifi"
	"github.com/yldm-tech/miwifi/packages/miwifi/config"
)

func runApp(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var out, errBuf bytes.Buffer
	app := &App{In: strings.NewReader(""), Out: &out, Err: &errBuf}
	err := app.Execute(context.Background(), args)
	return out.String(), errBuf.String(), err
}

func TestTimeoutFlagAndEnvBoundRouterCalls(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.Write([]byte(`{"code":0,"bsd":0,"info":[]}`))
	}))
	defer srv.Close()
	base := []string{"--host", srv.URL, "--stok", "tok"}

	if _, _, err := runApp(t, append(base, "--timeout", "50ms", "wifi")...); err == nil {
		t.Fatal("expected --timeout 50ms to fail a 300ms request")
	}
	if _, _, err := runApp(t, append(base, "--timeout", "5s", "wifi")...); err != nil {
		t.Fatalf("--timeout 5s should allow a 300ms request: %v", err)
	}

	t.Setenv("MIWIFI_TIMEOUT", "50ms")
	if _, _, err := runApp(t, append(base, "wifi")...); err == nil {
		t.Fatal("expected MIWIFI_TIMEOUT=50ms to fail a 300ms request")
	}
	// The flag wins over the environment.
	if _, _, err := runApp(t, append(base, "--timeout", "5s", "wifi")...); err != nil {
		t.Fatalf("--timeout should override MIWIFI_TIMEOUT: %v", err)
	}

	t.Setenv("MIWIFI_TIMEOUT", "soon")
	_, _, err := runApp(t, append(base, "wifi")...)
	var ce *CLIError
	if !errors.As(err, &ce) || ce.Exit != ExitUsage {
		t.Fatalf("invalid MIWIFI_TIMEOUT should be a usage error, got %v", err)
	}
}

func loginServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/luci/web":
			w.Write([]byte(`<script>var deviceId = 'aa:bb:cc:dd:ee:ff'; key: 'a2ffa5c9be07488bbb04a3a47d3c5f6a'; newEncryptMode = 1; CryptoJS.SHA256</script>`))
		case "/cgi-bin/luci/api/xqsystem/login":
			r.ParseForm()
			if r.FormValue("password") != miwifi.HashPassword("pw", miwifi.DefaultPublicKey, r.FormValue("nonce"), true) {
				w.Write([]byte(`{"code":401,"msg":"not auth"}`))
				return
			}
			w.Write([]byte(`{"code":0,"token":"tok"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestLoginKeepsAnExistingDefaultHost(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	mainSrv, nodeSrv := loginServer(t), loginServer(t)
	login := func(host string, extra ...string) string {
		t.Helper()
		out, _, err := runApp(t, append([]string{"login", "--host", host, "--password", "pw", "--save=false"}, extra...)...)
		if err != nil {
			t.Fatalf("login %s: %v", host, err)
		}
		return out
	}
	defaultHost := func() string {
		t.Helper()
		cfg, err := config.Load()
		if err != nil {
			t.Fatal(err)
		}
		return cfg.Host
	}
	mainHost, nodeHost := config.NormalizeHost(mainSrv.URL), config.NormalizeHost(nodeSrv.URL)

	// No config yet: the first login picks the default.
	login(mainSrv.URL)
	if got := defaultHost(); got != mainHost {
		t.Fatalf("first login should set the default host to %s, got %s", mainHost, got)
	}

	// Logging in to another router (a Mesh node) keeps the default and says so.
	out := login(nodeSrv.URL)
	if got := defaultHost(); got != mainHost {
		t.Fatalf("login to a second host changed the default to %s", got)
	}
	if !strings.Contains(out, "--default") {
		t.Fatalf("expected a note about --default, got:\n%s", out)
	}

	login(nodeSrv.URL, "--default")
	if got := defaultHost(); got != nodeHost {
		t.Fatalf("--default should switch the default to %s, got %s", nodeHost, got)
	}
}

func TestStatusShowsWorkMode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/luci/;stok=tok/api/misystem/status":
			w.Write([]byte(`{"code":0,"hardware":{"platform":"RD03","version":"1.0.1"},"upTime":"60"}`))
		case "/cgi-bin/luci/;stok=tok/api/xqnetwork/get_netmode":
			w.Write([]byte(`{"code":0,"netmode":1}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	out, _, err := runApp(t, "--host", srv.URL, "--stok", "tok", "status")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if !strings.Contains(out, "Mode:") || !strings.Contains(out, "wireless repeater") {
		t.Fatalf("expected the work mode in status, got:\n%s", out)
	}

	out, _, err = runApp(t, "--host", srv.URL, "--stok", "tok", "--json", "status")
	if err != nil {
		t.Fatalf("status --json: %v", err)
	}
	if !strings.Contains(out, `"mode": "wireless repeater"`) || !strings.Contains(out, `"netmode": 1`) {
		t.Fatalf("expected mode in JSON status, got:\n%s", out)
	}
}
