package cmd

import (
	"flag"
	"fmt"
	"os"

	"github.com/vibery-studio/trellocli/internal/api"
	"github.com/vibery-studio/trellocli/internal/output"
)

var boardGroup = &Group{
	Name:     "board",
	Summary:  "Trello boards",
	SubOrder: []string{"list", "get", "create", "close", "reopen", "delete"},
	Subs: map[string]Command{
		"list":   {Name: "list", Summary: "List your open boards", Run: boardList},
		"get":    {Name: "get", Summary: "Get a board by ID (flag --id)", Run: boardGet},
		"create": {Name: "create", Summary: "Create a board (flags --name, --desc, --workspace, --default-lists, --default-labels)", Run: boardCreate},
		"close":  {Name: "close", Summary: "Close (archive) a board (flag --id)", Run: boardClose},
		"reopen": {Name: "reopen", Summary: "Reopen a closed board (flag --id)", Run: boardReopen},
		"delete": {Name: "delete", Summary: "Permanently delete a board (flags --id, --confirm)", Run: boardDelete},
	},
}

func boardList(c *Ctx) error {
	boards, err := c.Client.MyBoards()
	if err != nil {
		return err
	}
	return output.Print(c.Format, boards)
}

func boardGet(c *Ctx) error {
	fs := flag.NewFlagSet("board get", flag.ContinueOnError)
	id := fs.String("id", "", "board ID (required)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *id == "" {
		return errMissing("--id")
	}
	b, err := c.Client.Board(*id)
	if err != nil {
		return err
	}
	return output.Print(c.Format, b)
}

func boardCreate(c *Ctx) error {
	fs := flag.NewFlagSet("board create", flag.ContinueOnError)
	name := fs.String("name", "", "board name (required)")
	desc := fs.String("desc", "", "board description")
	workspace := fs.String("workspace", "", "workspace (idOrganization); defaults to $TRELLO_WORKSPACE_ID")
	defaultLists := fs.Bool("default-lists", false, "create Trello stock lists (To Do/Doing/Done); default false")
	defaultLabels := fs.Bool("default-labels", false, "create Trello stock labels; default false")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *name == "" {
		return errMissing("--name")
	}
	wsID := *workspace
	if wsID == "" {
		wsID = os.Getenv("TRELLO_WORKSPACE_ID")
	}
	b, err := c.Client.CreateBoard(api.BoardCreateOpts{
		Name:          *name,
		Desc:          *desc,
		WorkspaceID:   wsID,
		DefaultLists:  *defaultLists,
		DefaultLabels: *defaultLabels,
	})
	if err != nil {
		return err
	}
	return output.Print(c.Format, b)
}

func boardClose(c *Ctx) error {
	fs := flag.NewFlagSet("board close", flag.ContinueOnError)
	id := fs.String("id", "", "board ID (required)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *id == "" {
		return errMissing("--id")
	}
	b, err := c.Client.CloseBoard(*id)
	if err != nil {
		return err
	}
	return output.Print(c.Format, b)
}

func boardReopen(c *Ctx) error {
	fs := flag.NewFlagSet("board reopen", flag.ContinueOnError)
	id := fs.String("id", "", "board ID (required)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *id == "" {
		return errMissing("--id")
	}
	b, err := c.Client.ReopenBoard(*id)
	if err != nil {
		return err
	}
	return output.Print(c.Format, b)
}

func boardDelete(c *Ctx) error {
	fs := flag.NewFlagSet("board delete", flag.ContinueOnError)
	id := fs.String("id", "", "board ID (required)")
	confirm := fs.Bool("confirm", false, "must be set to actually delete (irreversible)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *id == "" {
		return errMissing("--id")
	}
	if !*confirm {
		return fmt.Errorf("refusing to delete board %s without --confirm (this is irreversible; consider 'board close' instead)", *id)
	}
	if err := c.Client.DeleteBoard(*id); err != nil {
		return err
	}
	fmt.Fprintf(ioErr(), "deleted board %s\n", *id)
	return nil
}
