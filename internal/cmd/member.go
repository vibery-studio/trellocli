package cmd

import (
	"flag"

	"github.com/vibery-studio/trellocli/internal/output"
)

var memberGroup = &Group{
	Name:    "member",
	Summary: "Board members and self-identity",
	SubOrder: []string{"me", "list"},
	Subs: map[string]Command{
		"me":   {Name: "me", Summary: "Current authenticated user", Run: memberMe},
		"list": {Name: "list", Summary: "List members on a board (--board ID)", Run: memberList},
	},
}

func memberMe(c *Ctx) error {
	m, err := c.Client.Me()
	if err != nil {
		return err
	}
	return output.Print(c.Format, m)
}

func memberList(c *Ctx) error {
	fs := flag.NewFlagSet("member list", flag.ContinueOnError)
	board := fs.String("board", "", "board ID (required)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *board == "" {
		return errMissing("--board")
	}
	members, err := c.Client.BoardMembers(*board)
	if err != nil {
		return err
	}
	return output.Print(c.Format, members)
}
