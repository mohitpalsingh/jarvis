package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"filippo.io/age"
)

func TestEncryptedExportImportRoundtrip(t *testing.T) {
	a := newTestApp(t)
	var buf strings.Builder
	a.Add(`redo dsa "LC 777 crypto proof" 20m`, &buf)

	id, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	pub := id.Recipient().String()
	secret := id.String()

	dir := t.TempDir()
	encPath := filepath.Join(dir, "snap.tar.gz.age")

	buf.Reset()
	if err := a.Export(encPath, pub, &buf); err != nil {
		t.Fatalf("encrypted export: %v", err)
	}
	raw, _ := os.ReadFile(encPath)
	if !strings.Contains(buf.String(), "encrypted") {
		t.Errorf("output should say encrypted: %s", buf.String())
	}
	if strings.Contains(string(raw), "LC 777") {
		t.Error("plaintext leaked into encrypted archive")
	}

	b := newTestApp(t)
	var out strings.Builder
	if err := b.ImportDecrypt(encPath, secret, &out); err != nil {
		t.Fatalf("import: %v", err)
	}
	if !strings.Contains(out.String(), "imported") {
		t.Errorf("import output: %s", out.String())
	}
	matches := b.Store.FindByTitle("LC 777")
	if len(matches) == 0 {
		t.Error("item did not survive the roundtrip")
	}
}

func TestImportRejectsWrongIdentityAndEscapes(t *testing.T) {
	a := newTestApp(t)
	id, _ := age.GenerateX25519Identity()
	other, _ := age.GenerateX25519Identity()
	dir := t.TempDir()
	encPath := filepath.Join(dir, "snap.tar.gz.age")

	var buf strings.Builder
	if err := a.Export(encPath, id.Recipient().String(), &buf); err != nil {
		t.Fatal(err)
	}

	b := newTestApp(t)
	if err := b.ImportDecrypt(encPath, other.String(), &buf); err == nil {
		t.Error("wrong identity must fail")
	}

	evil := filepath.Join(dir, "evil.tar.gz")
	buildEvilTarWithTraversal(t, evil)
	c := newTestApp(t)
	if err := c.ImportDecrypt(evil, "", &buf); err == nil {
		t.Error("path traversal must be rejected")
	}
}
