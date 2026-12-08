package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/yldm-tech/miwifi/packages/miwifi"
	"github.com/yldm-tech/miwifi/packages/miwifi/config"
)

// App holds global flags and IO streams for the CLI.
type App struct {
	Host     string
	Stok     string
	Password string
	JSON     bool
	// Timeout bounds each HTTP request to the router; slow endpoints (Mesh scan, log bundle) keep their own longer minimum.
	Timeout time.Duration
	In      io.Reader
	Out     io.Writer
	Err     io.Writer
}

// Run executes the CLI with os.Args[1:], reports any failure and returns the process exit code. With --json the failure is written to stdout as {"ok":false,"error":{...}} so a caller parsing stdout always gets JSON; otherwise it goes to stderr as text.
func Run(args []string) int {
	app := &App{
		In:  os.Stdin,
		Out: os.Stdout,
		Err: os.Stderr,
	}
	return app.run(context.Background(), args)
}

func (a *App) run(ctx context.Context, args []string) int {
	err := a.Execute(ctx, args)
	if err == nil {
		return ExitOK
	}
	ce := classify(err)
	if a.JSON {
		body := map[string]string{"code": ce.Code, "message": ce.Error()}
		if ce.Hint != "" {
			body["hint"] = ce.Hint
		}
		_ = a.writeJSON(map[string]any{"ok": false, "error": body})
		return ce.Exit
	}
	fmt.Fprintf(a.Err, "error: %v\n", ce)
	if ce.Hint != "" {
		fmt.Fprintf(a.Err, "hint: %s\n", ce.Hint)
	}
	return ce.Exit
}

// Execute parses global flags and dispatches to the subcommand.
func (a *App) Execute(ctx context.Context, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	fs := flag.NewFlagSet("miwifi", flag.ContinueOnError)
	fs.SetOutput(a.Err)
	defaultHost := cfg.Host
	if v := strings.TrimSpace(os.Getenv("MIWIFI_HOST")); v != "" {
		defaultHost = v
	}
	fs.StringVar(&a.Host, "host", defaultHost, "router URL (e.g. http://192.168.31.1)")
	fs.StringVar(&a.Stok, "stok", strings.TrimSpace(os.Getenv("MIWIFI_STOK")), "LuCI session token (optional)")
	fs.StringVar(&a.Password, "password", os.Getenv("MIWIFI_PASSWORD"), "router admin password (optional)")
	fs.BoolVar(&a.JSON, "json", false, "output raw JSON")
	defaultTimeout := 10 * time.Second
	if v := strings.TrimSpace(os.Getenv("MIWIFI_TIMEOUT")); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			return usageError(fmt.Sprintf("invalid MIWIFI_TIMEOUT %q (use a duration such as 30s)", v))
		}
		defaultTimeout = d
	}
	fs.DurationVar(&a.Timeout, "timeout", defaultTimeout, "per-request timeout for router HTTP calls (or MIWIFI_TIMEOUT)")
	fs.Usage = func() { a.printUsage() }

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	a.Host = config.NormalizeHost(a.Host)

	rest := fs.Args()
	if len(rest) == 0 {
		a.printUsage()
		return nil
	}

	cmd, subArgs := rest[0], rest[1:]
	switch cmd {
	case "help", "-h", "--help":
		a.printUsage()
		return nil
	case "login":
		return a.cmdLogin(ctx, subArgs)
	case "logout":
		return a.cmdLogout(subArgs)
	case "status":
		return a.cmdStatus(ctx, subArgs)
	case "wifi":
		return a.cmdWiFi(ctx, subArgs)
	case "devices", "dev":
		return a.cmdDevices(ctx, subArgs)
	case "qos":
		return a.cmdQoS(ctx, subArgs)
	case "dhcp":
		return a.cmdDHCP(ctx, subArgs)
	case "nat", "portforward", "pf":
		return a.cmdNAT(ctx, subArgs)
	case "mesh":
		return a.cmdMesh(ctx, subArgs)
	case "reboot":
		return a.cmdReboot(ctx, subArgs)
	case "wan":
		return a.cmdWAN(ctx, subArgs)
	case "logs", "log":
		return a.cmdLogs(ctx, subArgs)
	case "api":
		return a.cmdAPI(ctx, subArgs)
	default:
		return usageError(fmt.Sprintf("unknown command %q (run 'miwifi help' for usage)", cmd))
	}
}

func (a *App) printUsage() {
	fmt.Fprintf(a.Out, `miwifi - CLI for Xiaomi MiWiFi routers

Usage:
  miwifi [global flags] <command> [command flags]

Global flags:
  --host <url>       Router address (default: config or %s)
  --stok <token>     Existing LuCI session token (or MIWIFI_STOK)
  --password <pwd>   Router admin password (or MIWIFI_PASSWORD / Keychain)
  --json             Output JSON

Commands:
  login              Authenticate, cache session token, and save password to Keychain
  logout             Clear cached session token (optionally remove Keychain entry)
  status             Show router hardware, uptime, CPU/memory, WAN/LAN, and speeds
  wifi               Inspect or update 2.4G/5G Wi-Fi settings and Wi-Fi 6 (ax)
  devices (dev)      List connected devices, block/unblock WAN, or set speed limits
  qos                Inspect or toggle QoS bandwidth management
  dhcp               Show DHCP pool and manage static IP-to-MAC bindings
  nat (portforward)  List, add, or remove NAT port forwarding rules
  mesh               Show Mesh topology; scan for, add or reboot Mesh nodes
  wan                Show WAN port, cable and connection; switch the WAN port (wan port)
  logs               Download the router log bundle or search its syslog (--grep)
  reboot             Reboot the router (requires confirmation or --yes)
  api                Call any LuCI API endpoint directly

Run 'miwifi <command> --help' for subcommand details.
`, config.DefaultHost)
}

func (a *App) newClient() *miwifi.Client {
	pwd := a.Password
	if pwd == "" {
		if p, err := config.LoadPassword(a.Host); err == nil && p != "" {
			pwd = p
		}
	}
	return a.newHostClient(a.Host, a.Stok, pwd, fmt.Sprintf("not authenticated for %s", a.Host), "run 'miwifi login' or set MIWIFI_PASSWORD / MIWIFI_STOK")
}

// newHostClient builds a client for host that starts from token (or the host's cached session) and logs in again with password when the token is missing or expired, caching the new token under host. re-login with an empty password fails with auth_required carrying noAuth and hint.
func (a *App) newHostClient(host, token, password, noAuth, hint string) *miwifi.Client {
	if token == "" {
		if cached, err := config.LoadSession(host); err == nil {
			token = cached
		}
	}
	client := miwifi.NewClient(host, token)
	if a.Timeout > 0 {
		client.HTTP.Timeout = a.Timeout
	}
	client.ReauthFunc = func(ctx context.Context) (string, error) {
		if password == "" {
			return "", authRequired(noAuth, hint)
		}
		tok, err := client.Login(ctx, password)
		if err != nil {
			return "", err
		}
		_ = config.SaveSession(host, tok)
		return tok, nil
	}
	return client
}

func (a *App) writeJSON(v any) error {
	enc := json.NewEncoder(a.Out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func (a *App) newTabWriter() *tabwriter.Writer {
	return tabwriter.NewWriter(a.Out, 0, 2, 2, ' ', 0)
}

// confirm asks a yes/no question on stdin. An explicit answer decides; end of input with nothing typed (no terminal, or stdin closed as when an agent runs the command) fails with confirmation_required instead of silently counting as "no", so a caller never mistakes an unconfirmed write for a success.
func (a *App) confirm(prompt string, autoYes bool) (bool, error) {
	if autoYes {
		return true, nil
	}
	fmt.Fprintf(a.Err, "%s [y/N]: ", prompt)
	r := bufio.NewReader(a.In)
	line, err := r.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	if errors.Is(err, io.EOF) && strings.TrimSpace(line) == "" {
		fmt.Fprintln(a.Err)
		return false, confirmationRequired(prompt)
	}
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "y" || ans == "yes", nil
}

// readPasswordPrompt reads a password from stdin. End of input with nothing typed fails with auth_required naming hint, rather than returning an empty password that fails later as a confusing login error.
func (a *App) readPasswordPrompt(prompt, hint string) (string, error) {
	pwd, err := a.readSecretLine(prompt)
	if err != nil {
		return "", err
	}
	if pwd == "" {
		return "", authRequired("a password is required but none was provided", hint)
	}
	return pwd, nil
}

func (a *App) readSecretLine(prompt string) (string, error) {
	fmt.Fprint(a.Err, prompt)
	// Try disabling TTY echo via stty when stdin is a terminal.
	if f, ok := a.In.(*os.File); ok {
		if st, err := f.Stat(); err == nil && (st.Mode()&os.ModeCharDevice) != 0 {
			_ = runStty("-echo")
			defer func() {
				_ = runStty("echo")
				fmt.Fprintln(a.Err)
			}()
		}
	}
	r := bufio.NewReader(a.In)
	line, err := r.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func runStty(arg string) error {
	cmd := exec.Command("stty", arg)
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func formatBytes(b int64) string {
	const (
		kb = 1024.0
		mb = kb * 1024
		gb = mb * 1024
		tb = gb * 1024
	)
	f := float64(b)
	switch {
	case f >= tb:
		return fmt.Sprintf("%.2f TB", f/tb)
	case f >= gb:
		return fmt.Sprintf("%.2f GB", f/gb)
	case f >= mb:
		return fmt.Sprintf("%.2f MB", f/mb)
	case f >= kb:
		return fmt.Sprintf("%.1f KB", f/kb)
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func formatSpeed(bytesPerSec int64) string {
	if bytesPerSec <= 0 {
		return "0 B/s"
	}
	return formatBytes(bytesPerSec) + "/s"
}

func formatDurationSeconds(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	d := time.Duration(sec) * time.Second
	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour
	hours := d / time.Hour
	d -= hours * time.Hour
	mins := d / time.Minute
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, mins)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm", mins)
}

func maskSecret(s string) string {
	if s == "" {
		return "(none)"
	}
	if len(s) <= 4 {
		return "****"
	}
	return s[:2] + strings.Repeat("*", len(s)-4) + s[len(s)-2:]
}

func parseBoolFlag(v string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "on", "yes":
		return true, nil
	case "0", "false", "off", "no":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean value %q (use true/false or on/off)", v)
	}
}

func parseProto(s string) (int, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "tcp":
		return 1, nil
	case "2", "udp":
		return 2, nil
	case "3", "both", "tcp+udp", "tcp/udp", "all":
		return 3, nil
	default:
		return 0, fmt.Errorf("invalid proto %q (use tcp, udp, or both)", s)
	}
}

func protoName(p int) string {
	switch p {
	case 1:
		return "TCP"
	case 2:
		return "UDP"
	case 3:
		return "TCP+UDP"
	default:
		return fmt.Sprintf("%d", p)
	}
}

// parseFlags parses flags even when interleaved with positional arguments
// (e.g. `devices block MacBook --dry-run`), stopping flag scanning after `--`.
func parseFlags(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	cur := args
	for len(cur) > 0 {
		if err := fs.Parse(cur); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		if rest[0] == "--" {
			pos = append(pos, rest[1:]...)
			break
		}
		// fs.Parse stopped at a positional argument; keep it and continue scanning.
		pos = append(pos, rest[0])
		cur = rest[1:]
	}
	return pos, nil
}

func parseOptionalBool(s string) (*bool, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	b, err := parseBoolFlag(s)
	if err != nil {
		return nil, err
	}
	return &b, nil
}
