package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// LoadDotEnv tries a list of candidate paths and loads the first one found.
// Existing real env vars are never overwritten.
func LoadDotEnv() (string, error) {
	for _, p := range envCandidates() {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			if err := loadEnvFile(p); err != nil {
				return "", err
			}
			return p, nil
		}
	}
	return "", nil
}

func envCandidates() []string {
	var out []string
	if v := os.Getenv("TRELLOCLI_ENV"); v != "" {
		out = append(out, v)
	}
	// Back-compat: old TRELLO_ENV var
	if v := os.Getenv("TRELLO_ENV"); v != "" {
		out = append(out, v)
	}
	// CWD .env (local project)
	if cwd, err := os.Getwd(); err == nil {
		out = append(out, filepath.Join(cwd, ".env"))
	}
	// User config dir
	out = append(out, filepath.Join(ConfigDir(), ".env"))
	return out
}

func EnvCandidatesForDisplay() []string {
	var out []string
	if v := os.Getenv("TRELLOCLI_ENV"); v != "" {
		out = append(out, v+"  (from $TRELLOCLI_ENV)")
	}
	if v := os.Getenv("TRELLO_ENV"); v != "" {
		out = append(out, v+"  (from $TRELLO_ENV, deprecated)")
	}
	if cwd, err := os.Getwd(); err == nil {
		out = append(out, filepath.Join(cwd, ".env"))
	}
	out = append(out, filepath.Join(ConfigDir(), ".env"))
	return out
}

func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		val = trimQuotes(val)
		if _, set := os.LookupEnv(key); set {
			continue
		}
		if err := os.Setenv(key, val); err != nil {
			return err
		}
	}
	return s.Err()
}

func trimQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
