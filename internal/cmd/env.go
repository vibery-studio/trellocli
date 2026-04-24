package cmd

import (
	"fmt"
	"os"

	"github.com/vibery-studio/trellocli/internal/config"
)

// envCheck is a lightweight diagnostic: shows which .env was loaded (if any)
// and whether required vars are present. Skips HTTP so it works pre-auth.
func envCheck(args []string) error {
	path, err := config.LoadDotEnv()
	if err != nil {
		return err
	}
	fmt.Println("Checked .env candidates (first existing is used):")
	for _, entry := range config.EnvCandidatesForDisplay() {
		// entry may be "/path" or "/path  (from $VAR)"
		p := entry
		if idx := strings_IndexSpace2(entry); idx >= 0 {
			p = entry[:idx]
		}
		marker := "  "
		if p == path {
			marker = "→ "
		}
		if _, err := os.Stat(p); err == nil {
			fmt.Printf("%s%s  [found]\n", marker, entry)
		} else {
			fmt.Printf("%s%s  [missing]\n", marker, entry)
		}
	}
	fmt.Println()
	fmt.Println("Resolved values:")
	report("TRELLO_API_KEY", mask(os.Getenv("TRELLO_API_KEY")))
	report("TRELLO_TOKEN", mask(os.Getenv("TRELLO_TOKEN")))
	report("TRELLO_WORKSPACE_ID", os.Getenv("TRELLO_WORKSPACE_ID"))
	report("TRELLO_DEFAULT_BOARD", os.Getenv("TRELLO_DEFAULT_BOARD"))
	report("TRELLO_FORMAT", os.Getenv("TRELLO_FORMAT"))
	report("TRELLOCLI_CONFIG_DIR", config.ConfigDir())
	fmt.Println()
	fmt.Println("Config file:", config.ConfigPath())
	return nil
}

func report(name, val string) {
	if val == "" {
		fmt.Printf("  %-20s (unset)\n", name)
	} else {
		fmt.Printf("  %-20s %s\n", name, val)
	}
}

func strings_IndexSpace2(s string) int {
	for i := 0; i < len(s)-1; i++ {
		if s[i] == ' ' && s[i+1] == ' ' {
			return i
		}
	}
	return -1
}

func mask(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "…" + s[len(s)-4:]
}
