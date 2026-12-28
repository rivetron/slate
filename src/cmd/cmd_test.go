package cmd

import (
	"io"
	"os"
	"strings"
	"testing"
)

// execute runs slate with the given arguments and returns what it printed
func execute(t *testing.T, args ...string) string {
	t.Helper()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = stdout }()

	output := make(chan string)
	go func() {
		data, _ := io.ReadAll(reader)
		output <- string(data)
	}()

	rootCmd.SetArgs(args)
	Execute()
	_ = writer.Close()

	return <-output
}

func useTempHome(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Chdir(dir)
}

func expect(t *testing.T, output string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(output, want) {
			t.Errorf("output does not contain %q:\n%s", want, output)
		}
	}
}

func TestInit(t *testing.T) {
	useTempHome(t)

	expect(t, execute(t, "init"), "Created sample presentation: presentation.md")
	expect(t, execute(t, "init", "talk"), "Run: slate present talk.md")

	data, err := os.ReadFile("talk.md")
	if err != nil {
		t.Fatal(err)
	}
	expect(t, string(data), "# Welcome to slate", "\n---\n")
}

func TestConfigCommands(t *testing.T) {
	useTempHome(t)

	expect(t, execute(t, "config", "path"), "No configuration file found.")
	expect(t, execute(t, "config", "show"), "Mode: auto", "Word Wrap: 80", "Using default configuration")
	expect(t, execute(t, "config", "example"), "Example Configuration:", "wordwrap: 80")

	expect(t, execute(t, "config", "init"), "Created default config at:", "slate.yaml")
	expect(t, execute(t, "config", "path"), "slate.yaml")
	expect(t, execute(t, "config", "show"), "Config file:")
}

func TestVersion(t *testing.T) {
	expect(t, execute(t, "version"), "Terminal Presentation Tool", "github.com/rivetron/slate")
}
