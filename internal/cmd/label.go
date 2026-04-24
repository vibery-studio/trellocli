package cmd

import (
	"flag"

	"github.com/vibery-studio/trellocli/internal/output"
)

var labelGroup = &Group{
	Name:    "label",
	Summary: "Board labels",
	SubOrder: []string{"list", "create"},
	Subs: map[string]Command{
		"list":   {Name: "list", Summary: "List labels on a board (--board ID)", Run: labelList},
		"create": {Name: "create", Summary: "Create a label (--board ID --name NAME [--color COLOR])", Run: labelCreate},
	},
}

func labelList(c *Ctx) error {
	fs := flag.NewFlagSet("label list", flag.ContinueOnError)
	board := fs.String("board", "", "board ID (required)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *board == "" {
		return errMissing("--board")
	}
	labels, err := c.Client.BoardLabels(*board)
	if err != nil {
		return err
	}
	return output.Print(c.Format, labels)
}

func labelCreate(c *Ctx) error {
	fs := flag.NewFlagSet("label create", flag.ContinueOnError)
	board := fs.String("board", "", "board ID (required)")
	name := fs.String("name", "", "label name (required)")
	color := fs.String("color", "", "color: green|yellow|orange|red|purple|blue|sky|lime|pink|black (empty = none)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *board == "" {
		return errMissing("--board")
	}
	if *name == "" {
		return errMissing("--name")
	}
	l, err := c.Client.CreateLabel(*board, *name, *color)
	if err != nil {
		return err
	}
	return output.Print(c.Format, l)
}
