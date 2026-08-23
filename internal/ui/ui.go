package ui

import (
	"bufio"
	"fmt"
	"io"

	"github.com/mohitpalsingh/jarvis/internal/app"
	"github.com/mohitpalsingh/jarvis/internal/intent"
)

const banner = `
   ██╗ █████╗ ██████╗ ██╗   ██╗██╗███████╗
   ██║██╔══██╗██╔══██╗██║   ██║██║██╔════╝
   ██║███████║██████╔╝██║   ██║██║███████╗
██  ██║██╔══██║██╔══██╗╚██╗ ██╔╝██║╚════██║
╚█████╔╝██║  ██║██║  ██║ ╚████╔╝ ██║███████║
 ╚════╝ ╚═╝  ╚═╝╚═╝  ╚═╝  ╚═══╝  ╚═╝╚══════╝
`

func REPL(a *app.App, in io.Reader, out io.Writer) error {
	defer a.FileLock.Release()
	fmt.Fprint(out, banner)
	a.Briefing(out)
	fmt.Fprintln(out)

	reader := bufio.NewReader(in)
	router := &intent.Router{App: a}
	for {
		fmt.Fprint(out, "jarvis> ")
		line, err := reader.ReadString('\n')
		if line == "" && err != nil {
			fmt.Fprintln(out)
			return nil
		}
		switch router.Route(line, out, reader) {
		case intent.Exit:
			return nil
		case intent.NotFound:
			router.NotFoundHelp(line, out)
		}
	}
}

func OneShot(a *app.App, phrase string, out io.Writer, in io.Reader) error {
	defer a.FileLock.Release()
	router := &intent.Router{App: a}
	reader := bufio.NewReader(in)
	var styled *styledWriter
	if sw, ok := out.(*styledWriter); ok {
		styled = sw
	}
	res := router.Route(phrase, out, reader)
	if res == intent.NotFound {
		router.NotFoundHelp(phrase, out)
	}
	if styled != nil {
		styled.Flush()
	}
	return nil
}
