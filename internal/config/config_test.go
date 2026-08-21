package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JARVIS_DATA_DIR", dir)
	os.Unsetenv("JARVIS_DAILY_MINUTES")
	os.Unsetenv("JARVIS_CONFIG")
	t.Chdir(dir)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DataDir != dir {
		t.Errorf("DataDir = %q, want %q", cfg.DataDir, dir)
	}
	if cfg.DailyMinutes != 90 {
		t.Errorf("DailyMinutes = %d, want 90", cfg.DailyMinutes)
	}
	if cfg.Retention["math"] != 0.90 {
		t.Errorf("Retention[math] = %v, want 0.90", cfg.Retention["math"])
	}
	if cfg.GmailHost != "imap.gmail.com:993" {
		t.Errorf("GmailHost = %q", cfg.GmailHost)
	}
	if cfg.HasGmail() {
		t.Error("HasGmail should be false without credentials")
	}
}

func TestLoadEnvFileAndPrecedence(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, "custom.env")
	content := "JARVIS_DAILY_MINUTES=45\nJARVIS_GMAIL_USER=mohit@test.com\nJARVIS_GMAIL_APP_PASSWORD=secret\nJARVIS_RETENTION_DSA=0.80\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JARVIS_CONFIG", envPath)
	t.Setenv("JARVIS_DATA_DIR", dir)
	t.Setenv("JARVIS_GMAIL_USER", "env-wins@test.com")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DailyMinutes != 45 {
		t.Errorf("DailyMinutes = %d, want 45 from file", cfg.DailyMinutes)
	}
	if cfg.GmailUser != "env-wins@test.com" {
		t.Errorf("GmailUser = %q, want env var to win", cfg.GmailUser)
	}
	if cfg.Retention["dsa"] != 0.80 {
		t.Errorf("Retention[dsa] = %v, want 0.80", cfg.Retention["dsa"])
	}
	if !cfg.HasGmail() {
		t.Error("HasGmail should be true when user+password set")
	}
}

func TestParseEnvFileQuoting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "# comment\nexport QUOTED=\"hello world\"\nSINGLE='x y'\nPLAIN=123\nBAD LINE\n\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	vals, err := parseEnvFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if vals["QUOTED"] != "hello world" || vals["SINGLE"] != "x y" || vals["PLAIN"] != "123" {
		t.Errorf("parse mismatch: %v", vals)
	}
	if _, ok := vals["BAD"]; ok {
		t.Error("malformed line should be skipped")
	}
}
