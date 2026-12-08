package cli

import (
	"regexp"
	"strings"
)

// secretKey matches JSON keys whose values are credentials. Router firmware spells them inconsistently (misystem/newstatus returns the 2.4G Wi-Fi password under "pssswd"), so the match is deliberately loose: any key containing "pass", "pss", "pwd", "psk", "secret", "token" or "key", except a few known non-secret keys.
var secretKey = regexp.MustCompile(`(?i)(pass|pss|pwd|psk|secret|token|key)`)

// nonSecretKeys are keys that match secretKey but hold no credential.
var nonSecretKeys = map[string]bool{
	"keyword":  true,
	"keywords": true,
	"monkey":   true,
}

// maskSecrets returns a copy of a decoded JSON value with every string or number under a credential-like key replaced by "***". Router APIs return secrets in fields unrelated to what was asked for, so raw output must pass through this before it is printed.
func maskSecrets(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if isSecretKey(k) {
				switch val.(type) {
				case string, float64, bool:
					out[k] = "***"
					continue
				}
			}
			out[k] = maskSecrets(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = maskSecrets(val)
		}
		return out
	default:
		return v
	}
}

func isSecretKey(k string) bool {
	return secretKey.MatchString(k) && !nonSecretKeys[strings.ToLower(k)]
}

// secretLine matches log and config lines that carry a credential, for filtering text before it is printed.
var secretLine = regexp.MustCompile(`(?i)(pass(word|phrase)?|pssswd|pwd|psk|wpa_key|sae_password|secret|token|stok=|key\s*=)`)

// hasSecret reports whether a line of text may contain a credential and must not be printed.
func hasSecret(line string) bool { return secretLine.MatchString(line) }
