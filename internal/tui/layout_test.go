package tui

import "testing"

func TestScrollOffset(t *testing.T) {
	if scrollOffset(0, 10, 50) != 0 {
		t.Fatal("top")
	}
	maxOff := scrollOffset(49, 10, 50)
	if maxOff != 40 {
		t.Fatalf("near end, got %d want 40", maxOff)
	}
	off := scrollOffset(25, 10, 50)
	if off < 15 || off > 25 {
		t.Fatalf("center band, got %d", off)
	}
}

func TestLayoutMinSize(t *testing.T) {
	m := Model{width: 40, height: 10}
	lay := m.layout()
	if lay.ok {
		t.Fatal("should fail min size")
	}
	m.width = 80
	m.height = 24
	lay = m.layout()
	if !lay.ok {
		t.Fatal("should pass min size")
	}
	if lay.contentH <= 0 {
		t.Fatal("content height")
	}
}
