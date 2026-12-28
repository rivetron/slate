package display

import (
	"errors"
	"strings"
	"testing"

	"github.com/rivetron/slate/src/models"
)

func newRenderer(t *testing.T, change func(cfg *models.Config)) *Renderer {
	t.Helper()
	cfg := models.NewDefaultConfig()
	if change != nil {
		change(cfg)
	}
	renderer, err := New(cfg, 80, 24)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	return renderer
}

func TestNewUnknownStyle(t *testing.T) {
	cfg := models.NewDefaultConfig()
	cfg.Theme.GlamourStyle = "missing-style"
	if _, err := New(cfg, 80, 24); err == nil {
		t.Error("expected an error for an unknown style")
	}
}

func TestRenderSlide(t *testing.T) {
	renderer := newRenderer(t, nil)
	slide := models.NewSlide(0, "# Title\n<!-- @notes: secret -->\nBody")

	rendered, err := renderer.RenderSlide(slide)
	if err != nil {
		t.Fatalf("RenderSlide() failed: %v", err)
	}
	if !strings.Contains(rendered, "Title") || !strings.Contains(rendered, "Body") {
		t.Errorf("content is missing: %s", rendered)
	}
	if strings.Contains(rendered, "secret") {
		t.Error("speaker notes must not be shown")
	}

	slide.RawContent = "changed"
	if cached, err := renderer.RenderSlide(slide); err != nil || cached != rendered {
		t.Error("the cached output should be reused")
	}

	presentation := models.NewPresentation("slides.md")
	presentation.AddSlide(slide)
	renderer.ClearCache(presentation)
	if slide.HasCache() {
		t.Error("ClearCache() should clear every slide")
	}
}

func TestRenderWithProgress(t *testing.T) {
	slide := models.NewSlide(0, "# Title")

	rendered, err := newRenderer(t, nil).RenderWithProgress(slide, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered, "2 / 4") || !strings.Contains(rendered, "━") {
		t.Errorf("progress is missing: %s", rendered)
	}

	slide.ClearCache()
	rendered, err = newRenderer(t, func(cfg *models.Config) {
		cfg.Theme.ShowProgress = false
		cfg.Theme.ShowSlideNum = false
	}).RenderWithProgress(slide, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered, "2 / 4") || strings.Contains(rendered, "━") {
		t.Errorf("progress should be hidden: %s", rendered)
	}
}

func TestRenderProgressBar(t *testing.T) {
	renderer := newRenderer(t, func(cfg *models.Config) { cfg.Presentation.Margin = 0 })

	if bar := renderer.renderProgressBar(0, 0); bar != "" {
		t.Errorf("bar without slides = %q", bar)
	}
	bar := renderer.renderProgressBar(1, 4)
	if filled, empty := strings.Count(bar, "━"), strings.Count(bar, "─"); filled != 20 || empty != 60 {
		t.Errorf("bar has %d filled and %d empty cells, want 20 and 60", filled, empty)
	}

	renderer.Resize(40, 10)
	if filled := strings.Count(renderer.renderProgressBar(1, 4), "━"); filled != 10 {
		t.Errorf("bar has %d filled cells after resizing, want 10", filled)
	}
}

func TestRenderTitleAndError(t *testing.T) {
	renderer := newRenderer(t, nil)

	if title := renderer.RenderTitle("Hello", "World"); !strings.Contains(title, "Hello") || !strings.Contains(title, "World") {
		t.Errorf("unexpected title: %s", title)
	}
	if title := renderer.RenderTitle("Hello", ""); strings.Contains(title, "World") {
		t.Errorf("unexpected subtitle: %s", title)
	}
	if text := renderer.RenderError(errors.New("boom")); !strings.Contains(text, "Error: boom") {
		t.Errorf("unexpected error text: %s", text)
	}
}
