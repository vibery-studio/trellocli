package cmd

import (
	"flag"

	"github.com/vibery-studio/trellocli/internal/output"
)

var listGroup = &Group{
	Name:    "list",
	Summary: "Lists on a board",
	SubOrder: []string{"list", "create"},
	Subs: map[string]Command{
		"list":   {Name: "list", Summary: "List lists on a board (--board ID)", Run: listList},
		"create": {Name: "create", Summary: "Create a list (--board ID --name NAME)", Run: listCreate},
	},
}

func listList(c *Ctx) error {
	fs := flag.NewFlagSet("list list", flag.ContinueOnError)
	board := fs.String("board", "", "board ID (required)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *board == "" {
		return errMissing("--board")
	}
	lists, err := c.Client.BoardLists(*board)
	if err != nil {
		return err
	}
	return output.Print(c.Format, lists)
}

func listCreate(c *Ctx) error {
	fs := flag.NewFlagSet("list create", flag.ContinueOnError)
	board := fs.String("board", "", "board ID (required)")
	name := fs.String("name", "", "list name (required)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *board == "" {
		return errMissing("--board")
	}
	if *name == "" {
		return errMissing("--name")
	}
	l, err := c.Client.CreateList(*board, *name)
	if err != nil {
		return err
	}
	return output.Print(c.Format, l)
}
