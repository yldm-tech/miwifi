package miwifi

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultPublicKey = "a2ffa5c9be07488bbb04a3a47d3c5f6a"
	defaultDeviceID  = "00:00:00:00:00:00"
)

var (
	// ErrAuthRequired indicates the current stok is missing or expired.
	ErrAuthRequired = errors.New("authentication required or token expired")

	reLoginKey      = regexp.MustCompile(`key:\s*['"]([a-fA-F0-9]+)['"]`)
	reDeviceID      = regexp.MustCompile(`var\s+deviceId\s*=\s*['"]([^'"]+)['"]`)
	reNewEncrypt    = regexp.MustCompile(`newEncryptMode\s*=\s*['"]?1['"]?`)
	reCryptoSHA256  = regexp.MustCompile(`CryptoJS\.SHA256`)
)

// APIError is returned when the router responds with a non-zero code.
type APIError struct {
	Path string
	Code int
	Msg  string
}

func (e *APIError) Error() string {
	if e.Msg != "" {
		return fmt.Sprintf("miwifi %s: code %d (%s)", e.Path, e.Code, e.Msg)
	}
	return fmt.Sprintf("miwifi %s: code %d", e.Path, e.Code)
}

// LoginParams contains crypto parameters scraped from the router login page.
type LoginParams struct {
	Key            string
	DeviceID       string
	NewEncryptMode bool
}

// Client talks to a Xiaomi MiWiFi LuCI router.
type Client struct {
	Host       string
	Token      string
	HTTP       *http.Client
	ReauthFunc func(ctx context.Context) (string, error)
}

// NewClient constructs a MiWiFi client with a sane timeout.
func NewClient(host, token string) *Client {
	return &Client{
		Host:  strings.TrimRight(host, "/"),
		Token: strings.TrimSpace(token),
		HTTP: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// InitInfo fetches unauthenticated basic router information.
func (c *Client) InitInfo(ctx context.Context) (*InitInfo, error) {
	raw, err := c.doRaw(ctx, http.MethodGet, c.Host+"/cgi-bin/luci/api/xqsystem/init_info", nil)
	if err != nil {
		return nil, err
	}
	var info InitInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, fmt.Errorf("decode init_info: %w", err)
	}
	if info.Code != 0 {
		return nil, &APIError{Path: "xqsystem/init_info", Code: info.Code}
	}
	return &info, nil
}

// FetchLoginParams scrapes key, deviceId, and encryption mode from the login page.
func (c *Client) FetchLoginParams(ctx context.Context) LoginParams {
	params := LoginParams{
		Key:      DefaultPublicKey,
		DeviceID: defaultDeviceID,
	}
	raw, err := c.doRaw(ctx, http.MethodGet, c.Host+"/cgi-bin/luci/web", nil)
	if err != nil {
		return params
	}
	html := string(raw)
	if m := reLoginKey.FindStringSubmatch(html); len(m) == 2 {
		params.Key = m[1]
	}
	if m := reDeviceID.FindStringSubmatch(html); len(m) == 2 && m[1] != "" {
		params.DeviceID = m[1]
	}
	if reNewEncrypt.MatchString(html) && reCryptoSHA256.MatchString(html) {
		params.NewEncryptMode = true
	}
	return params
}

// BuildNonce constructs a MiWiFi login nonce: 0_<deviceId>_<unix>_<rand>.
func BuildNonce(deviceID string, now time.Time) string {
	if deviceID == "" {
		deviceID = defaultDeviceID
	}
	nBig, err := rand.Int(rand.Reader, big.NewInt(10000))
	rnd := int64(0)
	if err == nil {
		rnd = nBig.Int64()
	}
	return fmt.Sprintf("0_%s_%d_%d", deviceID, now.Unix(), rnd)
}

// HashPassword computes MiWiFi's double-hashed login password (SHA1 or SHA256).
func HashPassword(password, key, nonce string, sha256Mode bool) string {
	if key == "" {
		key = DefaultPublicKey
	}
	if sha256Mode {
		first := sha256Hex(password + key)
		return sha256Hex(nonce + first)
	}
	first := sha1Hex(password + key)
	return sha1Hex(nonce + first)
}

func sha1Hex(s string) string {
	sum := sha1.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// Login authenticates with the router admin password and updates Client.Token.
func (c *Client) Login(ctx context.Context, password string) (string, error) {
	if password == "" {
		return "", errors.New("router password is empty")
	}
	params := c.FetchLoginParams(ctx)
	nonce := BuildNonce(params.DeviceID, time.Now())
	hashed := HashPassword(password, params.Key, nonce, params.NewEncryptMode)

	form := url.Values{}
	form.Set("username", "admin")
	form.Set("password", hashed)
	form.Set("logtype", "2")
	form.Set("nonce", nonce)

	raw, err := c.doRaw(ctx, http.MethodPost, c.Host+"/cgi-bin/luci/api/xqsystem/login", form)
	if err != nil {
		return "", err
	}
	var resp LoginResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", fmt.Errorf("decode login response: %w", err)
	}
	if resp.Code != 0 {
		return "", &APIError{Path: "xqsystem/login", Code: resp.Code, Msg: resp.Msg}
	}
	if resp.Token == "" {
		return "", errors.New("login succeeded but response token is empty")
	}
	c.Token = resp.Token
	return resp.Token, nil
}

// Call invokes an authenticated LuCI API endpoint (e.g. "misystem/status") and returns the raw JSON body.
// If the token is missing or expired and ReauthFunc is configured, it re-authenticates once and retries.
func (c *Client) Call(ctx context.Context, method, apiPath string, params url.Values) ([]byte, error) {
	cleanPath := strings.TrimLeft(apiPath, "/")
	cleanPath = strings.TrimPrefix(cleanPath, "api/")

	if c.Token == "" {
		if err := c.tryReauth(ctx); err != nil {
			return nil, err
		}
	}

	raw, err := c.callOnce(ctx, method, cleanPath, params)
	if errors.Is(err, ErrAuthRequired) && c.ReauthFunc != nil {
		if rerr := c.tryReauth(ctx); rerr != nil {
			return nil, rerr
		}
		return c.callOnce(ctx, method, cleanPath, params)
	}
	return raw, err
}

func (c *Client) tryReauth(ctx context.Context) error {
	if c.ReauthFunc == nil {
		return ErrAuthRequired
	}
	tok, err := c.ReauthFunc(ctx)
	if err != nil {
		return err
	}
	c.Token = tok
	return nil
}

func (c *Client) callOnce(ctx context.Context, method, cleanPath string, params url.Values) ([]byte, error) {
	endpoint := fmt.Sprintf("%s/cgi-bin/luci/;stok=%s/api/%s", c.Host, url.PathEscape(c.Token), cleanPath)
	raw, err := c.doRaw(ctx, method, endpoint, params)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(raw)
	// Expired sessions on some MiWiFi builds redirect/return an HTML login page instead of JSON.
	if len(trimmed) > 0 && trimmed[0] == '<' {
		return nil, ErrAuthRequired
	}
	var env APIResponse
	if err := json.Unmarshal(trimmed, &env); err == nil {
		if env.Code == 401 {
			return nil, ErrAuthRequired
		}
		if env.Code != 0 {
			return trimmed, &APIError{Path: cleanPath, Code: env.Code, Msg: env.Msg}
		}
	}
	return trimmed, nil
}

func (c *Client) doRaw(ctx context.Context, method, endpoint string, params url.Values) ([]byte, error) {
	var body io.Reader
	if method == http.MethodGet && len(params) > 0 {
		sep := "?"
		if strings.Contains(endpoint, "?") {
			sep = "&"
		}
		endpoint += sep + params.Encode()
	} else if method == http.MethodPost && len(params) > 0 {
		body = strings.NewReader(params.Encode())
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	}
	req.Header.Set("Accept", "application/json, text/plain, */*")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, ErrAuthRequired
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("http %d from %s", resp.StatusCode, endpoint)
	}
	return data, nil
}

func (c *Client) callJSON(ctx context.Context, method, apiPath string, params url.Values, dst any) error {
	raw, err := c.Call(ctx, method, apiPath, params)
	if err != nil {
		return err
	}
	if dst == nil {
		return nil
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("decode %s: %w", apiPath, err)
	}
	return nil
}

// Status returns system CPU/memory/WAN/device counts.
func (c *Client) Status(ctx context.Context) (*SystemStatus, error) {
	var out SystemStatus
	if err := c.callJSON(ctx, http.MethodGet, "misystem/status", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WANInfo returns WAN interface details.
func (c *Client) WANInfo(ctx context.Context) (*WANInfo, error) {
	var out WANInfo
	if err := c.callJSON(ctx, http.MethodGet, "xqnetwork/wan_info", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LANInfo returns LAN IP and status.
func (c *Client) LANInfo(ctx context.Context) (*LANInfo, error) {
	var out LANInfo
	if err := c.callJSON(ctx, http.MethodGet, "xqnetwork/lan_info", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LANDHCP returns DHCP pool configuration.
func (c *Client) LANDHCP(ctx context.Context) (*LANDHCP, error) {
	var out LANDHCP
	if err := c.callJSON(ctx, http.MethodGet, "xqnetwork/lan_dhcp", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WiFiDetailAll fetches all Wi-Fi band settings.
func (c *Client) WiFiDetailAll(ctx context.Context) (*WiFiDetailAll, error) {
	var out WiFiDetailAll
	if err := c.callJSON(ctx, http.MethodGet, "xqnetwork/wifi_detail_all", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BuildSetAllWiFiParams merges a WiFiPatch onto the current WiFiDetailAll baseline.
func BuildSetAllWiFiParams(cur *WiFiDetailAll, patch WiFiPatch) (url.Values, error) {
	if cur == nil || len(cur.Info) < 2 {
		return nil, errors.New("router returned fewer than 2 Wi-Fi bands")
	}
	b1 := cur.Info[0]
	b2 := cur.Info[1]
	bsd := int(cur.BSD)

	if patch.BSD != nil {
		if *patch.BSD {
			bsd = 1
		} else {
			bsd = 0
		}
	}

	applyBand := func(b *WiFiBand) {
		if patch.On != nil {
			if *patch.On {
				b.Status = "1"
			} else {
				b.Status = "0"
			}
		}
		if patch.SSID != nil {
			b.SSID = *patch.SSID
		}
		if patch.Password != nil {
			b.Password = *patch.Password
		}
		if patch.Encryption != nil {
			b.Encryption = *patch.Encryption
		}
		if patch.Channel != nil {
			b.Channel = FlexString(*patch.Channel)
		}
		if patch.Bandwidth != nil {
			b.Bandwidth = FlexString(*patch.Bandwidth)
		}
		if patch.Hidden != nil {
			if *patch.Hidden {
				b.Hidden = "1"
			} else {
				b.Hidden = "0"
			}
		}
		if patch.TxPwr != nil {
			b.TxPwr = *patch.TxPwr
		}
	}

	switch strings.ToLower(patch.Band) {
	case "", "all":
		applyBand(&b1)
		applyBand(&b2)
	case "2g", "2.4g", "1":
		applyBand(&b1)
	case "5g", "2":
		applyBand(&b2)
	default:
		return nil, fmt.Errorf("invalid band %q (use 2g, 5g, or all)", patch.Band)
	}

	form := url.Values{}
	form.Set("bsd", strconv.Itoa(bsd))
	form.Set("on1", string(b1.Status))
	form.Set("ssid1", b1.SSID)
	form.Set("encryption1", b1.Encryption)
	form.Set("channel1", string(b1.Channel))
	form.Set("bandwidth1", string(b1.Bandwidth))
	form.Set("hidden1", string(b1.Hidden))
	form.Set("txpwr1", b1.TxPwr)
	form.Set("pwd1", b1.Password)

	form.Set("on2", string(b2.Status))
	form.Set("ssid2", b2.SSID)
	form.Set("encryption2", b2.Encryption)
	form.Set("channel2", string(b2.Channel))
	form.Set("bandwidth2", string(b2.Bandwidth))
	form.Set("hidden2", string(b2.Hidden))
	form.Set("txpwr2", b2.TxPwr)
	form.Set("pwd2", b2.Password)
	form.Set("isDFS", "0")

	return form, nil
}

// SetAllWiFi applies the merged Wi-Fi configuration via POST /api/xqnetwork/set_all_wifi.
func (c *Client) SetAllWiFi(ctx context.Context, form url.Values) error {
	return c.callJSON(ctx, http.MethodPost, "xqnetwork/set_all_wifi", form, nil)
}

// SetWiFiAX enables or disables Wi-Fi 6 (802.11ax).
func (c *Client) SetWiFiAX(ctx context.Context, enabled bool) error {
	v := "0"
	if enabled {
		v = "1"
	}
	form := url.Values{}
	form.Set("ax", v)
	form.Set("isDFS", "0")
	return c.callJSON(ctx, http.MethodPost, "xqnetwork/set_wifi_ax", form, nil)
}

// Devices lists connected and known client devices.
func (c *Client) Devices(ctx context.Context) (*DeviceList, error) {
	var out DeviceList
	if err := c.callJSON(ctx, http.MethodGet, "misystem/devicelist", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetDeviceWANAccess blocks (allow=false) or allows (allow=true) WAN internet access for a MAC address.
func (c *Client) SetDeviceWANAccess(ctx context.Context, mac string, allow bool) error {
	val := "0"
	if allow {
		val = "1"
	}
	q := url.Values{}
	q.Set("mac", strings.ToUpper(strings.TrimSpace(mac)))
	q.Set("wan", val)
	return c.callJSON(ctx, http.MethodGet, "xqsystem/set_mac_filter", q, nil)
}

// QoSInfo fetches QoS status and per-device speed limits.
func (c *Client) QoSInfo(ctx context.Context) (*QoSInfo, error) {
	var out QoSInfo
	if err := c.callJSON(ctx, http.MethodGet, "misystem/qos_info", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetQoSSwitch toggles QoS on or off.
func (c *Client) SetQoSSwitch(ctx context.Context, on bool) error {
	q := url.Values{}
	if on {
		q.Set("on", "1")
	} else {
		q.Set("on", "0")
	}
	return c.callJSON(ctx, http.MethodGet, "misystem/qos_switch", q, nil)
}

// SetQoSLimit sets upload/download speed limits (in KB/s; 0 means unlimited) for a MAC address.
func (c *Client) SetQoSLimit(ctx context.Context, mac string, maxUpKB, maxDownKB float64) error {
	payload := []map[string]any{{
		"mac":     strings.ToUpper(strings.TrimSpace(mac)),
		"maxup":   maxUpKB,
		"maxdown": maxDownKB,
	}}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	form := url.Values{}
	form.Set("data", string(b))
	return c.callJSON(ctx, http.MethodPost, "misystem/qos_limits", form, nil)
}

// ClearQoSLimit removes QoS speed limits for a MAC address.
func (c *Client) ClearQoSLimit(ctx context.Context, mac string) error {
	q := url.Values{}
	q.Set("mac", strings.ToUpper(strings.TrimSpace(mac)))
	return c.callJSON(ctx, http.MethodGet, "misystem/qos_offlimit", q, nil)
}

// MACBindList returns DHCP static IP bindings.
func (c *Client) MACBindList(ctx context.Context) (*MACBindInfo, error) {
	var out MACBindInfo
	if err := c.callJSON(ctx, http.MethodGet, "xqnetwork/macbind_info", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MACBind adds one or more static DHCP IP bindings.
func (c *Client) MACBind(ctx context.Context, entries []MACBind) error {
	b, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	form := url.Values{}
	form.Set("data", string(b))
	return c.callJSON(ctx, http.MethodPost, "xqnetwork/mac_bind", form, nil)
}

// MACUnbind removes a static DHCP IP binding by MAC address.
func (c *Client) MACUnbind(ctx context.Context, mac string) error {
	form := url.Values{}
	form.Set("mac", strings.ToUpper(strings.TrimSpace(mac)))
	return c.callJSON(ctx, http.MethodPost, "xqnetwork/mac_unbind", form, nil)
}

// PortForwardList returns NAT port forwarding rules (ftype=1 single ports, ftype=2 port ranges).
func (c *Client) PortForwardList(ctx context.Context, ftype int) (*PortForwardList, error) {
	q := url.Values{}
	q.Set("ftype", strconv.Itoa(ftype))
	var out PortForwardList
	if err := c.callJSON(ctx, http.MethodGet, "xqnetwork/portforward", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddPortForward adds a single-port forwarding rule.
// proto: 1=TCP, 2=UDP, 3=TCP+UDP.
func (c *Client) AddPortForward(ctx context.Context, name string, proto int, sport int, ip string, dport int) error {
	form := url.Values{}
	form.Set("name", name)
	form.Set("proto", strconv.Itoa(proto))
	form.Set("sport", strconv.Itoa(sport))
	form.Set("ip", ip)
	form.Set("dport", strconv.Itoa(dport))
	return c.callJSON(ctx, http.MethodPost, "xqnetwork/add_redirect", form, nil)
}

// AddPortRangeForward adds a port-range forwarding rule.
func (c *Client) AddPortRangeForward(ctx context.Context, name string, proto int, fport, tport int, ip string) error {
	form := url.Values{}
	form.Set("name", name)
	form.Set("proto", strconv.Itoa(proto))
	form.Set("fport", strconv.Itoa(fport))
	form.Set("tport", strconv.Itoa(tport))
	form.Set("ip", ip)
	return c.callJSON(ctx, http.MethodPost, "xqnetwork/add_range_redirect", form, nil)
}

// DeletePortForward removes a forwarding rule by external port (or start port) and proto.
func (c *Client) DeletePortForward(ctx context.Context, port int, proto int) error {
	form := url.Values{}
	form.Set("port", strconv.Itoa(port))
	form.Set("proto", strconv.Itoa(proto))
	return c.callJSON(ctx, http.MethodPost, "xqnetwork/delete_redirect", form, nil)
}

// ApplyPortForward applies staged NAT forwarding changes.
func (c *Client) ApplyPortForward(ctx context.Context) error {
	return c.callJSON(ctx, http.MethodGet, "xqnetwork/redirect_apply", nil, nil)
}

// TopoGraph returns Mesh topology information.
func (c *Client) TopoGraph(ctx context.Context) (*TopoGraph, error) {
	var out TopoGraph
	if err := c.callJSON(ctx, http.MethodGet, "misystem/topo_graph", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MeshScanTimeout bounds one scan_mesh_node request. The router scans the air before answering, which on an RA72 takes well over the default 10-second request timeout.
const MeshScanTimeout = 60 * time.Second

// ScanMeshNodes searches for nodes that can join this router's Mesh network. A node only shows up while it is unconfigured and near the main router. The request is allowed MeshScanTimeout instead of the client's usual timeout.
func (c *Client) ScanMeshNodes(ctx context.Context) ([]MeshCandidate, error) {
	slow := *c
	base := c.httpClient()
	slow.HTTP = &http.Client{Transport: base.Transport, CheckRedirect: base.CheckRedirect, Jar: base.Jar, Timeout: max(base.Timeout, MeshScanTimeout)}
	var out MeshScanResult
	err := slow.callJSON(ctx, http.MethodGet, "xqnetwork/scan_mesh_node", nil, &out)
	c.Token = slow.Token
	if err != nil {
		return nil, err
	}
	return out.List, nil
}

// AddMeshNode starts adding the scanned node with mac to the Mesh network, labelled with location (one of MeshLocations). Adding runs in the background; poll MeshAddStatus for the outcome.
func (c *Client) AddMeshNode(ctx context.Context, mac, location string) error {
	form := url.Values{}
	form.Set("mac", strings.ToUpper(strings.TrimSpace(mac)))
	form.Set("locate", location)
	return c.callJSON(ctx, http.MethodPost, "xqnetwork/add_mesh_node", form, nil)
}

// MeshAddStatus reports the progress of adding the node with mac.
func (c *Client) MeshAddStatus(ctx context.Context, mac string) (MeshAddStatus, error) {
	q := url.Values{}
	q.Set("mac", strings.ToUpper(strings.TrimSpace(mac)))
	var out struct {
		Status FlexInt `json:"status"`
	}
	if err := c.callJSON(ctx, http.MethodGet, "xqnetwork/get_addnode_status", q, &out); err != nil {
		return 0, err
	}
	return MeshAddStatus(out.Status), nil
}

// WANLink reports whether a cable is linked on the port currently assigned to the WAN (xqnetwork/wan_link).
func (c *Client) WANLink(ctx context.Context) (bool, error) {
	var out struct {
		Link FlexInt `json:"link"`
	}
	if err := c.callJSON(ctx, http.MethodGet, "xqnetwork/wan_link", nil, &out); err != nil {
		return false, err
	}
	return int64(out.Link) == 1, nil
}

// WANPortConnected reports whether port currently carries a connected WAN (xqnetwork/get_wan_port_status). The router answers code 1 for connected and a non-zero code such as 99 otherwise, so this reads the code itself instead of treating non-zero as an error.
func (c *Client) WANPortConnected(ctx context.Context, port WANPort) (bool, error) {
	q := url.Values{}
	q.Set("mode", string(port))
	_, err := c.Call(ctx, http.MethodGet, "xqnetwork/get_wan_port_status", q)
	var apiErr *APIError
	switch {
	case err == nil:
		return false, nil
	case errors.As(err, &apiErr) && apiErr.Code == 1:
		return true, nil
	case errors.As(err, &apiErr):
		return false, nil
	default:
		return false, err
	}
}

// ConnectedWANPort returns the selectable WAN port that currently carries a connected WAN, or "" when neither does (no cable, the cable is on the port assigned to LAN, or the upstream is down).
func (c *Client) ConnectedWANPort(ctx context.Context) (WANPort, error) {
	for _, p := range WANPorts {
		ok, err := c.WANPortConnected(ctx, p)
		if err != nil {
			return "", err
		}
		if ok {
			return p, nil
		}
	}
	return "", nil
}

// SetWANPort assigns the WAN to port and the other selectable port to the LAN (xqnetwork/set_wan_lan_swap). The router restarts its network, so clients drop for about a minute and the call itself can time out.
func (c *Client) SetWANPort(ctx context.Context, port WANPort) error {
	form := url.Values{}
	form.Set("mode", string(port))
	return c.callJSON(ctx, http.MethodPost, "xqnetwork/set_wan_lan_swap", form, nil)
}

// SystemLogTimeout bounds packing and downloading the system log bundle, which takes several seconds on an RA72.
const SystemLogTimeout = 120 * time.Second

// DownloadSystemLog asks the router to pack its logs (misystem/sys_log, the web UI's "download log" button) and returns the .tar.gz bundle. The bundle holds the syslog plus configuration files that contain secrets such as Wi-Fi keys, so callers must not print it whole.
func (c *Client) DownloadSystemLog(ctx context.Context) ([]byte, error) {
	slow := *c
	base := c.httpClient()
	slow.HTTP = &http.Client{Transport: base.Transport, CheckRedirect: base.CheckRedirect, Jar: base.Jar, Timeout: max(base.Timeout, SystemLogTimeout)}
	var out struct {
		Path string `json:"path"`
	}
	err := slow.callJSON(ctx, http.MethodGet, "misystem/sys_log", nil, &out)
	c.Token = slow.Token
	if err != nil {
		return nil, err
	}
	if out.Path == "" {
		return nil, errors.New("router returned no log bundle path")
	}
	// The router answers a host-relative path such as "192.168.31.1/backup/log/<time>.tar.gz"; fetch it from the configured host so a changed LAN address or port still works.
	rel := out.Path
	if i := strings.Index(rel, "/"); i >= 0 {
		rel = rel[i:]
	}
	return slow.downloadFile(ctx, c.Host+rel, maxSystemLogBytes)
}

// maxSystemLogBytes caps the log bundle download; an RA72 bundle is about 1 MB.
const maxSystemLogBytes = 64 << 20

// downloadFile GETs a binary file, failing instead of truncating when it exceeds limit (doRaw caps JSON responses at 4 MiB, too small to trust for files).
func (c *Client) downloadFile(ctx context.Context, endpoint string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("http %d from %s", resp.StatusCode, endpoint)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("file at %s is larger than %d bytes", endpoint, limit)
	}
	return data, nil
}

// NetMode reports the router's work mode (xqnetwork/get_netmode). A node in wireless repeater mode extends a network under its own SSID and is not part of a Mesh network, even though Mesh scans still list it.
func (c *Client) NetMode(ctx context.Context) (NetMode, error) {
	var out struct {
		NetMode FlexInt `json:"netmode"`
	}
	if err := c.callJSON(ctx, http.MethodGet, "xqnetwork/get_netmode", nil, &out); err != nil {
		return 0, err
	}
	return NetMode(out.NetMode), nil
}

// Reboot triggers a router reboot.
func (c *Client) Reboot(ctx context.Context) error {
	return c.callJSON(ctx, http.MethodGet, "xqsystem/reboot", nil, nil)
}
