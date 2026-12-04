# go-mus-files-editor

Browse folders and edit metadata in MP3 and MP4 files from the terminal. The browser lists filenames immediately and fills in the Size, Title, and Author columns as it reads each file.

## Run

Install Go 1.26 or newer and FFmpeg. Both `ffmpeg` and `ffprobe` must be on your `PATH`. From the project directory, start the browser in your music folder with:

```sh
go run . "$HOME/Music"
```

Use `go run .` to browse the current directory. To build a standalone executable, run `go build -o go-mus-files-editor .` and launch it with `./go-mus-files-editor [folder]`. The executable also requires FFmpeg at runtime.

## Browse and edit

| Browser action | Keys |
| --- | --- |
| Move selection | ↑ / ↓ or k / j |
| Open a folder or edit a file | Enter, →, or `>` |
| Go to the parent folder | ←, Backspace, or `<` |
| Go to the parent folder, then quit when at the filesystem root | Esc |
| Quit from any folder | q |

Opening a file brings up a dialog for its title, artist/author, album title, album artist, composer, genre, date, track, and comment. Use Tab and Shift+Tab to move between fields and buttons. Clear a field to remove its tag.

Choose **Save** to apply your edits and return to the selected file. FFmpeg copies the media streams into a temporary file in the same folder, then the editor replaces the original. Choose **Quit** or press **Esc** to discard edits and return to the browser.

When standard input or output is redirected, the editor uses numbered text prompts. Enter a number to select a folder, file, or field, then follow the prompts to save or go back.
