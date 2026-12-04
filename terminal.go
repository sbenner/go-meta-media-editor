package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type browser struct {
	app            *tview.Application
	list           *tview.Table
	header, footer *tview.TextView
	layout         *tview.Flex
	dir            string
	entries        []os.DirEntry
	scan           chan struct{}
}

func terminalBrowser(dir string) error {
	b := &browser{app: tview.NewApplication(), list: tview.NewTable().SetFixed(1, 0).SetSelectable(true, false),
		header: tview.NewTextView(), footer: tview.NewTextView()}
	b.header.SetTextColor(tcell.ColorAqua)
	b.list.SetBorder(true).SetBorderColor(tcell.ColorTeal)
	b.list.SetSelectedStyle(tcell.StyleDefault.Background(tcell.ColorTeal).Foreground(tcell.ColorWhite))
	b.layout = tview.NewFlex().SetDirection(tview.FlexRow).AddItem(b.header, 1, 0, false).AddItem(b.list, 0, 1, true).AddItem(b.footer, 2, 0, false)
	if err := b.openDir(dir, ""); err != nil {
		return err
	}
	return b.app.SetRoot(b.layout, true).SetFocus(b.list).EnableMouse(true).EnablePaste(true).Run()
}

func (b *browser) openDir(dir, focus string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if b.scan != nil {
		close(b.scan)
	}
	b.scan = make(chan struct{})
	b.dir = dir
	b.entries = nil
	b.list.Clear()
	for col, label := range []string{"File", "Size", "Title", "Author"} {
		b.list.SetCell(0, col, tview.NewTableCell(label).SetSelectable(false).SetTextColor(tcell.ColorAqua))
	}
	selected := 1
	for _, folders := range []bool{true, false} {
		for _, entry := range entries {
			if entry.IsDir() != folders || (!folders && !(entry.Type().IsRegular() && supported(entry.Name()))) {
				continue
			}
			kind := strings.ToUpper(strings.TrimPrefix(filepath.Ext(entry.Name()), "."))
			if folders {
				kind = "DIR"
			}
			b.entries = append(b.entries, entry)
			detail := ""
			if !folders {
				detail = "Loading…"
			}
			row := len(b.entries)
			for col, value := range []string{fmt.Sprintf("%-5s  %s", kind, tview.Escape(entry.Name())), "", detail, ""} {
				b.list.SetCell(row, col, tview.NewTableCell(value).SetMaxWidth([]int{34, 10, 24, 20}[col]).SetExpansion(1))
			}
			if entry.Name() == focus {
				selected = row
			}
		}
	}
	b.list.Select(selected, 0).SetOffset(0, 0)
	go b.loadMetadata(dir, b.entries, b.scan)
	b.showBrowser()
	return nil
}

func formatSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	value := float64(bytes)
	for _, unit := range []string{"KiB", "MiB", "GiB", "TiB", "PiB", "EiB"} {
		value /= 1024
		if value < 1024 {
			return fmt.Sprintf("%.1f %s", value, unit)
		}
	}
	return fmt.Sprintf("%d B", bytes)
}

func (b *browser) loadMetadata(dir string, entries []os.DirEntry, scan chan struct{}) {
	for i, entry := range entries {
		if entry.IsDir() {
			continue
		}
		select {
		case <-scan:
			return
		default:
		}
		size := "—"
		if info, err := entry.Info(); err == nil {
			size = formatSize(info.Size())
		}
		tags, err := probe(filepath.Join(dir, entry.Name()))
		title, author := "Metadata unavailable", ""
		if err == nil {
			field := func(value string) string {
				value = strings.Join(strings.Fields(value), " ")
				if value == "" {
					return "—"
				}
				return tview.Escape(value)
			}
			artist := tags["artist"]
			if artist == "" {
				artist = tags["author"]
			}
			title, author = field(tags["title"]), field(artist)
		}
		b.app.QueueUpdateDraw(func() {
			if b.scan == scan {
				b.list.GetCell(i+1, 1).SetText(size)
				b.list.GetCell(i+1, 2).SetText(title)
				b.list.GetCell(i+1, 3).SetText(author)
			}
		})
	}
}

func (b *browser) showBrowser() {
	b.header.SetText(" Media browser   " + b.dir)
	b.list.SetTitle(fmt.Sprintf(" Files and folders [%d] ", len(b.entries)))
	b.footer.SetText(" ↑/↓ or j/k  Move    Enter/→/>  Open    ←/</Backspace/Esc  Parent    q  Quit")
	if filepath.Dir(b.dir) == b.dir {
		b.footer.SetText(" ↑/↓ or j/k  Move    Enter/→/>  Open    Esc/q  Quit")
	}
	b.list.SetSelectedFunc(func(row, _ int) {
		if row < 1 || row > len(b.entries) {
			return
		}
		entry := b.entries[row-1]
		path := filepath.Join(b.dir, entry.Name())
		var err error
		if entry.IsDir() {
			err = b.openDir(path, "")
		} else {
			err = b.openEditor(path)
		}
		if err != nil {
			b.footer.SetText(err.Error())
		}
	})
	b.list.SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
		switch {
		case e.Rune() == 'q' || (e.Key() == tcell.KeyEscape && filepath.Dir(b.dir) == b.dir):
			b.app.Stop()
		case e.Key() == tcell.KeyRight || e.Rune() == '>':
			return tcell.NewEventKey(tcell.KeyEnter, 0, 0)
		case e.Key() == tcell.KeyEscape || e.Rune() == '<' || e.Key() == tcell.KeyLeft || e.Key() == tcell.KeyBackspace || e.Key() == tcell.KeyBackspace2:
			if err := b.openDir(filepath.Dir(b.dir), filepath.Base(b.dir)); err != nil {
				b.footer.SetText(err.Error())
			}
		case e.Rune() == 'j':
			return tcell.NewEventKey(tcell.KeyDown, 0, 0)
		case e.Rune() == 'k':
			return tcell.NewEventKey(tcell.KeyUp, 0, 0)
		default:
			return e
		}
		return nil
	})
	b.app.SetRoot(b.layout, true).SetFocus(b.list)
}

// Only the embedded dialog receives input while the browser is visible behind it.
type metadataDialog struct {
	*tview.Flex
	background tview.Primitive
}

func (d *metadataDialog) Draw(screen tcell.Screen) {
	width, height := screen.Size()
	d.background.SetRect(0, 0, width, height)
	d.background.Draw(screen)
	w, h := min(width, 72), min(height, len(fields)+16)
	d.Flex.SetRect((width-w)/2, (height-h)/2, w, h)
	d.Flex.Draw(screen)
}

func (b *browser) openEditor(path string) error {
	tags, err := probe(path)
	if err != nil {
		return err
	}
	form := tview.NewForm()
	form.SetItemPadding(1)
	changes := map[string]string{}
	for _, f := range fields {
		form.AddInputField(f.label, tags[f.key], 0, nil, func(value string) {
			if value == tags[f.key] {
				delete(changes, f.key)
			} else {
				changes[f.key] = value
			}
		})
	}
	help := tview.NewTextView().SetText(" Tab / Shift+Tab  Move    Enter  Activate    Esc  Quit editor")
	form.AddButton("Save", func() {
		if len(changes) == 0 {
			b.showBrowser()
			return
		}
		if err := save(path, changes); err != nil {
			help.SetText(err.Error())
			return
		}
		if err := b.openDir(b.dir, filepath.Base(path)); err != nil {
			b.showBrowser()
			b.footer.SetText(err.Error())
		}
	}).AddButton("Quit", b.showBrowser).SetCancelFunc(b.showBrowser)

	layout := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(form, 0, 1, true).AddItem(help, 2, 0, false)
	layout.SetBorder(true).SetTitle(" Metadata · " + tview.Escape(filepath.Base(path)) + " ").SetBorderColor(tcell.ColorTeal)
	b.app.SetRoot(&metadataDialog{Flex: layout, background: b.layout}, true).SetFocus(form)
	return nil
}
