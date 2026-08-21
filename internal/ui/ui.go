package ui

import (
	"bufio"
	"fmt"
	"io"

	"jarvis/internal/app"
	"jarvis/internal/intent"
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

func OneShot(a *app.App, phrase string, out io.Writer) error {
	router := &intent.Router{App: a}
	reader := bufio.NewReader(io.NopCloser(newNopReader()))
	switch router.Route(phrase, out, reader) {
	case intent.NotFound:
		router.NotFoundHelp(phrase, out)
	}
	return nil
}

type nopReader struct{}

func newNopReader() *nopReader { return &nopReader{} }

func (n *nopReader) Read(p []byte) (int, error) { return 0, fmt.Errorf("eof") }
