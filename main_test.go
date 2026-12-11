package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestJavaScriptVaultCompatibility(t *testing.T) {
	const fixture = `{"version":1,"salt":"AQEBAQEBAQEBAQEBAQEBAQ==","iv":"AgICAgICAgICAgIC","tag":"/n9lrCdPSHyrd6i1JPdORg==","ciphertext":"9AgsBCZpRTQcHOfsK5HUDscByw4="}`
	var v vault
	if err := json.Unmarshal([]byte(fixture), &v); err != nil {
		t.Fatal(err)
	}
	data, err := decrypt(v, "test-passphrase")
	if err != nil || data["vps ssh"] != "secret" {
		t.Fatalf("%v %v", data, err)
	}
	if _, err = decrypt(v, "wrong"); err == nil {
		t.Fatal("wrong password accepted")
	}
}
func TestEncryptedVaultRoundTrip(t *testing.T) {
	v, err := encrypt(map[string]string{"key": "value"}, "password")
	if err != nil {
		t.Fatal(err)
	}
	data, err := decrypt(v, "password")
	if err != nil || data["key"] != "value" {
		t.Fatalf("%v %v", data, err)
	}
}
func TestSharesExpireAndClear(t *testing.T) {
	old := home
	home = t.TempDir()
	defer func() { home = old }()
	items := []share{{"expired", "old", time.Now().Add(-time.Minute).UnixMilli()}, {"vps ssh", "secret", time.Now().Add(time.Minute).UnixMilli()}}
	if err := writeJSON(path("share.json"), items); err != nil {
		t.Fatal(err)
	}
	live, err := shares()
	if err != nil || len(live) != 1 || live[0].Name != "vps ssh" {
		t.Fatalf("%v %v", live, err)
	}
	if err = run([]string{"clear"}); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(path("share.json")); !os.IsNotExist(err) {
		t.Fatalf("share file still exists: %v", err)
	}
}
func TestLocalVaultCompatibility(t *testing.T) {
	old := home
	home = t.TempDir()
	defer func() { home = old }()
	if err := writeJSON(path("vault.json"), vault{Version: 2, Type: "local", Data: map[string]string{"test": "secret"}}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"share", "test"}); err != nil {
		t.Fatal(err)
	}
	items, err := shares()
	if err != nil || len(items) != 1 || items[0].Value != "secret" {
		t.Fatalf("%v %v", items, err)
	}
}

func TestQuickShare(t *testing.T) {
	old := home
	home = t.TempDir()
	defer func() { home = old }()
	if err := run([]string{"test secret"}); err != nil {
		t.Fatal(err)
	}
	items, err := shares()
	if err != nil || len(items) != 1 || items[0].Value != "test secret" {
		t.Fatalf("%v %v", items, err)
	}
	if exists(path("vault.json")) {
		t.Fatal("shortcut must not save to vault")
	}
	if err := run([]string{"--", "-secret"}); err != nil {
		t.Fatal(err)
	}
}

func TestSavedAndListJSON(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ANV_HOME", home)

	if err := publish("API_KEY", "super-secret-value"); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe failed: %v", err)
	}
	os.Stdout = w

	runErr := run([]string{"list", "--json"})
	_ = w.Close()
	os.Stdout = oldStdout
	if runErr != nil {
		t.Fatalf("run list --json failed: %v", runErr)
	}

	outBytes, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read stdout failed: %v", err)
	}
	out := string(outBytes)
	if strings.Contains(out, "super-secret-value") {
		t.Fatalf("JSON output leaked secret value: %s", out)
	}
	var parsed []struct {
		Name    string `json:"name"`
		Expires int64  `json:"expires"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &parsed); err != nil {
		t.Fatalf("invalid JSON output %q: %v", out, err)
	}
	if len(parsed) != 1 || parsed[0].Name != "API_KEY" || parsed[0].Expires == 0 {
		t.Fatalf("unexpected parsed output: %+v", parsed)
	}
}
