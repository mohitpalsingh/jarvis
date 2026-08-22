package metrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCodeforcesParsing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/user.info") || r.URL.Query().Get("handles") != "testuser" {
			t.Errorf("unexpected request %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		w.Write([]byte(`{"status":"OK","result":[{"rating":1337,"maxRating":1400,"rank":"specialist","contribution":12}]}`))
	}))
	defer srv.Close()

	cf := &Codeforces{Handle: "testuser", BaseURL: srv.URL + "/api"}
	snaps, err := cf.Collect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snaps[0].Value != 1337 || !strings.Contains(snaps[0].Detail, "1400") {
		t.Errorf("snapshots wrong: %+v", snaps)
	}
}

func TestGitHubParsingWithToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/search/") {
			w.Write([]byte(`{"total_count":42}`))
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer tok123" {
			t.Errorf("token not sent: %q", got)
		}
		w.Write([]byte(`{"public_repos":31,"followers":99}`))
	}))
	defer srv.Close()

	gh := &GitHub{User: "mohit", Token: "tok123", BaseURL: srv.URL}
	snaps, err := gh.Collect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snaps) != 2 || snaps[1].Value != 42 {
		t.Errorf("snapshots: %+v", snaps)
	}
}

func TestLeetCodeParsing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("bad request: %s %s", r.Method, r.Header.Get("Content-Type"))
		}
		w.Write([]byte(`{"data":{"matchedUser":{"submitStats":{"acSubmissionNum":[{"difficulty":"All","count":568},{"difficulty":"Easy","count":137}]}}}}`))
	}))
	defer srv.Close()

	lc := &LeetCode{User: "mohit", BaseURL: srv.URL + "/graphql"}
	snaps, err := lc.Collect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snaps[0].Value != 568 {
		t.Errorf("value = %d, want 568", snaps[0].Value)
	}
}

func TestErrorSurfacesStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		w.Write([]byte(`{"message":"rate limited"}`))
	}))
	defer srv.Close()

	gh := &GitHub{User: "x", BaseURL: srv.URL}
	_, err := gh.Collect(context.Background())
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("expected status in error, got %v", err)
	}
}

func TestFormatSnapshots(t *testing.T) {
	out := FormatSnapshots([]Snapshot{
		{Source: "codeforces", Label: "rating", Value: 1337, Detail: "max 1400"},
	})
	if !strings.Contains(out, "codeforces") || !strings.Contains(out, "1337") || !strings.Contains(out, "max 1400") {
		t.Errorf("format broken: %q", out)
	}
}
