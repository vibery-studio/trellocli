package api

type Board struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Desc   string `json:"desc,omitempty"`
	URL    string `json:"url,omitempty"`
	Closed bool   `json:"closed,omitempty"`
}

type List struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	IDBoard string `json:"idBoard,omitempty"`
	Closed  bool   `json:"closed,omitempty"`
	Pos     float64 `json:"pos,omitempty"`
}

type Card struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Desc     string   `json:"desc,omitempty"`
	Due      string   `json:"due,omitempty"`
	IDList   string   `json:"idList,omitempty"`
	IDBoard  string   `json:"idBoard,omitempty"`
	IDLabels []string `json:"idLabels,omitempty"`
	URL      string   `json:"url,omitempty"`
	Closed   bool     `json:"closed,omitempty"`
	Pos      float64  `json:"pos,omitempty"`
	ShortLink string  `json:"shortLink,omitempty"`
}

type Label struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Color   string `json:"color,omitempty"`
	IDBoard string `json:"idBoard,omitempty"`
}

type Member struct {
	ID       string `json:"id"`
	Username string `json:"username,omitempty"`
	FullName string `json:"fullName,omitempty"`
}

type Comment struct {
	ID   string `json:"id"`
	Data struct {
		Text string `json:"text"`
	} `json:"data"`
	Date       string `json:"date,omitempty"`
	MemberCreator *Member `json:"memberCreator,omitempty"`
}
