package dotnethelper

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func skipIfNoDotnet(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Skipf("dotnet not found in PATH: %v", err)
	}
}

func TestInstalledWithUnavailableSDK(t *testing.T) {
	skipIfNoDotnet(t)
	runtimes, err := exec.Command("dotnet", "--list-runtimes").Output()
	if err != nil || strings.TrimSpace(string(runtimes)) == "" {
		t.Skip("requires an installed .NET runtime")
	}
	t.Chdir(t.TempDir())
	const pin = `{"sdk":{"version":"99.0.100","rollForward":"disable"}}`
	if err := os.WriteFile("global.json", []byte(pin), 0600); err != nil {
		t.Fatal(err)
	}
	if !Installed() {
		t.Error("Installed() returned false with a runtime available")
	}
	version, err := Version()
	var exitErr *exec.ExitError
	if version != "" || !errors.As(err, &exitErr) {
		t.Errorf("Version() = %q, %v; want empty version and an exit error", version, err)
	}
}

func TestVersion(t *testing.T) {
	skipIfNoDotnet(t)
	t.Chdir(t.TempDir())
	output, err := exec.Command("dotnet", "--version").Output()
	if err != nil {
		t.Skipf("requires a usable .NET SDK: %v", err)
	}
	got, err := Version()
	if want := strings.TrimSpace(string(output)); err != nil || got == "" || got != want {
		t.Errorf("Version() = %q, %v; want %q, nil", got, err, want)
	}
}

func TestMissingDotnet(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if Installed() {
		t.Error("Installed() returned true without dotnet on PATH")
	}
	if version, err := Version(); version != "" || !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("Version() = %q, %v; want empty version and a lookup error", version, err)
	}
}
