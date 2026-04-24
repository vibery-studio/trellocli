package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/vibery-studio/trellocli/internal/api"
	"github.com/vibery-studio/trellocli/internal/config"
)

func readAll(r io.Reader) ([]byte, error) { return io.ReadAll(r) }

// rawCmd is the generic API passthrough — escape hatch for endpoints not yet
// covered by a first-class group.
//
// Usage:
//   trellocli raw GET  /boards/{id}/actions --query filter=commentCard
//   trellocli raw POST /cards --field name=Hello --field idList=abc
//   trellocli raw POST /cards --json '{"name":"Hello","idList":"abc"}'
//   trellocli raw PUT  /cards/{id} --field due=2026-05-01
//   trellocli raw DELETE /cards/{id}
func rawCmd(args []string) error {
	if len(args) < 2 || args[0] == "-h" || args[0] == "--help" {
		printRawHelp()
		if len(args) == 0 {
			return fmt.Errorf("raw: method and path required")
		}
		return nil
	}

	method := strings.ToUpper(args[0])
	path := args[1]
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	switch method {
	case "GET", "POST", "PUT", "DELETE", "PATCH":
	default:
		return fmt.Errorf("raw: unsupported method %q (use GET|POST|PUT|DELETE|PATCH)", method)
	}

	query := url.Values{}
	var jsonBody string
	fields := map[string]string{}

	rest := args[2:]
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch {
		case a == "--query" || a == "-q":
			if i+1 >= len(rest) {
				return fmt.Errorf("--query requires k=v")
			}
			if err := addKV(query, rest[i+1]); err != nil {
				return err
			}
			i++
		case strings.HasPrefix(a, "--query="):
			if err := addKV(query, strings.TrimPrefix(a, "--query=")); err != nil {
				return err
			}
		case a == "--field" || a == "-f":
			if i+1 >= len(rest) {
				return fmt.Errorf("--field requires k=v")
			}
			if err := addField(fields, rest[i+1]); err != nil {
				return err
			}
			i++
		case strings.HasPrefix(a, "--field="):
			if err := addField(fields, strings.TrimPrefix(a, "--field=")); err != nil {
				return err
			}
		case a == "--json":
			if i+1 >= len(rest) {
				return fmt.Errorf("--json requires a JSON string (or @file or @-)")
			}
			v, err := readJSONArg(rest[i+1])
			if err != nil {
				return err
			}
			jsonBody = v
			i++
		case strings.HasPrefix(a, "--json="):
			v, err := readJSONArg(strings.TrimPrefix(a, "--json="))
			if err != nil {
				return err
			}
			jsonBody = v
		default:
			return fmt.Errorf("raw: unknown flag %q", a)
		}
	}

	if jsonBody != "" && len(fields) > 0 {
		return fmt.Errorf("raw: use --json OR --field, not both")
	}

	if _, err := config.LoadDotEnv(); err != nil {
		return fmt.Errorf("load .env: %w", err)
	}
	auth, err := config.LoadAuth()
	if err != nil {
		return err
	}
	client := api.New(auth)

	var body any
	if jsonBody != "" {
		var v any
		if err := json.Unmarshal([]byte(jsonBody), &v); err != nil {
			return fmt.Errorf("parse --json: %w", err)
		}
		body = v
	} else if len(fields) > 0 {
		body = fields
	}

	var data []byte
	switch method {
	case "GET":
		data, err = client.Get(path, query)
	case "POST":
		data, err = client.Post(path, query, body)
	case "PUT":
		data, err = client.Put(path, query, body)
	case "DELETE":
		data, err = client.Delete(path, query)
	case "PATCH":
		// Not exposed on client; fall back by using Put semantics won't be correct.
		// Trello uses PUT for updates — if a caller really wants PATCH, they can open an issue.
		return fmt.Errorf("raw: PATCH not supported by Trello API; use PUT")
	}
	if err != nil {
		return err
	}

	// Pretty-print if JSON, else raw passthrough.
	var pretty any
	if json.Unmarshal(data, &pretty) == nil {
		out, _ := json.MarshalIndent(pretty, "", "  ")
		fmt.Println(string(out))
	} else {
		fmt.Println(string(data))
	}
	return nil
}

func addKV(dst url.Values, kv string) error {
	eq := strings.IndexByte(kv, '=')
	if eq <= 0 {
		return fmt.Errorf("expected k=v, got %q", kv)
	}
	dst.Add(strings.TrimSpace(kv[:eq]), kv[eq+1:])
	return nil
}

func addField(dst map[string]string, kv string) error {
	eq := strings.IndexByte(kv, '=')
	if eq <= 0 {
		return fmt.Errorf("expected k=v, got %q", kv)
	}
	dst[strings.TrimSpace(kv[:eq])] = kv[eq+1:]
	return nil
}

// readJSONArg resolves a --json value. Supports:
//   - literal JSON string
//   - @path/to/file
//   - @- (stdin)
func readJSONArg(v string) (string, error) {
	if v == "@-" {
		b, err := readAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("read stdin: %w", err)
		}
		return string(b), nil
	}
	if strings.HasPrefix(v, "@") {
		b, err := os.ReadFile(v[1:])
		if err != nil {
			return "", fmt.Errorf("read %s: %w", v[1:], err)
		}
		return string(b), nil
	}
	return v, nil
}

func printRawHelp() {
	fmt.Println(`trellocli raw — generic Trello API passthrough.

Usage:
  trellocli raw <METHOD> <PATH> [flags]

Method: GET | POST | PUT | DELETE
Path:   Trello API path relative to https://api.trello.com/1 (leading / optional)

Flags:
  --query k=v       Add a URL query param (repeatable)
  --field k=v       Add a JSON body field (repeatable; POST/PUT)
  --json '<JSON>'   Raw JSON body. Also accepts @file or @- (stdin).

Auth key+token are added automatically.

Examples:
  # Fetch all comment actions on a board
  trellocli raw GET /boards/ABC123/actions --query filter=commentCard --query limit=50

  # Create a checklist on a card
  trellocli raw POST /checklists --field idCard=XYZ --field name=Prelaunch

  # Update a card's due date
  trellocli raw PUT /cards/XYZ --field due=2026-05-01T10:00:00Z

  # Complex body from a file
  trellocli raw POST /cards --json @newcard.json

  # Body from stdin
  echo '{"name":"Hi","idList":"..."}' | trellocli raw POST /cards --json @-

  # Delete a card permanently
  trellocli raw DELETE /cards/XYZ`)
}
