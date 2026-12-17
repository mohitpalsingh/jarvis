package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"filippo.io/age"
	"github.com/mohitpalsingh/jarvis/internal/app"
	"github.com/mohitpalsingh/jarvis/internal/seed"
)

var commandUsage = map[string]string{
	"add":       `add <type> [domain] [due <date>] <title> [minutes]`,
	"anki":      `anki <deck.apkg> [--domain <domain>]`,
	"doctor":    `doctor [deep|--deep] [--fix]`,
	"drill":     `drill`,
	"export":    `export [archive.tar.gz] [--age <recipient>]`,
	"grade":     `grade <id|title> <1-4>`,
	"grind":     `grind`,
	"import":    `import <archive> [--identity <key>]`,
	"mcp":       `mcp`,
	"optimize":  `optimize [domain] [--full]`,
	"review":    `review`,
	"seed":      `seed [--pack personal|faang-dsa|systems] [--force]`,
	"stats":     `stats`,
	"sync":      `sync [mail|repo]`,
	"sync repo": `sync repo [--root <path>]`,
}

func parseCommand(name string, args []string) (command, string, error) {
	usage, known := commandUsage[name]
	if !known {
		return nil, "", nil
	}
	usage = "Usage: jarvis " + usage
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return nil, usage, nil
	}
	badArgs := func() (command, string, error) { return nil, "", usageError(usage) }

	// Give commands used by scripts proper argument validation and exit codes.
	// Untyped natural-language phrases are dispatched by the shared intent router.
	var fn command
	switch name {
	case "mcp":
		if len(args) != 0 {
			return badArgs()
		}
	case "seed":
		pos, opts, err := options(args, []string{"pack"}, []string{"force"})
		if err != nil || len(pos) != 0 {
			return badArgs()
		}
		pack := orDefault(opts["pack"], "personal")
		if _, ok := seed.PackByName(pack); !ok {
			return nil, "", usageError(fmt.Sprintf("unknown seed pack %q; choose personal, faang-dsa, or systems", pack))
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error { return seed.Run(a, opts["force"] != "", pack, w) }
	case "add":
		if len(args) == 0 {
			return badArgs()
		}
		// Preserve shell-quoted title arguments before passing the intent
		// string to App.Add; words like "due" and "math" are then titles,
		// not date or domain directives.
		parts := slices.Clone(args)
		for i, part := range parts {
			if strings.Contains(part, " ") && !strings.Contains(part, `"`) {
				parts[i] = `"` + part + `"`
			}
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error { return a.Add(strings.Join(parts, " "), w) }
	case "grade":
		if len(args) < 2 {
			return badArgs()
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error {
			return a.Grade(strings.Join(args[:len(args)-1], " "), args[len(args)-1], w)
		}
	case "drill", "grind", "review":
		if len(args) != 0 {
			return badArgs()
		}
		fn = review
	case "stats":
		if len(args) != 0 {
			return badArgs()
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error { a.Stats(w); return nil }
	case "sync":
		if len(args) > 0 && !(len(args) == 1 && strings.EqualFold(args[0], "mail")) {
			return badArgs()
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error { return a.Sync(w) }
	case "sync repo":
		pos, opts, err := options(args, []string{"root"}, nil)
		if err != nil || len(pos) != 0 {
			return badArgs()
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error { return syncRepo(a, opts["root"], w) }
	case "doctor":
		deep, fix := false, false
		for _, arg := range args {
			switch arg {
			case "deep", "--deep":
				deep = true
			case "--fix", "fix":
				fix = true
			default:
				return badArgs()
			}
		}
		if fix && !deep {
			return nil, "", usageError("doctor --fix requires explicit --deep")
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error {
			if deep {
				a.DoctorDeep(w, fix)
			} else {
				a.Doctor(w)
			}
			return nil
		}
	case "optimize":
		pos, opts, err := options(args, nil, []string{"full"})
		if err != nil || len(pos) > 1 {
			return badArgs()
		}
		domain := strings.ToLower(first(pos))
		if domain == "full" {
			domain, opts["full"] = "", "true"
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error {
			if err := a.Optimize(w, domain); err != nil {
				return err
			}
			if opts["full"] != "" {
				fmt.Fprintln(w, "\n── phase 2: retention tuning ──")
				return a.Tune(true, w)
			}
			return nil
		}
	case "anki":
		pos, opts, err := options(args, []string{"domain"}, nil)
		if err != nil || len(pos) != 1 {
			return badArgs()
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error {
			return a.AnkiImport(pos[0], strings.ToLower(orDefault(opts["domain"], "dsa")), 500, w)
		}
	case "export":
		pos, opts, err := options(args, []string{"age"}, nil)
		if err != nil || len(pos) > 1 {
			return badArgs()
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error { return export(a, first(pos), opts["age"], w) }
	case "import":
		pos, opts, err := options(args, []string{"identity"}, nil)
		if err != nil || len(pos) != 1 || (strings.HasSuffix(pos[0], ".age") && opts["identity"] == "") {
			return badArgs()
		}
		fn = func(a *app.App, _ io.Reader, w io.Writer) error { return restore(a, pos[0], opts["identity"], w) }
	}
	return fn, "", nil
}

// options parses long options on either side of positional arguments, e.g.
// `anki deck.apkg --domain dsa`. It keeps paths as individual argv elements.
func options(args, takesValue, boolFlags []string) ([]string, map[string]string, error) {
	var pos []string
	opts := make(map[string]string)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") {
			pos = append(pos, arg)
			continue
		}
		key, val, hasEquals := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		if _, exists := opts[key]; exists {
			return nil, nil, fmt.Errorf("duplicate option %q", key)
		}
		switch {
		case slices.Contains(takesValue, key):
			if !hasEquals && i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				i++
				val = args[i]
			}
			if val == "" {
				return nil, nil, fmt.Errorf("option --%s requires a value", key)
			}
		case slices.Contains(boolFlags, key) && !hasEquals:
			val = "true"
		default:
			return nil, nil, fmt.Errorf("unknown option %q", arg)
		}
		opts[key] = val
	}
	return pos, opts, nil
}

func first(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

func orDefault(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

func syncRepo(a *app.App, root string, w io.Writer) error {
	root = orDefault(root, a.Cfg.RepoSyncRoot)
	if root == "" {
		// Outside the source checkout, ".." could be an unrelated parent
		// directory. Do not import from or retire cards based on that tree.
		mod, err := os.ReadFile("go.mod")
		if err != nil || !strings.HasPrefix(string(mod), "module github.com/mohitpalsingh/jarvis\n") {
			return fmt.Errorf("set JARVIS_REPO_SYNC_ROOT or use 'sync repo --root <path>'")
		}
		root = a.RepoRoot()
	}
	clean, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	info, err := os.Stat(clean)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("repo sync root is not a directory: %s", root)
	}
	a.Cfg.RepoSyncRoot = clean
	return a.SyncRepo(w)
}

func export(a *app.App, dest, recipient string, w io.Writer) error {
	if recipient != "" {
		if _, err := age.ParseX25519Recipient(strings.TrimSpace(recipient)); err != nil {
			return fmt.Errorf("invalid age recipient: %w", err)
		}
	}
	if dest == "" {
		dest = "jarvis-export-" + a.Now().Format("2006-01-02") + ".tar.gz"
		if recipient != "" {
			dest += ".age"
		}
	}
	if _, err := os.Lstat(dest); err == nil {
		return fmt.Errorf("export would overwrite %s; choose a new path", dest)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	data, err := resolvedPath(a.Cfg.DataDir)
	if err != nil {
		return err
	}
	dir, err := resolvedPath(filepath.Dir(dest))
	if err != nil {
		return err
	}
	if dir == data || strings.HasPrefix(dir, data+string(filepath.Separator)) {
		return fmt.Errorf("export destination must be outside the data directory")
	}
	return a.Export(dest, recipient, w)
}

func resolvedPath(path string) (string, error) {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return filepath.Abs(path)
}

func restore(a *app.App, archive, identity string, w io.Writer) error {
	// The App extractor replaces archive members. Require an empty target so
	// restore can't overwrite notes, review history, or pre-existing symlinks.
	err := filepath.WalkDir(a.Cfg.DataDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || (path == filepath.Join(a.Cfg.DataDir, "state", ".lock") && d.Type().IsRegular()) {
			return nil
		}
		return fmt.Errorf("import requires a fresh data directory; choose a new JARVIS_DATA_DIR")
	})
	if err != nil {
		return err
	}
	return a.ImportDecrypt(archive, identity, w)
}
