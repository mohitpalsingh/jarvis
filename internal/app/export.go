package app

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func (a *App) Export(dest string, w io.Writer) error {
	if dest == "" {
		dest = fmt.Sprintf("jarvis-export-%s.tar.gz", a.Now().Format("2006-01-02"))
	}
	if !strings.HasSuffix(dest, ".tar.gz") {
		return fmt.Errorf("export path must end in .tar.gz")
	}
	absDest, _ := filepath.Abs(dest)
	absData, _ := filepath.Abs(a.Cfg.DataDir)
	if strings.HasPrefix(absDest, absData+string(filepath.Separator)) {
		return fmt.Errorf("export destination is inside the data dir — it would archive itself; pick a path outside %s", absData)
	}
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	failed := true
	defer func() {
		if failed {
			out.Close()
			os.Remove(dest)
		}
	}()
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)

	files := 0
	err = filepath.WalkDir(a.Cfg.DataDir, func(path string, d fs.DirEntry, err error) error {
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
	if err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	failed = false
	fmt.Fprintf(w, "exported %d files → %s (%s)\n", files, dest, humanBytes(fileSize(dest)))
	a.journalSection("export", dest)
	return nil
}

func fileSize(path string) int64 {
	fi, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return fi.Size()
}

func humanBytes(n int64) string {
	switch {
	case n > 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n > 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
