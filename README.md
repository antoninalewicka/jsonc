# jsonc

[![CI](https://github.com/antoninalewicka/jsonc/actions/workflows/ci.yml/badge.svg)](https://github.com/antoninalewicka/jsonc/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/antoninalewicka/jsonc.svg)](https://pkg.go.dev/github.com/antoninalewicka/jsonc)

Zero-dependency Go library for converting JSON with Comments (JSONC) into standard JSON.

## Features

- Strips single-line comments (`// ...`)
- Strips multi-line block comments (`/* ... */`)
- Removes trailing commas before `}` and `]`
- Preserves all newline characters (`\n` and `\r\n`) so line numbers in parser errors stay accurate
- Leaves string literals (including URLs like `https://...` and escaped quotes) untouched
- Pure standard library, zero external dependencies

## Installation

```sh
go get github.com/antoninalewicka/jsonc
```

## Usage

```go
package main

import (
	"encoding/json"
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

	var cfg map[string]any
	if err := json.Unmarshal(jsonc.ToJSON(src), &cfg); err != nil {
		log.Fatal(err)
	}

	fmt.Println(cfg["url"], cfg["enabled"])
}
```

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
