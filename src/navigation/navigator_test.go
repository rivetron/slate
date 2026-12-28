package navigation

import (
	"testing"

	"github.com/rivetron/slate/src/models"
)

func newNavigator(slides int) *Navigator {
	presentation := models.NewPresentation("slides.md")
	for i := range slides {
		presentation.AddSlide(models.NewSlide(i, "# Slide"))
	}
	return New(presentation)
}

func TestMovement(t *testing.T) {
	n := newNavigator(5)

	steps := []struct {
		name  string
		move  func() bool
		moved bool
		index int
	}{
		{"previous at start", n.Previous, false, 0},
		{"first at start", n.First, false, 0},
		{"next", n.Next, true, 1},
		{"last", n.Last, true, 4},
		{"last at end", n.Last, false, 4},
		{"next at end", n.Next, false, 4},
		{"previous", n.Previous, true, 3},
		{"first", n.First, true, 0},
		{"jump forward", func() bool { return n.JumpForward(3) }, true, 3},
		{"jump past the end", func() bool { return n.JumpForward(3) }, false, 3},
		{"jump backward", func() bool { return n.JumpBackward(2) }, true, 1},
		{"jump before the start", func() bool { return n.JumpBackward(2) }, false, 1},
		{"back", n.Back, true, 3},
		{"back again", n.Back, true, 0},
	}
	for _, step := range steps {
		if moved := step.move(); moved != step.moved || n.CurrentIndex() != step.index {
			t.Fatalf("%s: moved=%v index=%d, want moved=%v index=%d", step.name, moved, n.CurrentIndex(), step.moved, step.index)
		}
	}
}

func TestGoTo(t *testing.T) {
	n := newNavigator(3)

	if err := n.GoToSlideNumber(3); err != nil || n.CurrentIndex() != 2 {
		t.Errorf("GoToSlideNumber(3): index=%d err=%v", n.CurrentIndex(), err)
	}
	if err := n.GoTo(2); err != nil || n.HistorySize() != 1 {
		t.Errorf("staying on a slide should not add history: size=%d err=%v", n.HistorySize(), err)
	}
	for _, index := range []int{-1, 3} {
		if err := n.GoTo(index); err == nil || n.CanNavigate(index) {
			t.Errorf("index %d should be out of bounds", index)
		}
	}
	if !n.CanNavigate(0) {
		t.Error("index 0 should be reachable")
	}
}

func TestHistory(t *testing.T) {
	n := newNavigator(2)
	if n.Back() {
		t.Error("Back() without history should do nothing")
	}

	for range 60 {
		n.Next()
		n.Previous()
	}
	if n.HistorySize() != n.maxHistory {
		t.Errorf("history size = %d, want it limited to %d", n.HistorySize(), n.maxHistory)
	}

	n.Next()
	n.Reset()
	if n.CurrentIndex() != 0 || n.HistorySize() != 0 {
		t.Error("Reset() should return to the first slide and clear the history")
	}
}

func TestPosition(t *testing.T) {
	n := newNavigator(4)
	if !n.IsFirst() || n.IsLast() || !n.HasNext() || n.HasPrevious() {
		t.Error("unexpected state on the first slide")
	}
	if n.ProgressText() != "1/4" || n.Progress() != 0.25 {
		t.Errorf("progress = %s, %v", n.ProgressText(), n.Progress())
	}

	n.Last()
	if n.IsFirst() || !n.IsLast() || n.HasNext() || !n.HasPrevious() {
		t.Error("unexpected state on the last slide")
	}
	if slide, err := n.CurrentSlide(); err != nil || slide.Index != 3 {
		t.Errorf("CurrentSlide() = %+v, %v", slide, err)
	}
	if slide, err := n.GetSlideAt(1); err != nil || slide.Index != 1 {
		t.Errorf("GetSlideAt(1) = %+v, %v", slide, err)
	}

	if progress := newNavigator(0).Progress(); progress != 0 {
		t.Errorf("progress without slides = %v, want 0", progress)
	}
}
