package runtimeconfig

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestLocalOnlyAndFailClosed(t *testing.T) {
	t.Setenv("ZHIQI_AUTH_MODE", "dev-tokens")
	t.Setenv("ZHIQI_METADATA_DSN", "configured")
	t.Setenv("ZHIQI_BUSINESS_DSN", "configured")
	t.Setenv("ZHIQI_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)))
	t.Setenv("ZHIQI_PLAN_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32)))
	for _, addr := range []string{"0.0.0.0:8080", ":8080", "localhost:8080", "192.0.2.1:8080", "malformed"} {
		t.Setenv("ZHIQI_LISTEN", addr)
		if _, e := Load(); e == nil {
			t.Fatal("test identities exposed on", addr)
		}
	}
	t.Setenv("ZHIQI_LISTEN", "127.0.0.1:8080")
	if _, e := Load(); e != nil {
		t.Fatal(e)
	}
	t.Setenv("ZHIQI_AUTH_MODE", "")
	if _, e := Load(); e == nil {
		t.Fatal("silently enabled test identity mode")
	}
	t.Setenv("ZHIQI_AUTH_MODE", "oauth-fixture")
	t.Setenv("ZHIQI_OAUTH_FIXTURE_CONFIG", "")
	if _, e := Load(); e == nil {
		t.Fatal("OAuth fixture silently accepted missing configuration")
	}
	t.Setenv("ZHIQI_OAUTH_FIXTURE_CONFIG", ".dev/oauth/server.json")
	if c, e := Load(); e != nil || c.AuthMode != "oauth-fixture" {
		t.Fatal("explicit OAuth mode rejected", e)
	}
	t.Setenv("ZHIQI_LISTEN", "0.0.0.0:18081")
	if _, e := Load(); e == nil {
		t.Fatal("OAuth fixture bypassed loopback boundary")
	}
}
