package cmd

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/vibery-studio/trellocli/internal/api"
	"github.com/vibery-studio/trellocli/internal/output"
)

var cardGroup = &Group{
	Name:    "card",
	Summary: "Cards: create/read/update/archive/comment",
	SubOrder: []string{"list", "get", "create", "update", "move", "archive", "comment", "comments"},
	Subs: map[string]Command{
		"list":     {Name: "list", Summary: "List cards (--list ID | --board ID)", Run: cardList},
		"get":      {Name: "get", Summary: "Get a card (--id ID)", Run: cardGet},
		"create":   {Name: "create", Summary: "Create a card (--list ID --name NAME [...])", Run: cardCreate},
		"update":   {Name: "update", Summary: "Update card fields (--id ID [--name --desc --due --list])", Run: cardUpdate},
		"move":     {Name: "move", Summary: "Move card to another list (--id ID --list ID [--pos])", Run: cardMove},
		"archive":  {Name: "archive", Summary: "Archive a card (--id ID)", Run: cardArchive},
		"comment":  {Name: "comment", Summary: "Add a comment (--id ID --text STRING)", Run: cardComment},
		"comments": {Name: "comments", Summary: "List comments on a card (--id ID)", Run: cardComments},
	},
}

func cardList(c *Ctx) error {
	fs := flag.NewFlagSet("card list", flag.ContinueOnError)
	listID := fs.String("list", "", "list ID")
	boardID := fs.String("board", "", "board ID (alternative to --list)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *listID == "" && *boardID == "" {
		return errMissing("--list or --board")
	}
	cards, err := c.Client.Cards(api.CardListOpts{ListID: *listID, BoardID: *boardID})
	if err != nil {
		return err
	}
	return output.Print(c.Format, cards)
}

func cardGet(c *Ctx) error {
	fs := flag.NewFlagSet("card get", flag.ContinueOnError)
	id := fs.String("id", "", "card ID (required)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *id == "" {
		return errMissing("--id")
	}
	card, err := c.Client.Card(*id)
	if err != nil {
		return err
	}
	return output.Print(c.Format, card)
}

func cardCreate(c *Ctx) error {
	fs := flag.NewFlagSet("card create", flag.ContinueOnError)
	listID := fs.String("list", "", "list ID (required)")
	name := fs.String("name", "", "card name (required)")
	desc := fs.String("desc", "", "description (markdown; use '-' for stdin)")
	descFile := fs.String("desc-file", "", "read description from a file (markdown supported)")
	due := fs.String("due", "", "due date (ISO8601 or natural: null to clear)")
	labels := fs.String("labels", "", "comma-separated label IDs")
	members := fs.String("members", "", "comma-separated member IDs")
	pos := fs.String("pos", "", "position: top | bottom | <number>")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *listID == "" {
		return errMissing("--list")
	}
	if *name == "" {
		return errMissing("--name")
	}
	descBody, err := resolveText(*desc, *descFile)
	if err != nil {
		return fmt.Errorf("desc: %w", err)
	}
	card, err := c.Client.CreateCard(api.CardCreateOpts{
		ListID:    *listID,
		Name:      *name,
		Desc:      descBody,
		Due:       *due,
		LabelIDs:  splitCSV(*labels),
		MemberIDs: splitCSV(*members),
		Pos:       *pos,
	})
	if err != nil {
		return err
	}
	return output.Print(c.Format, card)
}

func cardUpdate(c *Ctx) error {
	fs := flag.NewFlagSet("card update", flag.ContinueOnError)
	id := fs.String("id", "", "card ID (required)")
	name := fs.String("name", "", "new name")
	desc := fs.String("desc", "", "new description (markdown; use '-' for stdin)")
	descFile := fs.String("desc-file", "", "read description from a file (markdown supported)")
	due := fs.String("due", "", "new due date (use 'null' to clear)")
	listID := fs.String("list", "", "move to list ID")
	pos := fs.String("pos", "", "position: top | bottom | <number>")
	closed := fs.String("closed", "", "true | false")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *id == "" {
		return errMissing("--id")
	}

	opts := api.CardUpdateOpts{}
	if isSet(fs, "name") {
		opts.Name = name
	}
	if isSet(fs, "desc") || isSet(fs, "desc-file") {
		body, err := resolveText(*desc, *descFile)
		if err != nil {
			return fmt.Errorf("desc: %w", err)
		}
		opts.Desc = &body
	}
	if isSet(fs, "due") {
		v := *due
		if v == "null" {
			v = ""
		}
		opts.Due = &v
	}
	if isSet(fs, "list") {
		opts.IDList = listID
	}
	if isSet(fs, "pos") {
		opts.Pos = pos
	}
	if isSet(fs, "closed") {
		b := *closed == "true"
		opts.Closed = &b
	}

	card, err := c.Client.UpdateCard(*id, opts)
	if err != nil {
		return err
	}
	return output.Print(c.Format, card)
}

func cardMove(c *Ctx) error {
	fs := flag.NewFlagSet("card move", flag.ContinueOnError)
	id := fs.String("id", "", "card ID (required)")
	listID := fs.String("list", "", "target list ID (required)")
	pos := fs.String("pos", "", "position: top | bottom | <number>")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *id == "" {
		return errMissing("--id")
	}
	if *listID == "" {
		return errMissing("--list")
	}
	opts := api.CardUpdateOpts{IDList: listID}
	if *pos != "" {
		opts.Pos = pos
	}
	card, err := c.Client.UpdateCard(*id, opts)
	if err != nil {
		return err
	}
	return output.Print(c.Format, card)
}

func cardArchive(c *Ctx) error {
	fs := flag.NewFlagSet("card archive", flag.ContinueOnError)
	id := fs.String("id", "", "card ID (required)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *id == "" {
		return errMissing("--id")
	}
	card, err := c.Client.ArchiveCard(*id)
	if err != nil {
		return err
	}
	return output.Print(c.Format, card)
}

func cardComment(c *Ctx) error {
	fs := flag.NewFlagSet("card comment", flag.ContinueOnError)
	id := fs.String("id", "", "card ID (required)")
	text := fs.String("text", "", "comment text (markdown; use '-' for stdin)")
	textFile := fs.String("text-file", "", "read comment from a file (markdown supported)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *id == "" {
		return errMissing("--id")
	}
	body, err := resolveText(*text, *textFile)
	if err != nil {
		return fmt.Errorf("text: %w", err)
	}
	if body == "" {
		return errMissing("--text or --text-file")
	}
	cm, err := c.Client.CommentCard(*id, body)
	if err != nil {
		return err
	}
	return output.Print(c.Format, cm)
}

func cardComments(c *Ctx) error {
	fs := flag.NewFlagSet("card comments", flag.ContinueOnError)
	id := fs.String("id", "", "card ID (required)")
	if err := fs.Parse(c.Args); err != nil {
		return err
	}
	if *id == "" {
		return errMissing("--id")
	}
	comments, err := c.Client.CardComments(*id)
	if err != nil {
		return err
	}
	return output.Print(c.Format, comments)
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// resolveText returns the effective text body given a literal value and an
// optional file path. Precedence:
//   - "" inline + "" file → ""
//   - "-" inline → read all of stdin
//   - file path set → read file contents (file wins if both set)
//   - otherwise return inline string as-is
func resolveText(inline, file string) (string, error) {
	if file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("read %s: %w", file, err)
		}
		return string(data), nil
	}
	if inline == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("read stdin: %w", err)
		}
		return string(data), nil
	}
	return inline, nil
}

func isSet(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}
