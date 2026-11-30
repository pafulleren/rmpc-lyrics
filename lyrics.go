// rmpc sets these but handy for testing
//	HAS_LRC   dies if not set
//	PID       rmpc process to send remote commands to
//	LRC_FILE  path of the song's .lrc file; the output is written beside it
//	ARTIST    required
//	TITLE     required
//	ALBUM     optional
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/duxlabs-dev/dux-go/lyrics"
)

const (
	userAgent     = "dankgo-lyrics-example (+https://github.com/AvengeMedia/dankgo)"
	lookupTimeout = 15 * time.Second
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if os.Getenv("HAS_LRC") == "true" {
		return nil
	}

	var (
		pid     = os.Getenv("PID")
		lrcFile = os.Getenv("LRC_FILE")
		artist  = os.Getenv("ARTIST")
		title   = os.Getenv("TITLE")
		album   = os.Getenv("ALBUM")
	)
	if artist == "" || title == "" {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), lookupTimeout)
	defer cancel()

	client := lyrics.New(lyrics.Options{UserAgent: userAgent})
	result, err := client.Lookup(ctx, lyrics.Request{Artist: artist, Title: title, Album: album})
	if err != nil {
		notify(pid, "Lyrics download failed", "error")
		return fmt.Errorf("lyrics lookup: %w", err)
	}
	if !result.Found {
		notify(pid, "Lyrics not found.", "warn")
		return nil
	}
	if len(result.Synced) == 0 && !result.Instrumental {
		notify(pid, "No synced lyrics.", "")
		return nil
	}

	// These things aren't present sometimes and AsLyricsfile needs them.
	if result.Artist == "" {
		result.Artist = artist
	}
	if result.Title == "" {
		result.Title = title
	}
	if result.Album == "" {
		result.Album = album
	}

	data, err := result.AsLyricsfile()
	if err != nil {
		return fmt.Errorf("encode lyricsfile (title=%q artist=%q album=%q): %w",
			result.Title, result.Artist, result.Album, err)
	}

	outPath := strings.TrimSuffix(lrcFile, filepath.Ext(lrcFile)) + ".lyricsfile.yaml"
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return err
	}

	rmpc(pid, "indexlrc", "--path", outPath)
	notify(pid, "Lyrics downloaded.", "info")
	return nil
}

// it's on thr tin
func notify(pid, msg, level string) {
	args := []string{"status", msg}
	if level != "" {
		args = append(args, "--level", level)
	}
	rmpc(pid, args...)
}

// let it explode
func rmpc(pid string, args ...string) {
	_ = exec.Command("rmpc", append([]string{"remote", "--pid", pid}, args...)...).Run()
}
