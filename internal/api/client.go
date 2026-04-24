package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/vibery-studio/trellocli/internal/config"
)

const baseURL = "https://api.trello.com/1"

type Client struct {
	auth *config.Auth
	http *http.Client
}

func New(auth *config.Auth) *Client {
	return &Client{
		auth: auth,
		http: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) do(method, path string, query url.Values, body any) ([]byte, error) {
	if query == nil {
		query = url.Values{}
	}
	query.Set("key", c.auth.Key)
	query.Set("token", c.auth.Token)

	u := baseURL + path + "?" + query.Encode()

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, u, reqBody)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("trello API %d %s: %s", resp.StatusCode, method, string(data))
	}
	return data, nil
}

func (c *Client) Get(path string, query url.Values) ([]byte, error) {
	return c.do("GET", path, query, nil)
}

func (c *Client) Post(path string, query url.Values, body any) ([]byte, error) {
	return c.do("POST", path, query, body)
}

func (c *Client) Put(path string, query url.Values, body any) ([]byte, error) {
	return c.do("PUT", path, query, body)
}

func (c *Client) Delete(path string, query url.Values) ([]byte, error) {
	return c.do("DELETE", path, query, nil)
}
