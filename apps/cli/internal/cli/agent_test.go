package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestConfirmNeedsAnExplicitAnswer(t *testing.T) {
	cases := []struct {
		in      string
		want    bool
		errCode string
	}{
		{in: "", errCode: CodeConfirmationRequired},
		{in: "y\n", want: true},
		{in: "yes", want: true},
		{in: "n\n", want: false},
		{in: "\n", want: false},
	}
	for _, c := range cases {
		app := &App{In: strings.NewReader(c.in), Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}
		got, err := app.confirm("Do it?", false)
		if c.errCode != "" {
			if err == nil || classify(err).Code != c.errCode || classify(err).Exit != ExitConfirmationRequired {
				t.Fatalf("confirm(%q) error = %v, want %s", c.in, err, c.errCode)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Fatalf("confirm(%q) = %v, %v; want %v", c.in, got, err, c.want)
		}
	}
}

func TestPasswordPromptRefusesEmptyInput(t *testing.T) {
	app := &App{In: strings.NewReader(""), Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}
	_, err := app.readPasswordPrompt("Password: ", "pass --password")
	ce := classify(err)
	if err == nil || ce.Code != CodeAuthRequired || ce.Exit != ExitAuth || ce.Hint != "pass --password" {
		t.Fatalf("empty password prompt = %v (%+v)", err, ce)
	}
	app = &App{In: strings.NewReader("secret\n"), Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}
	if pwd, err := app.readPasswordPrompt("Password: ", ""); err != nil || pwd != "secret" {
		t.Fatalf("typed password = %q, %v", pwd, err)
	}
}

func TestRunReportsErrorsWithCodesAndExitStatus(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("MIWIFI_PASSWORD", "")

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/xqsystem/reboot") {
			w.Write([]byte(`{"code":0}`))
			return
		}
		time.Sleep(200 * time.Millisecond)
	}))
	defer slow.Close()
	empty := httptest.NewServer(http.NotFoundHandler())
	defer empty.Close()

	run := func(args ...string) (int, string, string) {
		var out, errBuf bytes.Buffer
		app := &App{In: strings.NewReader(""), Out: &out, Err: &errBuf}
		code := app.run(context.Background(), args)
		return code, out.String(), errBuf.String()
	}

	// A write without --yes and without input exits 3 and changes nothing.
	code, out, _ := run("--host", slow.URL, "--stok", "tok", "--json", "reboot")
	var env struct {
		OK    bool `json:"ok"`
		Error struct {
			Code, Message, Hint string
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("--json error output is not JSON: %v\n%s", err, out)
	}
	if code != ExitConfirmationRequired || env.OK || env.Error.Code != CodeConfirmationRequired || !strings.Contains(env.Error.Hint, "--yes") {
		t.Fatalf("reboot without confirmation: exit %d, %+v", code, env)
	}

	// Without --json the error and hint go to stderr and stdout stays empty.
	code, out, stderr := run("--host", slow.URL, "--stok", "tok", "reboot")
	if code != ExitConfirmationRequired || out != "" || !strings.Contains(stderr, "error: confirmation required") || !strings.Contains(stderr, "hint: pass --yes") {
		t.Fatalf("text error: exit %d, stdout %q, stderr %q", code, out, stderr)
	}

	// No token and no password exits 4.
	code, out, _ = run("--host", empty.URL, "--json", "status")
	if code != ExitAuth || !strings.Contains(out, `"auth_required"`) {
		t.Fatalf("missing auth: exit %d\n%s", code, out)
	}

	// Usage errors exit 2.
	code, _, _ = run("--host", empty.URL, "frobnicate")
	if code != ExitUsage {
		t.Fatalf("unknown command: exit %d, want %d", code, ExitUsage)
	}
}

func TestClassifyRouterTimeoutsAndRefusals(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer slow.Close()
	c := &http.Client{Timeout: 20 * time.Millisecond}
	_, err := c.Get(slow.URL)
	if ce := classify(err); ce.Code != CodeUnreachable || ce.Exit != ExitUnreachable || !strings.Contains(ce.Hint, "retrying") {
		t.Fatalf("timeout classified as %+v", ce)
	}

	closed := httptest.NewServer(http.NotFoundHandler())
	addr := closed.URL
	closed.Close()
	_, err = http.Get(addr)
	if ce := classify(err); ce.Code != CodeUnreachable || ce.Exit != ExitUnreachable {
		t.Fatalf("connection refused classified as %+v", ce)
	}
}
