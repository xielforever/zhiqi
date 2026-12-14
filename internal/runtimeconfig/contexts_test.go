package runtimeconfig

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestContextRequiresExplicitBoundedPolicy(t *testing.T) {
	for k, v := range map[string]string{"ZHIQI_AUTH_MODE": "dev-tokens", "ZHIQI_LISTEN": "127.0.0.1:8080", "ZHIQI_METADATA_DSN": "configured", "ZHIQI_BUSINESS_DSN": "configured", "ZHIQI_ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)), "ZHIQI_PLAN_KEY": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32)), "ZHIQI_RESOURCE_CATALOG": "enabled", "ZHIQI_RESOURCE_ACCESS": "enabled", "ZHIQI_RESOURCE_CREDENTIALS": "enabled", "ZHIQI_CREDENTIAL_KEYS": "private-server-file", "ZHIQI_RESOURCE_DOWNLOADS": "enabled", "ZHIQI_DELIVERY_DSN": "private-download", "ZHIQI_DOWNLOAD_TTL_SECONDS": "60", "ZHIQI_DOWNLOAD_MAX_READY": "5", "ZHIQI_RESOURCE_CONTEXTS": "enabled", "ZHIQI_CONTEXT_DSN": "", "ZHIQI_CONTEXT_TTL_SECONDS": "", "ZHIQI_CONTEXT_LIFETIME_SECONDS": "", "ZHIQI_CONTEXT_MAX_ACTIVATIONS": "", "ZHIQI_SYNC_PAGE_LIMIT": ""} {
		t.Setenv(k, v)
	}
	if _, e := Load(); e == nil {
		t.Fatal("Context without explicit policy")
	}
	for k, v := range map[string]string{"ZHIQI_CONTEXT_DSN": "private-context", "ZHIQI_CONTEXT_TTL_SECONDS": "60", "ZHIQI_CONTEXT_LIFETIME_SECONDS": "600", "ZHIQI_CONTEXT_MAX_ACTIVATIONS": "10", "ZHIQI_SYNC_PAGE_LIMIT": "2"} {
		t.Setenv(k, v)
	}
	if cfg, e := Load(); e != nil || !cfg.ResourceContexts {
		t.Fatal("explicit Context policy")
	}
	for _, item := range [][2]string{{"ZHIQI_CONTEXT_TTL_SECONDS", "901"}, {"ZHIQI_CONTEXT_LIFETIME_SECONDS", "3601"}, {"ZHIQI_CONTEXT_MAX_ACTIVATIONS", "101"}, {"ZHIQI_SYNC_PAGE_LIMIT", "21"}} {
		prior := map[string]string{"ZHIQI_CONTEXT_TTL_SECONDS": "60", "ZHIQI_CONTEXT_LIFETIME_SECONDS": "600", "ZHIQI_CONTEXT_MAX_ACTIVATIONS": "10", "ZHIQI_SYNC_PAGE_LIMIT": "2"}[item[0]]
		t.Setenv(item[0], item[1])
		if _, e := Load(); e == nil {
			t.Fatal("unbounded Context policy ", item[0])
		}
		t.Setenv(item[0], prior)
	}
	t.Setenv("ZHIQI_CONTEXT_LIFETIME_SECONDS", "30")
	if _, e := Load(); e == nil {
		t.Fatal("absolute lifetime shorter than TTL")
	}
	t.Setenv("ZHIQI_RESOURCE_CONTEXTS", "")
	if cfg, e := Load(); e != nil || cfg.ResourceContexts {
		t.Fatal("legacy mode unexpectedly enabled Contexts")
	}
}
