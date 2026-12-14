package runtimeconfig

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestCredentialsRequireAccessAndPrivateKeys(t *testing.T) {
	for k, v := range map[string]string{"ZHIQI_AUTH_MODE": "dev-tokens", "ZHIQI_LISTEN": "127.0.0.1:8080", "ZHIQI_METADATA_DSN": "configured", "ZHIQI_BUSINESS_DSN": "configured", "ZHIQI_ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)), "ZHIQI_PLAN_KEY": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32)), "ZHIQI_RESOURCE_CATALOG": "enabled", "ZHIQI_RESOURCE_ACCESS": "", "ZHIQI_RESOURCE_CREDENTIALS": "enabled", "ZHIQI_CREDENTIAL_KEYS": ""} {
		t.Setenv(k, v)
	}
	if _, e := Load(); e == nil {
		t.Fatal("credentials enabled without access workflow")
	}
	t.Setenv("ZHIQI_RESOURCE_ACCESS", "enabled")
	if _, e := Load(); e == nil {
		t.Fatal("credentials enabled without private keys")
	}
	t.Setenv("ZHIQI_CREDENTIAL_KEYS", "private-server-file")
	if c, e := Load(); e != nil || !c.ResourceCredentials {
		t.Fatal("explicit credentials configuration failed")
	}
	t.Setenv("ZHIQI_RESOURCE_CREDENTIALS", "enable")
	if _, e := Load(); e == nil {
		t.Fatal("mistyped credential opt-in accepted")
	}
	t.Setenv("ZHIQI_RESOURCE_CREDENTIALS", "")
	if c, e := Load(); e != nil || c.ResourceCredentials {
		t.Fatal("legacy mode unexpectedly enabled credentials")
	}
}
