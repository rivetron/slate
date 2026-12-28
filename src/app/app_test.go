package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func newApp(t *testing.T, content string) (*App, error) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("COLORTERM", "truecolor")
	t.Chdir(dir)

	path := filepath.Join(dir, "slides.md")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return New(path)
}

func startApp(t *testing.T) *App {
	t.Helper()
	app, err := newApp(t, "# One\n\n---\n\n# Two\n\n---\n\n# Three\n")
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return app
}

func press(app *App, key string) tea.Cmd {
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	switch key {
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	case "left":
		msg = tea.KeyMsg{Type: tea.KeyLeft}
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	}
	_, cmd := app.Update(msg)
	return cmd
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestNavigationKeys(t *testing.T) {
	app := startApp(t)

	steps := []struct {
		key  string
		want int
	}{
		{"right", 1}, {"left", 0}, {"G", 2}, {"g", 0}, {"b", 2}, {"h", 1}, {"x", 1},
	}
	for _, step := range steps {
		if cmd := press(app, step.key); cmd != nil {
			t.Fatalf("key %q returned an unexpected command", step.key)
		}
		if got := app.navigator.CurrentIndex(); got != step.want {
			t.Fatalf("after key %q: slide index = %d, want %d", step.key, got, step.want)
		}
	}
}

func TestQuit(t *testing.T) {
	app := startApp(t)

	if !isQuit(press(app, "q")) {
		t.Error("q should quit")
	}

	press(app, "G")
	if !isQuit(press(app, "right")) {
		t.Error("next on the last slide should quit")
	}
}

func TestHelp(t *testing.T) {
	app := startApp(t)

	press(app, "?")
	if view := app.View(); !strings.Contains(view, "Keyboard Shortcuts") {
		t.Errorf("help is not shown: %s", view)
	}

	if isQuit(press(app, "q")) {
		t.Error("q should only close the help")
	}
	if view := app.View(); !strings.Contains(view, "One") {
		t.Errorf("the slide is not shown after closing help: %s", view)
	}
}

func TestView(t *testing.T) {
	app, err := newApp(t, "# One\n\n---\n\n# Two\n")
	if err != nil {
		t.Fatal(err)
	}
	if app.Init() != nil {
		t.Error("Init() should not return a command")
	}
	if view := app.View(); view != "Loading..." {
		t.Errorf("View() before the first resize = %q", view)
	}

	app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	view := app.View()
	for _, want := range []string{"One", "1 / 2", "→ Next", "Q Quit"} {
		if !strings.Contains(view, want) {
			t.Errorf("first slide does not contain %q", want)
		}
	}
	if strings.Contains(view, "← Prev") {
		t.Error("first slide should not offer a previous slide")
	}

	press(app, "right")
	view = app.View()
	for _, want := range []string{"Two", "2 / 2", "← Prev", "🏁 End", "[Press Q to exit]"} {
		if !strings.Contains(view, want) {
			t.Errorf("last slide does not contain %q", want)
		}
	}

	app.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	if app.width != 60 || app.height != 20 || !strings.Contains(app.View(), "Two") {
		t.Error("resizing should keep showing the slide")
	}
}

func TestErrors(t *testing.T) {
	app := startApp(t)
	_, cmd := app.Update(errors.New("boom"))
	if !isQuit(cmd) {
		t.Error("an error should quit")
	}
	if view := app.View(); !strings.Contains(view, "Error: boom") {
		t.Errorf("the error is not shown: %s", view)
	}

	app, err := newApp(t, "# One\n")
	if err != nil {
		t.Fatal(err)
	}
	app.config.Theme.GlamourStyle = "missing-style"
	if _, cmd := app.Update(tea.WindowSizeMsg{Width: 80, Height: 24}); !isQuit(cmd) || app.err == nil {
		t.Error("an unknown style should quit with an error")
	}
}

func TestNewErrors(t *testing.T) {
	if _, err := newApp(t, "\n"); err == nil {
		t.Error("an empty presentation should be rejected")
	}
	if err := Run("missing.md"); err == nil {
		t.Error("a missing file should be rejected")
	}

	if err := os.WriteFile("slate.yaml", []byte("theme: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Run("slides.md"); err == nil {
		t.Error("an invalid config file should be rejected")
	}
}
