package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rivetron/slate/src/models"
)

func useTempHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "xdg"))
	t.Chdir(t.TempDir())
	return dir
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDefaults(t *testing.T) {
	useTempHome(t)

	loader := New()
	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if cfg.Theme.Mode != "auto" || loader.GetConfigPath() != "" {
		t.Errorf("expected defaults, got %+v from %q", cfg, loader.GetConfigPath())
	}
}

func TestLoadPrefersCurrentDirectory(t *testing.T) {
	home := useTempHome(t)
	xdgPath := filepath.Join(home, "xdg", "slate", "slate.yaml")
	write(t, xdgPath, "theme:\n  mode: light\n")

	loader := New()
	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if cfg.Theme.Mode != "light" || loader.GetConfigPath() != xdgPath {
		t.Errorf("XDG config was not used: %+v from %q", cfg.Theme, loader.GetConfigPath())
	}

	write(t, "slate.yaml", "theme:\n  mode: dark\npresentation:\n  wordwrap: 60\n")
	cfg, err = New().Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if cfg.Theme.Mode != "dark" || cfg.Presentation.WordWrap != 60 {
		t.Errorf("local config was not used: %+v", cfg)
	}
	if len(cfg.Keybindings.Quit) == 0 {
		t.Error("missing values should keep their defaults")
	}
}

func TestLoadInvalidFile(t *testing.T) {
	useTempHome(t)
	write(t, "slate.yaml", "theme: [")

	if _, err := New().Load(); err == nil {
		t.Error("expected an error for invalid YAML")
	}
}

func TestLoadFromFileErrors(t *testing.T) {
	for name, path := range map[string]string{
		"missing":   filepath.Join(t.TempDir(), "missing.yaml"),
		"directory": t.TempDir(),
	} {
		if _, err := New().LoadFromFile(path); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestCreateDefaultConfig(t *testing.T) {
	home := useTempHome(t)

	path, err := CreateDefaultConfig()
	if err != nil {
		t.Fatalf("CreateDefaultConfig() failed: %v", err)
	}
	if want := filepath.Join(home, ".config", "slate", "slate.yaml"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}

	cfg, err := New().LoadFromFile(path)
	if err != nil {
		t.Fatalf("the created config cannot be loaded: %v", err)
	}
	if err := ValidateConfig(cfg); err != nil {
		t.Errorf("the created config is invalid: %v", err)
	}

	if _, err := CreateDefaultConfig(); err == nil {
		t.Error("an existing config must not be overwritten")
	}
}

func TestSave(t *testing.T) {
	useTempHome(t)

	cfg := models.NewDefaultConfig()
	cfg.Theme.Mode = "dark"

	loader := New()
	if err := loader.Save(cfg); err != nil {
		t.Fatalf("Save() failed: %v", err)
	}

	saved, err := New().Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if saved.Theme.Mode != "dark" {
		t.Errorf("saved mode = %q, want dark", saved.Theme.Mode)
	}

	loader.configPath = filepath.Join(t.TempDir(), "missing", "slate.yaml")
	if err := loader.Save(cfg); err == nil {
		t.Error("expected an error for an unwritable path")
	}
}

func TestConfigDirectoryErrors(t *testing.T) {
	home := useTempHome(t)
	write(t, filepath.Join(home, ".config"), "not a directory")

	if _, err := CreateDefaultConfig(); err == nil {
		t.Error("CreateDefaultConfig() should fail")
	}
	if err := New().Save(models.NewDefaultConfig()); err == nil {
		t.Error("Save() should fail")
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name   string
		change func(cfg *models.Config)
		want   string
	}{
		{"defaults", func(*models.Config) {}, ""},
		{"theme mode", func(cfg *models.Config) { cfg.Theme.Mode = "blue" }, "invalid theme mode"},
		{"word wrap", func(cfg *models.Config) { cfg.Presentation.WordWrap = -1 }, "word wrap"},
		{"margin", func(cfg *models.Config) { cfg.Presentation.Margin = -1 }, "margin"},
		{"padding", func(cfg *models.Config) { cfg.Presentation.Padding = -1 }, "padding"},
		{"next", func(cfg *models.Config) { cfg.Keybindings.Next = nil }, "next keybinding"},
		{"previous", func(cfg *models.Config) { cfg.Keybindings.Previous = nil }, "previous keybinding"},
		{"quit", func(cfg *models.Config) { cfg.Keybindings.Quit = nil }, "quit keybinding"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := models.NewDefaultConfig()
			tt.change(cfg)

			err := ValidateConfig(cfg)
			if tt.want == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestExampleConfig(t *testing.T) {
	if example := ExampleConfig(); !strings.Contains(example, "keybindings:") {
		t.Errorf("unexpected example: %s", example)
	}
}
