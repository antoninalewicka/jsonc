package jsonc_test

import (
	"fmt"
	"log"

	"github.com/antoninalewicka/jsonc"
)

func ExampleToJSON() {
	src := []byte(`{
// Server endpoint
"url": "https://example.com/mcp",
"enabled": true,
}`)

	fmt.Println(string(jsonc.ToJSON(src)))
	// Output:
	// {
	//
	// "url": "https://example.com/mcp",
	// "enabled": true
	// }
}

func ExampleToJSONInPlace() {
	buf := []byte(`{"url": "https://example.com/mcp", /* comment */ "enabled": true,}`)

	out := jsonc.ToJSONInPlace(buf)
	fmt.Println(string(out))
	// Output:
	// {"url": "https://example.com/mcp",  "enabled": true}
}

func ExampleUnmarshal() {
	type config struct {
		URL     string `json:"url"`
		Enabled bool   `json:"enabled"`
	}

	src := []byte(`{
		/* MCP configuration */
		"url": "https://example.com/mcp",
		"enabled": true,
	}`)

	var cfg config
	if err := jsonc.Unmarshal(src, &cfg); err != nil {
		log.Fatal(err)
	}

	fmt.Println(cfg.URL, cfg.Enabled)
	// Output:
	// https://example.com/mcp true
}

func ExampleValid() {
	fmt.Println(jsonc.Valid([]byte(`{"a": 1, /* ok */}`)))
	fmt.Println(jsonc.Valid([]byte(`{"a": }`)))
	// Output:
	// true
	// false
}
