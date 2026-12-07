package miwifi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHashPassword(t *testing.T) {
	// Verify SHA1 double-hash matches MiWiFi web JS:
	// sha1(nonce + sha1(pwd + key))
	key := DefaultPublicKey
	nonce := "0_84:2f:57:4b:78:da_1700000000_1234"
	gotSHA1 := HashPassword("secret", key, nonce, false)
	if len(gotSHA1) != 40 {
		t.Fatalf("expected 40-char sha1 hex, got %d (%q)", len(gotSHA1), gotSHA1)
	}
	wantSHA1 := sha1Hex(nonce + sha1Hex("secret"+key))
	if gotSHA1 != wantSHA1 {
		t.Fatalf("sha1 mismatch: got %q, want %q", gotSHA1, wantSHA1)
	}

	gotSHA256 := HashPassword("secret", key, nonce, true)
	if len(gotSHA256) != 64 {
		t.Fatalf("expected 64-char sha256 hex, got %d", len(gotSHA256))
	}
	wantSHA256 := sha256Hex(nonce + sha256Hex("secret"+key))
	if gotSHA256 != wantSHA256 {
		t.Fatalf("sha256 mismatch: got %q, want %q", gotSHA256, wantSHA256)
	}
}

func TestFlexTypes(t *testing.T) {
	raw := `{"a":"11","b":12,"c":"8643535.19","d":0.6,"e":1,"f":"36"}`
	var dst struct {
		A FlexInt    `json:"a"`
		B FlexInt    `json:"b"`
		C FlexFloat  `json:"c"`
		D FlexFloat  `json:"d"`
		E FlexString `json:"e"`
		F FlexString `json:"f"`
	}
	if err := json.Unmarshal([]byte(raw), &dst); err != nil {
		t.Fatalf("unmarshal flex types: %v", err)
	}
	if dst.A != 11 || dst.B != 12 {
		t.Fatalf("unexpected FlexInt: %+v", dst)
	}
	if dst.C < 8643535 || dst.D < 0.59 || dst.D > 0.61 {
		t.Fatalf("unexpected FlexFloat: %+v", dst)
	}
	if dst.E != "1" || dst.F != "36" {
		t.Fatalf("unexpected FlexString: %+v", dst)
	}
}

func TestClientLoginAndReauth(t *testing.T) {
	var loginCalls int
	var statusCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/luci/web":
			w.Write([]byte(`<script>var deviceId = 'aa:bb:cc:dd:ee:ff'; key: 'a2ffa5c9be07488bbb04a3a47d3c5f6a'; CryptoJS.SHA1</script>`))
		case "/cgi-bin/luci/api/xqsystem/login":
			loginCalls++
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			nonce := r.FormValue("nonce")
			if !strings.HasPrefix(nonce, "0_aa:bb:cc:dd:ee:ff_") {
				t.Errorf("unexpected nonce: %q", nonce)
			}
			expected := HashPassword("my-pass", DefaultPublicKey, nonce, false)
			if r.FormValue("password") != expected {
				w.Write([]byte(`{"code":401,"msg":"wrong password"}`))
				return
			}
			w.Write([]byte(`{"code":0,"token":"fresh-token"}`))
		case "/cgi-bin/luci/;stok=expired-token/api/misystem/status":
			statusCalls++
			w.WriteHeader(http.StatusUnauthorized)
		case "/cgi-bin/luci/;stok=fresh-token/api/misystem/status":
			statusCalls++
			w.Write([]byte(`{"code":0,"upTime":"120.5","hardware":{"platform":"RA72","version":"1.0.122"},"count":{"online":5,"all":10}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "expired-token")
	client.ReauthFunc = func(ctx context.Context) (string, error) {
		return client.Login(ctx, "my-pass")
	}

	st, err := client.Status(context.Background())
	if err != nil {
		t.Fatalf("Status with reauth failed: %v", err)
	}
	if loginCalls != 1 || statusCalls != 2 {
		t.Fatalf("expected 1 login and 2 status calls, got login=%d status=%d", loginCalls, statusCalls)
	}
	if st.Hardware.Platform != "RA72" || st.Count.Online != 5 {
		t.Fatalf("unexpected status: %+v", st)
	}
	if client.Token != "fresh-token" {
		t.Fatalf("expected client token updated, got %q", client.Token)
	}
}

func TestBuildSetAllWiFiParamsPreservesOtherBand(t *testing.T) {
	cur := &WiFiDetailAll{
		Code: 0,
		BSD:  0,
		Info: []WiFiBand{
			{
				Status: "1", SSID: "Home-2G", Password: "pw1", Encryption: "mixed-psk",
				Channel: "6", Bandwidth: "20", Hidden: "0", TxPwr: "max",
			},
			{
				Status: "1", SSID: "Home-5G", Password: "pw2", Encryption: "mixed-psk",
				Channel: "36", Bandwidth: "80", Hidden: "0", TxPwr: "mid",
			},
		},
	}

	newSSID := "Studio-5G"
	hidden := true
	form, err := BuildSetAllWiFiParams(cur, WiFiPatch{
		Band:   "5g",
		SSID:   &newSSID,
		Hidden: &hidden,
	})
	if err != nil {
		t.Fatalf("BuildSetAllWiFiParams: %v", err)
	}
	if form.Get("ssid1") != "Home-2G" || form.Get("pwd1") != "pw1" || form.Get("hidden1") != "0" {
		t.Fatalf("2.4G band unexpectedly mutated: %v", form)
	}
	if form.Get("ssid2") != "Studio-5G" || form.Get("hidden2") != "1" || form.Get("pwd2") != "pw2" || form.Get("channel2") != "36" {
		t.Fatalf("5G band patch mismatch: %v", form)
	}
}
