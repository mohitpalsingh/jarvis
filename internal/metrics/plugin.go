package metrics

import (
	"bufio"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// PluginCollector runs an external executable that prints snapshot lines:
//
//	source<TAB>label<TAB>value<TAB>detail
//
// one per line, on stdout when invoked with the argument "collect".
// Non-zero exit or unparseable lines degrade to an error — never crash jarvis.
type PluginCollector struct {
	Path string
}

func (p *PluginCollector) Name() string {
	base := filepath.Base(p.Path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func (p *PluginCollector) Collect(ctx context.Context) ([]Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, pluginTimeout)
	defer cancel()
	cmd := commandContext(ctx, p.Path, "collect")
	stdout, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var snaps []Snapshot
	sc := bufio.NewScanner(strings.NewReader(string(stdout)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) < 3 {
			continue
		}
		s := Snapshot{Source: cols[0], Label: cols[1], Value: atoiFast(cols[2])}
		if len(cols) > 3 {
			s.Detail = cols[3]
		}
		snaps = append(snaps, s)
	}
	if len(snaps) == 0 {
		return nil, errNoSnapshots
	}
	return snaps, nil
}

var errNoSnapshots = errors.New("plugin produced no snapshots")

const pluginTimeout = 15 * time.Second

// DiscoverPlugins returns executable files in dir as collectors.
func DiscoverPlugins(dir string) []*PluginCollector {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []*PluginCollector
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		full := filepath.Join(dir, e.Name())
		if info, err := e.Info(); err == nil && info.Mode().Perm()&0o111 != 0 {
			out = append(out, &PluginCollector{Path: full})
		}
	}
	return out
}

func atoiFast(s string) int {
	n := 0
	for _, r := range strings.TrimSpace(s) {
		if r < '0' || r > '9' {
			return n
		}
		n = n*10 + int(r-'0')
	}
	return n
}
