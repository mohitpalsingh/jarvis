package app

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"testing"
)

func buildEvilTarWithTraversal(t *testing.T, dest string) {
	t.Helper()
	f, err := os.Create(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	hdr := &tar.Header{Name: "../../escaped.txt", Typeflag: tar.TypeReg, Size: 3}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte("pwn")); err != nil {
		t.Fatal(err)
	}
	tw.Close()
	gz.Close()
}
