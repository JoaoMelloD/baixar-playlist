package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Runner interface {
	Run(ctx context.Context, name string, args []string, stdout, stderr io.Writer) error
	Output(ctx context.Context, name string, args []string) ([]byte, error)
}

type CommandRunner struct{}

func (CommandRunner) Run(ctx context.Context, name string, args []string, stdout, stderr io.Writer) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}

func (CommandRunner) Output(ctx context.Context, name string, args []string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("%w: %s", err, msg)
		}
		return nil, err
	}
	return out, nil
}

type YTDLP struct {
	Path     string
	FFmpeg   string
	Runner   Runner
	Stdout   io.Writer
	Stderr   io.Writer
	Platform string
}

type Entry struct {
	Index int
	Title string
	URL   string
	ID    string
}

type playlistJSON struct {
	Entries []entryJSON `json:"entries"`
}

type entryJSON struct {
	Index      int    `json:"playlist_index"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	WebpageURL string `json:"webpage_url"`
	ID         string `json:"id"`
}

type DownloadResult int

const (
	Downloaded DownloadResult = iota
	Skipped
	Failed
)

func (y YTDLP) List(ctx context.Context, playlistURL string) ([]Entry, error) {
	args := []string{
		"--dump-single-json",
		"--flat-playlist",
		"--no-warnings",
		playlistURL,
	}
	out, err := y.Runner.Output(ctx, y.Path, args)
	if err != nil {
		return nil, err
	}

	var payload playlistJSON
	if err := json.Unmarshal(out, &payload); err != nil {
		return nil, fmt.Errorf("resposta JSON invalida do yt-dlp: %w", err)
	}
	if len(payload.Entries) == 0 {
		return nil, errors.New("playlist sem itens")
	}

	entries := make([]Entry, 0, len(payload.Entries))
	for _, item := range payload.Entries {
		entryURL := chooseEntryURL(item)
		if entryURL == "" {
			continue
		}
		title := item.Title
		if title == "" {
			title = item.ID
		}
		entries = append(entries, Entry{
			Index: item.Index,
			Title: title,
			URL:   entryURL,
			ID:    item.ID,
		})
	}
	if len(entries) == 0 {
		return nil, errors.New("nenhum item valido encontrado na playlist")
	}
	return entries, nil
}

func (y YTDLP) Download(ctx context.Context, cfg Config, entry Entry) DownloadResult {
	fmt.Fprintf(y.Stdout, "Baixando: %s\n", entry.Title)
	args := y.downloadArgs(cfg, entry.URL)
	err := y.Runner.Run(ctx, y.Path, args, y.Stdout, y.Stderr)
	if err == nil {
		return Downloaded
	}
	if errors.Is(err, os.ErrExist) {
		return Skipped
	}
	fmt.Fprintf(y.Stderr, "erro ao baixar %q: %v\n", entry.Title, err)
	return Failed
}

func (y YTDLP) downloadArgs(cfg Config, entryURL string) []string {
	args := []string{
		"--no-playlist",
		"--extract-audio",
		"--audio-format", "mp3",
		"--audio-quality", cfg.Quality + "K",
		"--ffmpeg-location", filepath.Dir(y.FFmpeg),
		"--embed-metadata",
		"--newline",
		"--paths", cfg.Output,
		"--output", "%(title).200B [%(id)s].%(ext)s",
	}
	if cfg.Overwrite {
		args = append(args, "--force-overwrites")
	} else {
		args = append(args, "--no-overwrites")
	}
	args = append(args, entryURL)
	return args
}

func chooseEntryURL(item entryJSON) string {
	switch {
	case item.WebpageURL != "":
		return item.WebpageURL
	case strings.HasPrefix(item.URL, "http://"), strings.HasPrefix(item.URL, "https://"):
		return item.URL
	case item.ID != "":
		return "https://www.youtube.com/watch?v=" + item.ID
	case item.URL != "":
		return "https://www.youtube.com/watch?v=" + item.URL
	default:
		return ""
	}
}
