package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"strconv"
	"strings"
	"time"
)

type Snapshot struct {
	Source string
	Label  string
	Value  int
	Detail string
}

type Collector interface {
	Name() string
	Collect(ctx context.Context) ([]Snapshot, error)
}

var httpClient = &http.Client{Timeout: 10 * time.Second}

func getJSON(ctx context.Context, url string, headers map[string]string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned %d: %s", hostOf(url), resp.StatusCode, truncateS(string(body), 120))
	}
	return json.Unmarshal(body, out)
}

func hostOf(url string) string {
	for i := len(url) - 1; i >= 0; i-- {
		if url[i] == '/' && i > 0 && url[i-1] == '/' {
			rest := url[i+1:]
			for j := 0; j < len(rest); j++ {
				if rest[j] == '/' {
					return rest[:j]
				}
			}
			return rest
		}
	}
	return "unknown"
}

func truncateS(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// ---- Codeforces ----

type Codeforces struct {
	Handle  string
	BaseURL string
}

func (c *Codeforces) Name() string { return "codeforces" }

type cfResponse struct {
	Status string `json:"status"`
	Result []struct {
		Rating        int    `json:"rating"`
		MaxRating     int    `json:"maxRating"`
		Rank          string `json:"rank"`
		Contributions int    `json:"contribution"`
	} `json:"result"`
}

func (c *Codeforces) Collect(ctx context.Context) ([]Snapshot, error) {
	base := c.BaseURL
	if base == "" {
		base = "https://codeforces.com/api"
	}
	var resp cfResponse
	url := fmt.Sprintf("%s/user.info?handles=%s", base, neturl.QueryEscape(c.Handle))
	if err := getJSON(ctx, url, nil, &resp); err != nil {
		return nil, err
	}
	if resp.Status != "OK" || len(resp.Result) == 0 {
		return nil, fmt.Errorf("codeforces: unexpected response")
	}
	u := resp.Result[0]
	return []Snapshot{
		{Source: "codeforces", Label: "rating", Value: u.Rating, Detail: fmt.Sprintf("max %d · %s", u.MaxRating, u.Rank)},
	}, nil
}

// ---- GitHub ----

type GitHub struct {
	User    string
	Token   string
	BaseURL string
}

func (g *GitHub) Name() string { return "github" }

func (g *GitHub) Collect(ctx context.Context) ([]Snapshot, error) {
	base := g.BaseURL
	if base == "" {
		base = "https://api.github.com"
	}
	headers := map[string]string{"Accept": "application/vnd.github+json"}
	if g.Token != "" {
		headers["Authorization"] = "Bearer " + g.Token
	}

	var profile struct {
		PublicRepos int `json:"public_repos"`
		Followers   int `json:"followers"`
	}
	if err := getJSON(ctx, fmt.Sprintf("%s/users/%s", base, g.User), headers, &profile); err != nil {
		return nil, err
	}

	var search struct {
		TotalCount int `json:"total_count"`
	}
	prQuery := neturl.QueryEscape(fmt.Sprintf("author:%s type:pr is:merged is:public", g.User))
	if err := getJSON(ctx, fmt.Sprintf("%s/search/issues?q=%s&per_page=1", base, prQuery), headers, &search); err != nil {
		search.TotalCount = -1
	}

	out := []Snapshot{
		{Source: "github", Label: "public repos", Value: profile.PublicRepos, Detail: fmt.Sprintf("%d followers", profile.Followers)},
	}
	if search.TotalCount >= 0 {
		out = append(out, Snapshot{Source: "github", Label: "merged PRs", Value: search.TotalCount})
	}
	return out, nil
}

// ---- LeetCode ----

type LeetCode struct {
	User    string
	Session string
	BaseURL string
}

func (l *LeetCode) Name() string { return "leetcode" }

func (l *LeetCode) Collect(ctx context.Context) ([]Snapshot, error) {
	base := l.BaseURL
	if base == "" {
		base = "https://leetcode.com/graphql"
	}
	queryBody, err := json.Marshal(map[string]any{
		"query":     "query userProfile($username:String!){matchedUser(username:$username){submitStats:{acSubmissionNum{difficulty count}}}}",
		"variables": map[string]string{"username": l.User},
	})
	if err != nil {
		return nil, err
	}
	headers := map[string]string{"Content-Type": "application/json"}
	if l.Session != "" {
		headers["Cookie"] = "LEETCODE_SESSION=" + l.Session
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base, strings.NewReader(string(queryBody)))
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("leetcode returned %d: %s", resp.StatusCode, truncateS(string(body), 120))
	}
	var parsed struct {
		Data struct {
			MatchedUser struct {
				SubmitStats struct {
					AC []struct {
						Difficulty string `json:"difficulty"`
						Count      int    `json:"count"`
					} `json:"acSubmissionNum"`
				} `json:"submitStats"`
			} `json:"matchedUser"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	for _, d := range parsed.Data.MatchedUser.SubmitStats.AC {
		if d.Difficulty == "All" {
			return []Snapshot{{Source: "leetcode", Label: "solved total", Value: d.Count}}, nil
		}
	}
	return nil, fmt.Errorf("leetcode: no totals in response")
}

func FormatSnapshots(snaps []Snapshot) string {
	out := ""
	for i, s := range snaps {
		if i > 0 {
			out += "\n"
		}
		detail := ""
		if s.Detail != "" {
			detail = " · " + s.Detail
		}
		out += " " + pad(s.Source, 11) + pad(s.Label, 15) + padRight(strconv.Itoa(s.Value), 7) + detail
	}
	return out
}

func pad(s string, n int) string {
	for len(s) < n {
		s += " "
	}
	return s
}

func padRight(s string, n int) string { return pad(s, n) }
