package api

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// --- Boards ---

func (c *Client) MyBoards() ([]Board, error) {
	q := url.Values{}
	q.Set("fields", "id,name,url,closed")
	q.Set("filter", "open")
	data, err := c.Get("/members/me/boards", q)
	if err != nil {
		return nil, err
	}
	var out []Board
	return out, json.Unmarshal(data, &out)
}

func (c *Client) Board(id string) (*Board, error) {
	q := url.Values{}
	q.Set("fields", "id,name,desc,url,closed")
	data, err := c.Get("/boards/"+id, q)
	if err != nil {
		return nil, err
	}
	var out Board
	return &out, json.Unmarshal(data, &out)
}

type BoardCreateOpts struct {
	Name          string
	Desc          string
	WorkspaceID   string // idOrganization
	DefaultLists  bool   // if false, skip Trello's stock To Do/Doing/Done lists
	DefaultLabels bool   // if false, skip stock labels
}

func (c *Client) CreateBoard(opts BoardCreateOpts) (*Board, error) {
	q := url.Values{}
	q.Set("name", opts.Name)
	if opts.Desc != "" {
		q.Set("desc", opts.Desc)
	}
	if opts.WorkspaceID != "" {
		q.Set("idOrganization", opts.WorkspaceID)
	}
	if opts.DefaultLists {
		q.Set("defaultLists", "true")
	} else {
		q.Set("defaultLists", "false")
	}
	if opts.DefaultLabels {
		q.Set("defaultLabels", "true")
	} else {
		q.Set("defaultLabels", "false")
	}
	data, err := c.Post("/boards", q, nil)
	if err != nil {
		return nil, err
	}
	var out Board
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) CloseBoard(id string) (*Board, error) {
	q := url.Values{}
	q.Set("closed", "true")
	data, err := c.Put("/boards/"+id, q, nil)
	if err != nil {
		return nil, err
	}
	var out Board
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) ReopenBoard(id string) (*Board, error) {
	q := url.Values{}
	q.Set("closed", "false")
	data, err := c.Put("/boards/"+id, q, nil)
	if err != nil {
		return nil, err
	}
	var out Board
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) DeleteBoard(id string) error {
	_, err := c.Delete("/boards/"+id, nil)
	return err
}

// --- Lists ---

func (c *Client) BoardLists(boardID string) ([]List, error) {
	q := url.Values{}
	q.Set("fields", "id,name,idBoard,closed,pos")
	q.Set("filter", "open")
	data, err := c.Get("/boards/"+boardID+"/lists", q)
	if err != nil {
		return nil, err
	}
	var out []List
	return out, json.Unmarshal(data, &out)
}

func (c *Client) CreateList(boardID, name string) (*List, error) {
	q := url.Values{}
	q.Set("name", name)
	q.Set("idBoard", boardID)
	data, err := c.Post("/lists", q, nil)
	if err != nil {
		return nil, err
	}
	var out List
	return &out, json.Unmarshal(data, &out)
}

// --- Cards ---

type CardListOpts struct {
	ListID  string
	BoardID string
}

func (c *Client) Cards(opts CardListOpts) ([]Card, error) {
	q := url.Values{}
	q.Set("fields", "id,name,desc,due,idList,idBoard,idLabels,url,closed,pos,shortLink")
	q.Set("filter", "open")
	var path string
	switch {
	case opts.ListID != "":
		path = "/lists/" + opts.ListID + "/cards"
	case opts.BoardID != "":
		path = "/boards/" + opts.BoardID + "/cards"
	default:
		return nil, fmt.Errorf("card list requires --list or --board")
	}
	data, err := c.Get(path, q)
	if err != nil {
		return nil, err
	}
	var out []Card
	return out, json.Unmarshal(data, &out)
}

func (c *Client) Card(id string) (*Card, error) {
	q := url.Values{}
	q.Set("fields", "id,name,desc,due,idList,idBoard,idLabels,url,closed,pos,shortLink")
	data, err := c.Get("/cards/"+id, q)
	if err != nil {
		return nil, err
	}
	var out Card
	return &out, json.Unmarshal(data, &out)
}

type CardCreateOpts struct {
	ListID      string
	Name        string
	Desc        string
	Due         string
	LabelIDs    []string
	MemberIDs   []string
	Pos         string // "top" | "bottom" | number as string
}

func (c *Client) CreateCard(opts CardCreateOpts) (*Card, error) {
	q := url.Values{}
	q.Set("idList", opts.ListID)
	q.Set("name", opts.Name)
	if opts.Desc != "" {
		q.Set("desc", opts.Desc)
	}
	if opts.Due != "" {
		q.Set("due", opts.Due)
	}
	if opts.Pos != "" {
		q.Set("pos", opts.Pos)
	}
	for _, l := range opts.LabelIDs {
		q.Add("idLabels", l)
	}
	for _, m := range opts.MemberIDs {
		q.Add("idMembers", m)
	}
	data, err := c.Post("/cards", q, nil)
	if err != nil {
		return nil, err
	}
	var out Card
	return &out, json.Unmarshal(data, &out)
}

type CardUpdateOpts struct {
	Name   *string
	Desc   *string
	Due    *string // "" to clear
	IDList *string
	Closed *bool
	Pos    *string
}

func (c *Client) UpdateCard(id string, opts CardUpdateOpts) (*Card, error) {
	q := url.Values{}
	if opts.Name != nil {
		q.Set("name", *opts.Name)
	}
	if opts.Desc != nil {
		q.Set("desc", *opts.Desc)
	}
	if opts.Due != nil {
		q.Set("due", *opts.Due)
	}
	if opts.IDList != nil {
		q.Set("idList", *opts.IDList)
	}
	if opts.Closed != nil {
		if *opts.Closed {
			q.Set("closed", "true")
		} else {
			q.Set("closed", "false")
		}
	}
	if opts.Pos != nil {
		q.Set("pos", *opts.Pos)
	}
	data, err := c.Put("/cards/"+id, q, nil)
	if err != nil {
		return nil, err
	}
	var out Card
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) ArchiveCard(id string) (*Card, error) {
	yes := true
	return c.UpdateCard(id, CardUpdateOpts{Closed: &yes})
}

func (c *Client) CommentCard(id, text string) (*Comment, error) {
	q := url.Values{}
	q.Set("text", text)
	data, err := c.Post("/cards/"+id+"/actions/comments", q, nil)
	if err != nil {
		return nil, err
	}
	var out Comment
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) CardComments(id string) ([]Comment, error) {
	q := url.Values{}
	q.Set("filter", "commentCard")
	data, err := c.Get("/cards/"+id+"/actions", q)
	if err != nil {
		return nil, err
	}
	var out []Comment
	return out, json.Unmarshal(data, &out)
}

// --- Labels ---

func (c *Client) BoardLabels(boardID string) ([]Label, error) {
	q := url.Values{}
	q.Set("fields", "id,name,color,idBoard")
	data, err := c.Get("/boards/"+boardID+"/labels", q)
	if err != nil {
		return nil, err
	}
	var out []Label
	return out, json.Unmarshal(data, &out)
}

func (c *Client) CreateLabel(boardID, name, color string) (*Label, error) {
	q := url.Values{}
	q.Set("name", name)
	q.Set("color", color)
	q.Set("idBoard", boardID)
	data, err := c.Post("/labels", q, nil)
	if err != nil {
		return nil, err
	}
	var out Label
	return &out, json.Unmarshal(data, &out)
}

// --- Members ---

func (c *Client) BoardMembers(boardID string) ([]Member, error) {
	q := url.Values{}
	q.Set("fields", "id,username,fullName")
	data, err := c.Get("/boards/"+boardID+"/members", q)
	if err != nil {
		return nil, err
	}
	var out []Member
	return out, json.Unmarshal(data, &out)
}

func (c *Client) Me() (*Member, error) {
	q := url.Values{}
	q.Set("fields", "id,username,fullName")
	data, err := c.Get("/members/me", q)
	if err != nil {
		return nil, err
	}
	var out Member
	return &out, json.Unmarshal(data, &out)
}
