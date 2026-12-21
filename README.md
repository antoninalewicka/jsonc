# jsonc

[![CI](https://github.com/antoninalewicka/jsonc/actions/workflows/ci.yml/badge.svg)](https://github.com/antoninalewicka/jsonc/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/antoninalewicka/jsonc.svg)](https://pkg.go.dev/github.com/antoninalewicka/jsonc)
[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go)](./go.mod)
[![Release](https://img.shields.io/github/v/release/antoninalewicka/jsonc)](https://github.com/antoninalewicka/jsonc/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)

Zero-dependency Go library for converting JSON with Comments (JSONC) — such as `tsconfig.json`, VS Code `settings.json` / `tasks.json`, `devcontainer.json` and MCP configuration files — into standard JSON.

```jsonc
// Input (JSONC)
{
  /* Server configuration */
  "url": "https://example.com/mcp", // URLs inside strings stay intact
  "enabled": true,
}
```

```json
{
  "url": "https://example.com/mcp",
  "enabled": true
}
```

## Features

- Strips single-line comments (`// ...`) and multi-line block comments (`/* ... */`)
- Removes trailing commas before `}` and `]`
- Strips an optional leading UTF-8 BOM (`0xEF 0xBB 0xBF`)
- Preserves all newline characters (`\n` and `\r\n`) so line numbers in parser errors stay accurate
- Leaves string literals (including URLs like `https://...` and escaped quotes) untouched
- Pure standard library, zero external dependencies

## Installation

```sh
go get github.com/antoninalewicka/jsonc
```

## Usage

### `Unmarshal`, `Valid`, and `ToJSON`

```go
package main

import (
	"fmt"
	"log"

	"github.com/antoninalewicka/jsonc"
)

func main() {
	src := []byte(`{
		// Server configuration
		"url": "https://example.com/mcp",
		/* Multi-line
		   comment */
		"enabled": true,
	}`)

	if !jsonc.Valid(src) {
		log.Fatal("invalid JSONC")
	}

	var cfg map[string]any
	if err := jsonc.Unmarshal(src, &cfg); err != nil {
		log.Fatal(err)
	}

	fmt.Println(cfg["url"], cfg["enabled"])
}
```

Use `jsonc.ToJSON(src)` directly when you want the cleaned standard JSON `[]byte` (for example, to pass to `json.NewDecoder` or custom unmarshalers).

## Maintenance

Renovate groups pre-commit hook updates into a single PR during its weekly
Monday window (00:00-03:59 UTC). Updates are reviewed and merged manually.

Every PR runs pre-commit checks, Go tests with the race detector and Go linting
in CI. Local Go hooks are skipped in the pre-commit CI job because the dedicated
test and lint jobs run those checks.

Hook updates use `chore(deps)` commits and do not trigger a library release.
Release Please handles library releases separately.

## License

[MIT](./LICENSE)
