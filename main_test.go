package main

import (
	"encoding/json"
	"os"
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
