package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"github.com/mohitpalsingh/jarvis/internal/app"
	"github.com/mohitpalsingh/jarvis/internal/config"
	"github.com/mohitpalsingh/jarvis/internal/mcpsvc"
	"github.com/mohitpalsingh/jarvis/internal/ui"
)

// Set with -ldflags '-X main.version=v1.0.0' when building a release binary.
var version string

type command func(*app.App, io.Reader, io.Writer) error

type usageError string

func (e usageError) Error() string { return string(e) }

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "jarvis:", err)
		var badArgs usageError
		if errors.As(err, &badArgs) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out io.Writer) error {
	name, rest := splitCommand(args)
	if len(rest) == 0 {
		switch name {
		case "help", "--help", "-h":
			printHelp(out)
			return nil
		case "version", "--version":
			fmt.Fprintf(out, "jarvis %s\n", buildVersion())
			return nil
		}
	}
	if name == "sync" && len(rest) > 0 && strings.EqualFold(rest[0], "repo") {
		name, rest = "sync repo", rest[1:]
	}
	cmd, usage, err := parseCommand(name, rest)
	if err != nil {
		return err
	}
	if usage != "" {
		fmt.Fprintln(out, usage)
		return nil
	}
	if strings.HasPrefix(name, "-") {
		return usageError(fmt.Sprintf("unknown option %q; see jarvis --help", name))
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	a, err := app.New(cfg)
	if err != nil {
		return err
	}
	defer a.FileLock.Release()

	// MCP must never send terminal styling, banners, or unsolicited output.
	if name == "mcp" {
		return mcpsvc.Serve(a, in, out)
	}
	realOutput := out == os.Stdout
	a.AlertBell = realOutput && ui.StdoutIsTerminal()
	if name == "" {
		if realOutput && in == os.Stdin && os.Getenv("JARVIS_TUI") != "0" && ui.ShouldLaunchTUI() {
			a.AlertBell = false
			return ui.TUI(a)
		}
		return ui.REPL(a, in, out)
	}
	if realOutput {
		out = ui.OutputWriter(out)
	}
	if f, ok := out.(interface{ Flush() }); ok {
		defer f.Flush()
	}
	if cmd != nil {
		return cmd(a, in, out)
	}
	return ui.OneShot(a, strings.Join(args, " "), out, in)
}

func splitCommand(args []string) (string, []string) {
	if len(args) == 0 {
		return "", nil
	}
	// Keep original argv boundaries whenever the shell supplied separate
	// arguments, especially for file paths with spaces.
	if len(args) == 1 {
		args = strings.Fields(args[0])
		if len(args) == 0 {
			return "", nil
		}
	}
	return strings.ToLower(args[0]), args[1:]
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

func printHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: jarvis [command] [arguments]
Without a command, open the terminal UI (or a plain REPL with JARVIS_TUI=0).
Configure storage with JARVIS_DATA_DIR; set JARVIS_CONFIG to choose a .env file.

`)
	(&app.App{}).Help(w)
	fmt.Fprint(w, `
Additional terminal commands:
  seed [--pack personal|faang-dsa|systems] [--force]
  sync repo [--root <path>]  import engineering artifacts as study items
  anki <deck.apkg> [--domain <domain>]
  export [archive.tar.gz] [--age <recipient>]
  import <archive> [--identity <key>]  restore into a fresh data directory
  optimize [domain] [--full]
  mcp                        run the JSON-RPC server over stdio
  --version                  print the build version
`)
}

func review(a *app.App, in io.Reader, out io.Writer) error {
	return a.Review(out, bufio.NewReader(in))
}
