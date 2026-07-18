# dotnethelper
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/dotnethelper.svg)](https://pkg.go.dev/github.com/solsw/dotnethelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/dotnethelper)

Package **dotnethelper** contains [.NET](https://dotnet.microsoft.com/)-related helpers for Go.

It provides small, dependency-free helpers that shell out to the `dotnet`
command-line tool to inspect the local .NET installation.

## Installation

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
	if !dotnethelper.Installed() {
		fmt.Println(".NET is not installed")
		return
	}

	version, err := dotnethelper.Version()
	if err != nil {
		fmt.Println("failed to get .NET version:", err)
		return
	}
	fmt.Println(".NET version:", version)
}
```

## API

### `func Installed() bool`

Reports whether [.NET](https://dotnet.microsoft.com/) is installed, by checking
that `dotnet --version` runs successfully.

### `func Version() (string, error)`

Returns the version of the installed [.NET](https://dotnet.microsoft.com/) (as
reported by `dotnet --version`).

If `dotnet --version` fails, the returned error will usually be of type
[`*exec.ExitError`](https://pkg.go.dev/os/exec#ExitError), whose `Stderr` field
contains the command's error output.

## Requirements

The [.NET](https://dotnet.microsoft.com/) SDK or runtime must be installed and
the `dotnet` executable must be available on the system `PATH`.
