package runtimeconfig

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestResourceCatalogRequiresExplicitOptIn(t *testing.T) {
	t.Setenv("ZHIQI_AUTH_MODE", "dev-tokens")
	t.Setenv("ZHIQI_LISTEN", "127.0.0.1:8080")
	t.Setenv("ZHIQI_METADATA_DSN", "configured")
	t.Setenv("ZHIQI_BUSINESS_DSN", "configured")
	t.Setenv("ZHIQI_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)))
	t.Setenv("ZHIQI_PLAN_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32)))
	t.Setenv("ZHIQI_RESOURCE_CATALOG", "")
	if cfg, err := Load(); err != nil || cfg.ResourceCatalog {
		t.Fatal("legacy startup unexpectedly enabled the resource catalog")
	}
	t.Setenv("ZHIQI_RESOURCE_ACCESS", "enabled")
	if _, err := Load(); err == nil {
		t.Fatal("access workflow enabled without catalog")
	}
	t.Setenv("ZHIQI_RESOURCE_ACCESS", "")
	t.Setenv("ZHIQI_RESOURCE_CATALOG", "enabled")
	if cfg, err := Load(); err != nil || !cfg.ResourceCatalog {
		t.Fatal("explicit catalog opt-in rejected")
	}
	t.Setenv("ZHIQI_RESOURCE_ACCESS", "enabled")
	if cfg, err := Load(); err != nil || !cfg.ResourceAccess {
		t.Fatal("explicit access workflow rejected")
	}
	t.Setenv("ZHIQI_RESOURCE_ACCESS", "enable")
	if _, err := Load(); err == nil {
		t.Fatal("mistyped access workflow accepted")
	}
	t.Setenv("ZHIQI_RESOURCE_ACCESS", "")
	t.Setenv("ZHIQI_RESOURCE_CATALOG", "enable")
	if _, err := Load(); err == nil {
		t.Fatal("mistyped catalog policy silently accepted")
	}
}
