package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	DataDir      string
	DailyMinutes int
	Retention    map[string]float64

	GmailHost        string
	GmailUser        string
	GmailAppPassword string

	CFHandle        string
	GitHubToken     string
	GitHubUser      string
	LeetCodeSession string
	LeetCodeUser    string
	LinkedInCookie  string
	DriveCredsFile  string
	CalendarICSURL  string

	AIBaseURL     string
	AIAPIKey      string
	Notify        string
	PluginsDir    string
	AIModel       string
	RepoSyncRoot  string
}

// Load resolves configuration. Precedence: real environment variables override
// the first .env file found among $JARVIS_CONFIG, ./.env, ~/.config/jarvis/.env.
func Load() (*Config, error) {
	values := map[string]string{}
	for _, kv := range os.Environ() {
		if i := strings.IndexByte(kv, '='); i > 0 {
			values[kv[:i]] = kv[i+1:]
		}
	}
	if fileVals := loadFirstEnvFile(); fileVals != nil {
		for k, v := range fileVals {
			if _, set := os.LookupEnv(k); !set {
				values[k] = v
			}
		}
	}

	cfg := &Config{
		DataDir:      resolveDataDir(values),
		DailyMinutes: maxInt(1, intValue(values["JARVIS_DAILY_MINUTES"], 90)),
		Retention: map[string]float64{
			"math":     floatValue(values["JARVIS_RETENTION_MATH"], 0.90),
			"dsa":      floatValue(values["JARVIS_RETENTION_DSA"], 0.85),
			"hunt":     floatValue(values["JARVIS_RETENTION_HUNT"], 0.85),
			"work":     floatValue(values["JARVIS_RETENTION_WORK"], 0.85),
			"research": floatValue(values["JARVIS_RETENTION_RESEARCH"], 0.85),
		},
		GmailHost:        firstNonEmpty(values["JARVIS_GMAIL_HOST"], "imap.gmail.com:993"),
		GmailUser:        values["JARVIS_GMAIL_USER"],
		GmailAppPassword: values["JARVIS_GMAIL_APP_PASSWORD"],
		CFHandle:         values["JARVIS_CF_HANDLE"],
		GitHubToken:      values["JARVIS_GITHUB_TOKEN"],
		GitHubUser:       values["JARVIS_GITHUB_USER"],
		LeetCodeSession:  values["JARVIS_LEETCODE_SESSION"],
		LeetCodeUser:     values["JARVIS_LEETCODE_USER"],
		LinkedInCookie:   values["JARVIS_LINKEDIN_COOKIE"],
		DriveCredsFile:   values["JARVIS_DRIVE_CREDENTIALS_FILE"],
		CalendarICSURL:   values["JARVIS_CALENDAR_ICS_URL"],
		AIBaseURL:        values["JARVIS_AI_BASE_URL"],
		AIAPIKey:         values["JARVIS_AI_API_KEY"],
		Notify:           firstNonEmpty(values["JARVIS_NOTIFY"], "0"),
		AIModel:          values["JARVIS_AI_MODEL"],
		PluginsDir:       firstNonEmpty(values["JARVIS_PLUGINS_DIR"], filepath.Join(values["JARVIS_DATA_DIR"], "plugins")),
		RepoSyncRoot:     values["JARVIS_REPO_SYNC_ROOT"],
	}
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return nil, fmt.Errorf("data dir: %w", err)
	}
	return cfg, nil
}

func (c *Config) HasGmail() bool      { return c.GmailUser != "" && c.GmailAppPassword != "" }
func (c *Config) HasGitHub() bool     { return c.GitHubToken != "" }
func (c *Config) HasCodeforces() bool { return c.CFHandle != "" }
func (c *Config) HasAI() bool         { return c.AIBaseURL != "" }

// resolveDataDir: $JARVIS_DATA_DIR (env or .env) wins. Otherwise ./data when
// running from a directory that looks like the repo or already has data/.
// Fallback: ~/.jarvis — stable no matter where jarvis is invoked from.
func resolveDataDir(values map[string]string) string {
	if v := values["JARVIS_DATA_DIR"]; v != "" {
		return v
	}
	if _, err := os.Stat("go.mod"); err == nil {
		return "./data"
	}
	if _, err := os.Stat("data"); err == nil {
		return "./data"
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".jarvis")
	}
	return "data"
}

func loadFirstEnvFile() map[string]string {
	paths := []string{}
	if p := os.Getenv("JARVIS_CONFIG"); p != "" {
		paths = append(paths, p)
	}
	paths = append(paths, ".env")
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "jarvis", ".env"))
	}
	for _, path := range paths {
		if vals, err := parseEnvFile(path); err == nil {
			return vals
		}
	}
	return nil
}

func parseEnvFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		i := strings.IndexByte(line, '=')
		if i <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:i])
		val := strings.TrimSpace(line[i+1:])
		if len(val) >= 2 && (val[0] == '"' && val[len(val)-1] == '"' || val[0] == '\'' && val[len(val)-1] == '\'') {
			val = val[1 : len(val)-1]
		}
		out[key] = val
	}
	return out, sc.Err()
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func intValue(s string, def int) int {
	if s == "" {
		return def
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func floatValue(s string, def float64) float64 {
	if s == "" {
		return def
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return def
}
