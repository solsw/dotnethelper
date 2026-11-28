package dotnethelper

import (
	"os/exec"
	"strings"
)

// Installed reports whether the dotnet executable on PATH lists at least one
// installed [.NET] runtime.
//
// [.NET]: https://dotnet.microsoft.com/
func Installed() bool {
	runtimes, err := exec.Command("dotnet", "--list-runtimes").Output()
	return err == nil && strings.TrimSpace(string(runtimes)) != ""
}

// Version returns the [.NET] SDK version selected by 'dotnet --version' in the
// current directory. It returns an error if no compatible SDK is available.
//
// If 'dotnet --version' fails, the returned error will usually be of type [*exec.ExitError],
// whose Stderr field contains the command's error output.
//
// [.NET]: https://dotnet.microsoft.com/
func Version() (string, error) {
	o, err := exec.Command("dotnet", "--version").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(o)), nil
}
