package app

import (
	"fmt"
	"io"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/reposync"
)

// defaultRepoRoot resolves the engineering repo relative to the jarvis repo,
// assuming the standard checkout layout (engineering/jarvis inside
// engineering/). Overridable with JARVIS_REPO_SYNC_ROOT.
func (a *App) RepoRoot() string {
	if p := a.Cfg.RepoSyncRoot; p != "" {
		return p
	}
	return ".."
}

// SyncRepo pulls all derivable artifacts from the engineering repo into
// jarvis items. Idempotent; safe to run at every startup.
func (a *App) SyncRepo(w io.Writer) error {
	root := a.RepoRoot()
	fmt.Fprintf(w, "syncing from repo %s …\n", root)
	res, err := reposync.Run(repoSyncAdapter{a}, reposync.Source{Path: root}, a.Now(), w)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "repo sync done: %d created · %d updated · %d retired · %d unchanged\n",
		res.Created, res.Updated, res.Retired, res.Skipped)
	a.journalSection("sync-repo", fmt.Sprintf("%d created, %d updated, %d retired", res.Created, res.Updated, res.Retired))
	return nil
}

// repoSyncAdapter adapts *App to reposync.storeSaver.
type repoSyncAdapter struct{ a *App }

func (ad repoSyncAdapter) Get(id string) (*engine.Item, bool) { return ad.a.Store.Get(id) }
func (ad repoSyncAdapter) All() []*engine.Item                { return ad.a.Store.All() }
func (ad repoSyncAdapter) Save(i *engine.Item) error          { return ad.a.Store.Save(i) }
func (ad repoSyncAdapter) Delete(id string) error             { return ad.a.Store.Delete(id) }
func (ad repoSyncAdapter) NewItem(t engine.ItemType, domain, title, body string, est int, now time.Time) *engine.Item {
	return ad.a.Sched.NewItem(t, domain, title, body, est, now)
}
