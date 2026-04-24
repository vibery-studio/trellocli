package cmd

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/vibery-studio/trellocli/internal/api"
	"github.com/vibery-studio/trellocli/internal/config"
	"github.com/vibery-studio/trellocli/internal/output"
)

type Ctx struct {
	Client *api.Client
	Cfg    *config.Config
	Format output.Format
	Args   []string
}

type Handler func(*Ctx) error

type Group struct {
	Name     string
	Summary  string
	Subs     map[string]Command
	SubOrder []string
}

type Command struct {
	Name    string
	Summary string
	Run     Handler
}

var Groups = []*Group{
	boardGroup,
	listGroup,
	cardGroup,
	labelGroup,
	memberGroup,
}

func Dispatch(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		printRootHelp()
		return nil
	}

	head := args[0]
	rest := args[1:]

	// Top-level commands that don't need auth
	if head == "env" {
		return envCheck(rest)
	}
	if head == "raw" {
		return rawCmd(rest)
	}

	for _, g := range Groups {
		if g.Name == head {
			return dispatchGroup(g, rest)
		}
	}
	return fmt.Errorf("unknown command: %s (run 'trellocli help')", head)
}

func dispatchGroup(g *Group, args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		printGroupHelp(g)
		return nil
	}
	sub, ok := g.Subs[args[0]]
	if !ok {
		return fmt.Errorf("unknown subcommand: %s %s", g.Name, args[0])
	}

	// Shared flags: --format
	fs := flag.NewFlagSet(g.Name+" "+sub.Name, flag.ContinueOnError)
	formatFlag := fs.String("format", defaultFormat(), "output format: json | table | id")

	// Parse once to capture --format and strip it; subcommand re-parses its own flags from leftovers
	leftover, err := splitFormat(args[1:], fs, formatFlag)
	if err != nil {
		return err
	}

	if _, err := config.LoadDotEnv(); err != nil {
		return fmt.Errorf("load .env: %w", err)
	}
	auth, err := config.LoadAuth()
	if err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx := &Ctx{
		Client: api.New(auth),
		Cfg:    cfg,
		Format: output.Parse(*formatFlag),
		Args:   leftover,
	}
	return sub.Run(ctx)
}

// splitFormat extracts --format from args, returns remaining args.
// Supports both --format=json and --format json forms.
func splitFormat(args []string, fs *flag.FlagSet, dst *string) ([]string, error) {
	var kept []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--format" || a == "-format":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("--format requires a value")
			}
			*dst = args[i+1]
			i++
		case strings.HasPrefix(a, "--format="):
			*dst = strings.TrimPrefix(a, "--format=")
		case strings.HasPrefix(a, "-format="):
			*dst = strings.TrimPrefix(a, "-format=")
		default:
			kept = append(kept, a)
		}
	}
	_ = fs // keep signature for future use
	return kept, nil
}

func defaultFormat() string {
	if v := os.Getenv("TRELLO_FORMAT"); v != "" {
		return v
	}
	return "json"
}

func printRootHelp() {
	fmt.Println(`trellocli — CLI for Trello, designed for scripts and agents.

Usage:
  trellocli <group> <command> [flags]

Groups:
  board     Trello boards
  list      Lists within a board
  card      Cards (create/read/update/archive/comment)
  label     Board labels
  member    Board members

Utilities:
  env       Show which .env file is loaded and resolved values
  raw       Generic API passthrough (escape hatch for any Trello endpoint)

Global flags:
  --format <json|table|id>   Output format (default: json; env TRELLO_FORMAT)
  -h, --help                 Show help

Auth (required):
  TRELLO_API_KEY             Trello API key (https://trello.com/power-ups/admin)
  TRELLO_TOKEN               Trello user token

Auth may be loaded from a .env file (first match wins):
  1. $TRELLOCLI_ENV                     (path override)
  2. ./.env                              (current working dir)
  3. $TRELLOCLI_CONFIG_DIR/.env         (default: ~/.config/trellocli/.env)

Real env vars always override .env. Run 'trellocli env' to verify.

Run 'trellocli <group>' for subcommands.

Unofficial — not affiliated with Trello or Atlassian.`)
}

func printGroupHelp(g *Group) {
	fmt.Printf("trello %s — %s\n\nSubcommands:\n", g.Name, g.Summary)
	for _, name := range g.SubOrder {
		s := g.Subs[name]
		fmt.Printf("  %-12s %s\n", s.Name, s.Summary)
	}
	fmt.Println()
}
