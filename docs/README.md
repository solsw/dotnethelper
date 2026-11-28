# dotnethelper

[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/dotnethelper.svg)](https://pkg.go.dev/github.com/solsw/dotnethelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/dotnethelper)

Use `dotnethelper` to check whether the local `dotnet` command can find a
.NET runtime or to get the SDK version selected for the current directory.

## Installation

The package requires Go 1.26 or later. Run this command in your Go module.

```sh
go get github.com/solsw/dotnethelper
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/solsw/dotnethelper"
)

func main() {
	fmt.Println(".NET runtime available:", dotnethelper.Installed())

	version, err := dotnethelper.Version()
	if err != nil {
		fmt.Println("Failed to get .NET SDK version:", err)
		return
	}
	fmt.Println(".NET SDK version:", version)
}
```

## API

### `func Installed() bool`

Returns `true` when `dotnet --list-runtimes` succeeds and lists at least one
runtime. An empty list, a missing executable, or a command failure returns
`false`. This check works on runtime-only installations.

### `func Version() (string, error)`

Returns the SDK version selected by `dotnet --version` in the current directory,
with surrounding whitespace removed. On failure it returns an empty string and
the command error.

For example, if a project’s `global.json` requires an unavailable SDK,
`Installed()` can return `true` while `Version()` returns an error.
Use `errors.Is(err, exec.ErrNotFound)` to detect a missing `dotnet` executable
on `PATH`. When the command exits unsuccessfully, use `errors.As` to retrieve
the `*exec.ExitError` and inspect its `Stderr` field for diagnostics.
