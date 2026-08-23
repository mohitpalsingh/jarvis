package app

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"filippo.io/age"
)

// Export writes a tar.gz snapshot of the data dir. When recipient is
// non-empty (an age X25519 public key, "age1..."), the archive is encrypted
// end-to-end and dest should end in .tar.gz.age.
func (a *App) Export(dest, recipient string, w io.Writer) error {
	if dest == "" {
		suffix := ".tar.gz"
		if recipient != "" {
			suffix += ".age"
		}
		dest = fmt.Sprintf("jarvis-export-%s%s", a.Now().Format("2006-01-02"), suffix)
	}
	if recipient != "" {
		if !strings.HasSuffix(dest, ".tar.gz.age") {
			return fmt.Errorf("encrypted export path must end in .tar.gz.age")
		}
	} else if !strings.HasSuffix(dest, ".tar.gz") {
		return fmt.Errorf("export path must end in .tar.gz")
	}

	var out io.WriteCloser
	var err error
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	out = f
	if recipient != "" {
		pub, err := parseRecipient(recipient)
		if err != nil {
			f.Close()
			return fmt.Errorf("bad age recipient: %w", err)
		}
		aw, err := age.Encrypt(f, pub)
		if err != nil {
			f.Close()
			return err
		}
		out = aw
	}
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)

	files := 0
	walkErr := a.walkData(func(path, rel string, info fs.FileInfo) error {
		hdr, hdrErr := tar.FileInfoHeader(info, "")
		if hdrErr != nil {
			return hdrErr
		}
		hdr.Name = "jarvis/" + filepath.ToSlash(rel)
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		src, srcErr := os.Open(path)
		if srcErr != nil {
			return srcErr
		}
		_, cpErr := io.Copy(tw, src)
		src.Close()
		if cpErr != nil {
			return cpErr
		}
		files++
		return nil
	})

	closeErr := closeChain(tw, gz, out)
	if walkErr != nil {
		os.Remove(dest)
		return walkErr
	}
	if closeErr != nil {
		os.Remove(dest)
		return closeErr
	}
	fmt.Fprintf(w, "exported %d files → %s (%s)%s\n", files, dest, humanBytes(fileSize(dest)),
		map[bool]string{true: " · encrypted", false: ""}[recipient != ""])
	a.journalSection("export", dest)
	return nil
}

// closeChain closes writers innermost-first (tar → gzip → file) so every
// buffered layer flushes into the one beneath it.
func closeChain(closers ...io.Closer) error {
	var first error
	for _, c := range closers {
		if err := c.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (a *App) walkData(visit func(path, rel string, info fs.FileInfo) error) error {
	return filepath.WalkDir(a.Cfg.DataDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if d.Name() == ".lock" || strings.HasSuffix(d.Name(), ".tmp") {
			return nil
		}
		rel, relErr := filepath.Rel(a.Cfg.DataDir, path)
		if relErr != nil {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil || !info.Mode().IsRegular() {
			return nil
		}
		return visit(path, rel, info)
	})
}

func parseRecipient(s string) (age.Recipient, error) {
	return age.ParseX25519Recipient(strings.TrimSpace(s))
}

// ImportDecrypt decrypts an age-encrypted jarvis export and extracts it into
// the data dir. Paths are sanitized: absolute paths, "..", and anything
// escaping the extraction root is rejected.
func (a *App) ImportDecrypt(archivePath, identityFile string, w io.Writer) error {
	raw, err := os.ReadFile(archivePath)
	if err != nil {
		return err
	}

	var src io.Reader = bytes.NewReader(raw)
	if strings.HasSuffix(archivePath, ".age") {
		id, idErr := loadIdentity(identityFile)
		if idErr != nil {
			return fmt.Errorf("identity: %w", idErr)
		}
		dr, err := age.Decrypt(bytes.NewReader(raw), id)
		if err != nil {
			return fmt.Errorf("decrypt: %w", err)
		}
		src = dr
	}

	gz, err := gzip.NewReader(src)
	if err != nil {
		return fmt.Errorf("not a gzip archive: %w", err)
	}
	defer gz.Close()

	root, err := filepath.Abs(a.Cfg.DataDir)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	files := 0
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		clean := filepath.Clean(hdr.Name)
		if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
			return fmt.Errorf("archive entry escapes extraction root: %s", hdr.Name)
		}
		target := filepath.Join(root, strings.TrimPrefix(clean, "jarvis/"))
		if !strings.HasPrefix(target, root+string(filepath.Separator)) {
			return fmt.Errorf("archive entry escapes data dir: %s", hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			continue
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, hdr.FileInfo().Mode().Perm())
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, io.LimitReader(tr, 16<<20)); err != nil {
				out.Close()
				return err
			}
			out.Close()
			files++
		}
	}
	if err := a.Store.Reload(); err != nil {
		return fmt.Errorf("reload after import: %w", err)
	}
	fmt.Fprintf(w, "imported %d files from %s → %s\n", files, archivePath, root)
	a.journalSection("import", archivePath)
	return nil
}

func loadIdentity(ref string) (age.Identity, error) {
	ref = strings.TrimSpace(ref)
	if strings.HasPrefix(ref, "AGE-SECRET-KEY-") {
		return age.ParseX25519Identity(ref)
	}
	raw, err := os.ReadFile(ref)
	if err != nil {
		return nil, err
	}
	line := strings.TrimSpace(string(raw))
	if strings.Contains(line, "\n") {
		for _, l := range strings.Split(line, "\n") {
			if strings.HasPrefix(l, "#") || l == "" {
				continue
			}
			line = l
			break
		}
	}
	return age.ParseX25519Identity(line)
}
