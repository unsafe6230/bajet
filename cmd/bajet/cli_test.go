package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bajet/internal/features/users"
	"bajet/internal/platform/database"
	"bajet/internal/platform/password"
)

// buildCLI compiles the command once per test so the test exercises the real
// binary, its flags, and its stdin handling, not just the service.
func buildCLI(t *testing.T) (string, string) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Fatalf("go toolchain is not on PATH: %v", err)
	}
	dir := t.TempDir()
	binary := filepath.Join(dir, "bajet")
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build bajet: %v\n%s", err, output)
	}
	return binary, filepath.Join(dir, "bajet.db")
}

func runCLI(t *testing.T, binary, dbPath, stdin string, args ...string) (string, string, error) {
	t.Helper()
	command := exec.Command(binary, args...)
	command.Env = append(os.Environ(),
		"APP_ENV=test",
		"DB_PATH="+dbPath,
		"APP_DATA_DIR="+filepath.Dir(dbPath),
		"LOG_LEVEL=error",
	)
	if stdin != "" {
		command.Stdin = strings.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	return stdout.String(), stderr.String(), err
}

func openService(t *testing.T, dbPath string) *users.Service {
	t.Helper()
	db, err := database.OpenFile(dbPath, false)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	now := func() time.Time { return time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC) }
	return users.NewService(users.NewSQLRepository(db.DB), now)
}

func TestCLIAddsListsAndResetsAPassword(t *testing.T) {
	binary, dbPath := buildCLI(t)
	stdout, stderr, err := runCLI(
		t, binary, dbPath, "kata-sandi-panjang\n",
		"user", "add", "--username", "budi", "--display-name", "Budi", "--password-stdin",
	)
	if err != nil {
		t.Fatalf("user add: %v\n%s", err, stderr)
	}
	if !strings.Contains(stdout, "budi") {
		t.Fatalf("add output=%q", stdout)
	}

	stdout, stderr, err = runCLI(t, binary, dbPath, "", "user", "list")
	if err != nil {
		t.Fatalf("user list: %v\n%s", err, stderr)
	}
	if !strings.Contains(stdout, "budi") || !strings.Contains(stdout, "Budi") {
		t.Fatalf("list output=%q", stdout)
	}

	_, stderr, err = runCLI(
		t, binary, dbPath, "kata-sandi-baru-panjang\n",
		"user", "passwd", "--username", "budi", "--password-stdin",
	)
	if err != nil {
		t.Fatalf("user passwd: %v\n%s", err, stderr)
	}
	service := openService(t, dbPath)
	stored, err := service.Credentials(context.Background(), "budi")
	if err != nil {
		t.Fatalf("credentials: %v", err)
	}
	if err := password.Compare(stored.PasswordHash, "kata-sandi-baru-panjang"); err != nil {
		t.Fatalf("new password does not verify: %v", err)
	}
}

func TestCLIRejectsShortPasswordAndUnknownUser(t *testing.T) {
	binary, dbPath := buildCLI(t)
	_, stderr, err := runCLI(
		t, binary, dbPath, "pendek\n",
		"user", "add", "--username", "siti", "--display-name", "Siti", "--password-stdin",
	)
	if err == nil {
		t.Fatal("short password must fail")
	}
	if !strings.Contains(stderr, "minimal 12 karakter") {
		t.Fatalf("stderr=%q", stderr)
	}
	_, stderr, err = runCLI(
		t, binary, dbPath, "kata-sandi-panjang\n",
		"user", "add", "--username", "budi", "--display-name", "Budi", "--password-stdin",
	)
	if err != nil {
		t.Fatalf("seed user: %v\n%s", err, stderr)
	}
	_, _, err = runCLI(
		t, binary, dbPath, "kata-sandi-panjang\n",
		"user", "passwd", "--username", "hantu", "--password-stdin",
	)
	if err == nil {
		t.Fatal("unknown user must fail")
	}
}
