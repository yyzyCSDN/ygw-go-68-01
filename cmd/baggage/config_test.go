package main

import "testing"

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := LoadConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" {
		t.Fatalf("addr = %q", cfg.Addr)
	}
	if cfg.Console != "web/console.html" {
		t.Fatalf("console = %q", cfg.Console)
	}
}

func TestLoadConfigOverride(t *testing.T) {
	cfg, err := LoadConfig([]string{"-addr", "127.0.0.1:9999"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:9999" {
		t.Fatalf("addr = %q", cfg.Addr)
	}
}
