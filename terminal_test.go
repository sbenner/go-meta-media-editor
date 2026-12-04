package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestBrowseAndEdit(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(err)
		}
	}
	dir := t.TempDir()
	sub := filepath.Join(dir, "music")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sub, "track.mp3")
	if err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=duration=0.1", path).Run(); err != nil {
		t.Fatal(err)
	}
	b := &browser{app: tview.NewApplication(), list: tview.NewTable().SetFixed(1, 0).SetSelectable(true, false), header: tview.NewTextView(), footer: tview.NewTextView(), layout: tview.NewFlex()}
	if err := b.openDir(dir, ""); err != nil {
		t.Fatal(err)
	}
	press := func(key tcell.Key, r rune) {
		b.app.GetFocus().InputHandler()(tcell.NewEventKey(key, r, 0), func(p tview.Primitive) { b.app.SetFocus(p) })
	}
	press(tcell.KeyEnter, 0)
	if b.dir != sub {
		t.Fatal("directory selection failed")
	}
	press(tcell.KeyEnter, 0)
	press(tcell.KeyTab, 0)
	for _, r := range "Test Artist" {
		press(tcell.KeyRune, r)
	}
	for i := 1; i < len(fields); i++ {
		press(tcell.KeyTab, 0)
	}
	press(tcell.KeyEnter, 0)
	tags, err := probe(path)
	if err != nil || tags["artist"] != "Test Artist" {
		t.Fatalf("saved tags %v, error %v", tags, err)
	}
	press(tcell.KeyLeft, 0)
	if b.dir != dir {
		t.Fatal("parent navigation failed")
	}
}
