package theme

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/rivetron/slate/src/models"
)

func TestNewManager(t *testing.T) {
	t.Setenv("COLORTERM", "truecolor")

	tests := []struct {
		mode, style, wantStyle string
		dark                   bool
	}{
		{ModeDark, "", GlamourDark, true},
		{ModeLight, "", GlamourLight, false},
		{ModeAuto, "", GlamourDark, true},
		{"unknown", "", GlamourDark, true},
		{ModeLight, GlamourDracula, GlamourDracula, false},
	}
	for _, tt := range tests {
		manager := NewManager(&models.ThemeConfig{Mode: tt.mode, GlamourStyle: tt.style})
		if manager.IsDark() != tt.dark || manager.GetGlamourStyle() != tt.wantStyle {
			t.Errorf("mode %q style %q: dark=%v style=%q", tt.mode, tt.style, manager.IsDark(), manager.GetGlamourStyle())
		}
	}
}

func TestDetectWithoutTerminalOrMacOS(t *testing.T) {
	t.Setenv("COLORTERM", "")
	t.Setenv("PATH", t.TempDir()) // the macOS "defaults" command cannot be found

	if NewManager(&models.ThemeConfig{Mode: ModeAuto}).IsDark() {
		t.Error("expected the light theme when nothing can be detected")
	}
}

func TestToggleMode(t *testing.T) {
	t.Setenv("COLORTERM", "truecolor")

	manager := NewManager(&models.ThemeConfig{Mode: ModeAuto})
	dark := manager.GetColorScheme()

	manager.ToggleMode()
	if manager.IsDark() || manager.GetGlamourStyle() != GlamourLight || manager.GetColorScheme() == dark {
		t.Error("toggling auto on a dark terminal should switch to light")
	}
	manager.ToggleMode()
	if !manager.IsDark() || manager.GetGlamourStyle() != GlamourDark {
		t.Error("toggling light should switch to dark")
	}
	manager.ToggleMode()
	if manager.IsDark() {
		t.Error("toggling dark should switch to light")
	}

	unknown := NewManager(&models.ThemeConfig{Mode: "unknown"})
	unknown.ToggleMode()
	if !unknown.IsDark() {
		t.Error("toggling an unknown mode should switch to dark")
	}
}

func TestStyles(t *testing.T) {
	manager := NewManager(&models.ThemeConfig{Mode: ModeDark})
	manager.SetGlamourStyle(GlamourPink)
	if manager.GetGlamourStyle() != GlamourPink {
		t.Error("SetGlamourStyle() was ignored")
	}

	scheme := manager.GetColorScheme()
	for name, tt := range map[string]struct {
		style lipgloss.Style
		want  lipgloss.Color
	}{
		"title":    {manager.TitleStyle(), scheme.Primary},
		"subtitle": {manager.SubtitleStyle(), scheme.Muted},
		"success":  {manager.SuccessStyle(), scheme.Success},
		"error":    {manager.ErrorStyle(), scheme.Error},
		"help":     {manager.HelpStyle(), scheme.Muted},
	} {
		if got := tt.style.GetForeground(); got != tt.want {
			t.Errorf("%s colour = %v, want %v", name, got, tt.want)
		}
	}
	if got := manager.BorderStyle().GetBorderTopForeground(); got != scheme.Border {
		t.Errorf("border colour = %v, want %v", got, scheme.Border)
	}
}
