package data

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rivetron/slate/src/models"
)

const slides = `---
title: Demo
author: Someone
date: 2026-01-02
---

# One

<!-- @notes: Say Hello -->
<!-- @transition: fade -->
<!-- @background: blue -->
<!-- @unknown: ignored -->

---

---

# Two
`

func write(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkSlides(t *testing.T, presentation *models.Presentation, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("parsing failed: %v", err)
	}
	if presentation.Title != "Demo" || presentation.Author != "Someone" {
		t.Errorf("front matter was not read: %+v", presentation)
	}
	if presentation.SlideCount() != 2 {
		t.Fatalf("slide count = %d, want 2 (empty slides are skipped)", presentation.SlideCount())
	}

	want := models.SlideMetadata{Notes: "say hello", Transition: "fade", Background: "blue"}
	if got := presentation.Slides[0].Metadata; got != want {
		t.Errorf("metadata = %+v, want %+v", got, want)
	}
	if presentation.Slides[1].Index != 1 || presentation.Slides[1].Content() != "# Two" {
		t.Errorf("unexpected second slide: %+v", presentation.Slides[1])
	}
}

func TestParse(t *testing.T) {
	presentation, err := New(write(t, "slides.md", slides)).Parse()
	checkSlides(t, presentation, err)

	if _, err := New("missing.md").Parse(); err == nil {
		t.Error("expected an error for a missing file")
	}
}

func TestParseFromString(t *testing.T) {
	presentation, err := ParseFromString(slides, "slides.md")
	checkSlides(t, presentation, err)
}

func TestParseWithoutValidFrontMatter(t *testing.T) {
	for name, content := range map[string]string{
		"none":    "# One\n",
		"invalid": "---\ntitle: [\n---\n# One\n",
	} {
		presentation, err := ParseFromString(content, "slides.md")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if presentation.Title != "" || presentation.IsEmpty() {
			t.Errorf("%s: unexpected presentation %+v", name, presentation)
		}
	}
}

func TestValidateFile(t *testing.T) {
	if err := ValidateFile(write(t, "Slides.MD", "# One")); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	for name, path := range map[string]string{
		"missing":          filepath.Join(t.TempDir(), "missing.md"),
		"directory":        t.TempDir(),
		"extension":        write(t, "slides.txt", "# One"),
		"parent is a file": filepath.Join(write(t, "file", ""), "slides.md"),
	} {
		if err := ValidateFile(path); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestCountSlides(t *testing.T) {
	count, err := CountSlides(write(t, "slides.md", "# One\n---\n# Two\n---\n# Three\n"))
	if err != nil || count != 3 {
		t.Errorf("CountSlides() = %d, %v, want 3", count, err)
	}

	if _, err := CountSlides("missing.md"); err == nil {
		t.Error("expected an error for a missing file")
	}
	if _, err := CountSlides(t.TempDir()); err == nil {
		t.Error("expected an error for a directory")
	}
}
