package tests

import (
	"os"
	"strings"
	"testing"

	engine "github.com/Ayaan00139/miniredis/Stores/engine"
)

var startSize int64

func withStdin(t *testing.T, input string, fn func()) {
	t.Helper()
	origStdin := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe failed: %v", err)
	}
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = origStdin
		_ = r.Close()
	})

	if _, err := w.WriteString(input); err != nil {
		t.Fatalf("write to pipe failed: %v", err)
	}
	_ = w.Close()

	fn()
}

func TestCli_SetGetAndQuitSaveYes(t *testing.T) {
	dir := t.TempDir()
	origDir, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })

	startSize = 0
	s := engine.NewStore(100)

	input := strings.Join([]string{
		"SET mykey myval",
		"GET mykey",
		"QUIT",
		"YES",
	}, "\n") + "\n"

	withStdin(t, input, func() {
		engine.Cli(s, startSize)
	})

	got, err := s.Get("mykey")
	if err != nil {
		t.Fatalf("expected mykey to exist, got err: %v", err)
	}
	if got != "myval" {
		t.Fatalf("expected myval, got %q", got)
	}

	data, err := os.ReadFile("appendonly.aof")
	if err != nil {
		t.Fatalf("expected appendonly.aof to exist: %v", err)
	}
	if !strings.Contains(string(data), "SET mykey myval") {
		t.Fatalf("expected appendonly.aof to contain SET mykey myval, got %q", string(data))
	}
}

func TestCli_QuitSaveNoTruncates(t *testing.T) {
	dir := t.TempDir()
	origDir, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })

	initial := "SET oldkey oldval\n"
	if err := os.WriteFile("appendonly.aof", []byte(initial), 0644); err != nil {
		t.Fatal(err)
	}
	startSize = int64(len(initial))

	s := engine.NewStore(100)

	input := strings.Join([]string{
		"SET tempkey tempval",
		"QUIT",
		"NO",
	}, "\n") + "\n"

	withStdin(t, input, func() {
		engine.Cli(s, startSize)
	})

	data, err := os.ReadFile("appendonly.aof")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != initial {
		t.Fatalf("expected appendonly.aof to be truncated back to %q, got %q", initial, string(data))
	}
}
