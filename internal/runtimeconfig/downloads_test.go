package runtimeconfig

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestDownloadsRequireExplicitPrivatePolicy(t *testing.T) {
	for k, v := range map[string]string{"ZHIQI_AUTH_MODE": "dev-tokens", "ZHIQI_LISTEN": "127.0.0.1:8080", "ZHIQI_METADATA_DSN": "configured", "ZHIQI_BUSINESS_DSN": "configured", "ZHIQI_ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)), "ZHIQI_PLAN_KEY": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32)), "ZHIQI_RESOURCE_CATALOG": "enabled", "ZHIQI_RESOURCE_ACCESS": "enabled", "ZHIQI_RESOURCE_CREDENTIALS": "", "ZHIQI_CREDENTIAL_KEYS": "private-server-file", "ZHIQI_RESOURCE_DOWNLOADS": "enabled", "ZHIQI_DELIVERY_DSN": "", "ZHIQI_DOWNLOAD_TTL_SECONDS": "", "ZHIQI_DOWNLOAD_MAX_READY": ""} {
		t.Setenv(k, v)
	}
	if _, e := Load(); e == nil {
		t.Fatal("downloads enabled without credentials")
	}
	t.Setenv("ZHIQI_RESOURCE_CREDENTIALS", "enabled")
	if _, e := Load(); e == nil {
		t.Fatal("missing private policy accepted")
	}
	t.Setenv("ZHIQI_DELIVERY_DSN", "private-runtime")
	t.Setenv("ZHIQI_DOWNLOAD_TTL_SECONDS", "60")
	t.Setenv("ZHIQI_DOWNLOAD_MAX_READY", "5")
	if cfg, e := Load(); e != nil || !cfg.ResourceDownloads {
		t.Fatal("explicit delivery configuration failed")
	}
	for _, value := range []string{"0", "301", "invalid"} {
		t.Setenv("ZHIQI_DOWNLOAD_TTL_SECONDS", value)
		if _, e := Load(); e == nil {
			t.Fatal("invalid ticket TTL accepted")
		}
	}
	t.Setenv("ZHIQI_DOWNLOAD_TTL_SECONDS", "60")
	t.Setenv("ZHIQI_DOWNLOAD_MAX_READY", "51")
	if _, e := Load(); e == nil {
		t.Fatal("unbounded pending tickets accepted")
	}
	t.Setenv("ZHIQI_RESOURCE_DOWNLOADS", "")
	if cfg, e := Load(); e != nil || cfg.ResourceDownloads {
		t.Fatal("legacy mode enabled private delivery")
	}
}
