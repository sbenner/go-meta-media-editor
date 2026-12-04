package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/term"
)

var fields = []struct{ label, key string }{
	{"Title", "title"}, {"Artist / author", "artist"}, {"Album title", "album"}, {"Album artist", "album_artist"}, {"Composer", "composer"}, {"Genre", "genre"}, {"Date", "date"}, {"Track", "track"}, {"Comment", "comment"},
}

func supported(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".mp3" || ext == ".mp4"
}

func prompt(input *bufio.Scanner, message string) (string, bool) {
	fmt.Print(message)
	if !input.Scan() {
		return "", false
	}
	return strings.TrimSpace(input.Text()), true
}

func probe(path string) (map[string]string, error) {
	data, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "format_tags", "-of", "json", path).Output()
	if err != nil {
		return nil, commandError(err)
	}
	var info struct {
		Format struct{ Tags map[string]string }
	}
	if err = json.Unmarshal(data, &info); err != nil {
		return nil, err
	}
	tags := map[string]string{}
	for k, v := range info.Format.Tags {
		tags[strings.ToLower(k)] = v
	}
	return tags, nil
}

func commandError(err error) error {
	if e, ok := err.(*exec.ExitError); ok && len(e.Stderr) > 0 {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(e.Stderr)))
	}
	return err
}

func save(path string, changes map[string]string) error {
	original, err := os.Stat(path)
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".metadata-*"+strings.ToLower(filepath.Ext(path)))
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if err = temp.Close(); err != nil {
		return err
	}
	args := []string{"-nostdin", "-v", "error", "-y", "-i", path, "-map", "0", "-c", "copy", "-map_metadata", "0"}
	for _, f := range fields {
		if value, ok := changes[f.key]; ok {
			args = append(args, "-metadata", f.key+"="+value)
		}
	}
	if _, err = exec.Command("ffmpeg", append(args, temp.Name())...).Output(); err != nil {
		return commandError(err)
	}
	if err = os.Chmod(temp.Name(), original.Mode().Perm()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

func edit(input *bufio.Scanner, path string) error {
	tags, err := probe(path)
	if err != nil {
		return err
	}
	changes := map[string]string{}
	for {
		fmt.Printf("\n%s\n", filepath.Base(path))
		for i, f := range fields {
			value := tags[f.key]
			if v, ok := changes[f.key]; ok {
				value = v
			}
			fmt.Printf("%d. %s: %q\n", i+1, f.label, value)
		}
		choice, ok := prompt(input, "Field number, s to save, or b to discard and go back > ")
		if !ok || choice == "b" {
			return nil
		}
		if choice == "s" {
			if len(changes) == 0 {
				return nil
			}
			if err := save(path, changes); err != nil {
				return err
			}
			fmt.Println("Saved.")
			return nil
		}
		n, err := strconv.Atoi(choice)
		if err != nil || n < 1 || n > len(fields) {
			fmt.Println("Choose a listed field.")
			continue
		}
		value, ok := prompt(input, "New "+fields[n-1].label+" (blank clears it) > ")
		if !ok {
			return nil
		}
		key := fields[n-1].key
		if value == tags[key] {
			delete(changes, key)
		} else {
			changes[key] = value
		}
	}
}

func browse(input *bufio.Scanner, dir string) error {
	for {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		fmt.Printf("\nFolder %q\n", dir)
		var choices []os.DirEntry
		for _, entry := range entries {
			if entry.IsDir() || (entry.Type().IsRegular() && supported(entry.Name())) {
				choices = append(choices, entry)
				suffix := ""
				if entry.IsDir() {
					suffix = "/"
				}
				fmt.Printf("%d. %q%s\n", len(choices), entry.Name(), suffix)
			}
		}
		choice, ok := prompt(input, "Select a number, .. for parent, or q to quit > ")
		if !ok || choice == "q" {
			return input.Err()
		}
		if choice == ".." {
			dir = filepath.Dir(dir)
			continue
		}
		n, err := strconv.Atoi(choice)
		if err != nil || n < 1 || n > len(choices) {
			fmt.Println("Choose a listed entry.")
			continue
		}
		entry := choices[n-1]
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			dir = path
			continue
		}
		if err := edit(input, path); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func run() error {
	if len(os.Args) > 2 {
		return fmt.Errorf("usage: %s [folder]", filepath.Base(os.Args[0]))
	}
	dir := "."
	if len(os.Args) == 2 {
		dir = os.Args[1]
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("install FFmpeg and add %s to PATH", tool)
		}
	}
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		return terminalBrowser(dir)
	}
	return browse(bufio.NewScanner(os.Stdin), dir)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
