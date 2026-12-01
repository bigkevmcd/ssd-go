# SSD

SSD is a Go toolkit for applying Meilir Page-Jones' Structured Systems Design
(SSD) ideas to Go code.

It includes a static analyzer for selected design rules and generic dispatch
utilities that can expose their structure as a Mermaid diagram and an HTTP debug
page.

## Requirements

- Go 1.26 or newer

## Install

Install the `ssdlint` analyzer:

```sh
go install github.com/bigkevmcd/ssd/cmd/ssdlint@latest
```

Or run it from a checkout:

```sh
go run ./cmd/ssdlint ./...
```

## Analyzer

`ssdlint` checks function declarations for:

- **High fan-out**: more than seven unique functions called in a function body.
- **Control coupling**: a boolean parameter used as an `if` condition.
- **Stamp coupling**: a struct parameter with multiple fields where the function
  reads exactly one field.

The fan-out limit is currently seven. Functions whose doc comment contains
`ssdlint:dispatcher` are excluded from the fan-out check.

Run the analyzer against packages with:

```sh
ssdlint ./...
```

## Dispatch utilities

Package `pkg/ssd` provides:

- `Dispatcher[Key, In, Out]` for routing typed actions by key.
- Middleware for wrapping actions with shared behavior.
- `TransformPipeline` for composing afferent, transform, and efferent stages.
- `VisualDispatcher` for recording route metadata and exporting Mermaid
  structure charts or serving an HTML visualization.

For example:

```go
package main

import (
    "context"
    "fmt"

    "github.com/bigkevmcd/ssd/pkg/ssd"
)

func main() {
    router := ssd.NewDispatcher[string, string, string](7)
    router.Register("hello", func(ctx context.Context, name string) (string, error) {
        return "Hello, " + name, nil
    })

    greeting, err := router.Dispatch(context.Background(), "hello", "world")
    if err != nil {
        panic(err)
    }
    fmt.Println(greeting)
}
```

Use `NewVisualDispatcher` and `RegisterWithMeta` when you also want a structure
chart. The strings passed to `RegisterWithMeta` describe calls made by that
route; they are used in the visualization and are not inferred from Go code.
`ExportMermaid()` returns the chart source, and `HTTPHandler()` serves a debug
page with the chart and dispatcher metrics.

## Run the demo

Start the example bank API and visualization:

```sh
go run ./cmd/demo
```

The demo listens on `http://localhost:8080`:

- `GET /debug/ssd` serves the dispatcher's structure chart.
- `GET /tx?type=balance&acct=A1&token=valid-A1` returns the initial account
  balance.
- Use `type=deposit` or `type=withdraw` and provide an `amount` query parameter
  to update the balance. The demo accepts a token in the form
  `valid-<account-id>`.

The demo ledger is in-memory and resets when the process restarts.

## Test

```sh
go test ./...
```
