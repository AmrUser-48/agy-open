package tui

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
)

func TestAltPOpensQuickActionsPalette(t *testing.T) {
	u := &UI{lineMode: true, termCols: 80, termRows: 24}
	u.handleKey(context.Background(), "ALT-P")
	if u.overlay == nil || u.overlay.kind != "quick-actions" {
		t.Fatalf("Alt+P opened %#v, want quick actions", u.overlay)
	}
	if len(u.overlay.values) < 3 || u.overlay.values[0] != "skills" || u.overlay.values[1] != "teamwork" {
		t.Fatalf("unexpected quick actions: %#v", u.overlay.values)
	}
}

func TestLineOverlayNavigationRedrawsRowsWithoutClearing(t *testing.T) {
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = writePipe
	ui := &UI{
		lineMode: true,
		termCols: 80,
		termRows: 24,
		overlay: &overlay{
			title:  "Read-only",
			items:  []string{"First", "Second"},
			kind:   "info",
			footer: "Esc close",
		},
	}
	ui.renderLineOverlay()
	ui.handleLineOverlay(context.Background(), "DOWN")
	os.Stdout = oldStdout
	if err := writePipe.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(readPipe)
	_ = readPipe.Close()
	if err != nil {
		t.Fatal(err)
	}
	text := string(output)
	if strings.Contains(text, "\x1b[2K") || strings.Contains(text, "\x1b[2J") {
		t.Fatalf("menu navigation cleared the screen or rows: %q", text)
	}
	if !strings.Contains(text, "\x1b[4A\r") {
		t.Fatalf("menu redraw did not return to the existing menu rows: %q", text)
	}
	if ui.lineOverlayRows != 4 {
		t.Fatalf("tracked overlay rows = %d, want 4", ui.lineOverlayRows)
	}
}
