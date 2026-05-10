package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	var stderr bytes.Buffer
	cfg, err := ParseArgs([]string{"https://youtube.com/playlist?list=abc", "-o", "musicas", "--quality", "256", "--overwrite", "--dry-run"}, &stderr)
	if err != nil {
		t.Fatalf("ParseArgs returned error: %v", err)
	}
	if cfg.URL != "https://youtube.com/playlist?list=abc" {
		t.Fatalf("URL = %q", cfg.URL)
	}
	if cfg.Output != "musicas" {
		t.Fatalf("Output = %q", cfg.Output)
	}
	if cfg.Quality != "256" {
		t.Fatalf("Quality = %q", cfg.Quality)
	}
	if !cfg.Overwrite {
		t.Fatal("Overwrite = false")
	}
	if !cfg.DryRun {
		t.Fatal("DryRun = false")
	}
}

func TestParseArgsRequiresSingleURL(t *testing.T) {
	var stderr bytes.Buffer
	_, err := ParseArgs(nil, &stderr)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "exatamente uma URL") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestYTDLPListParsesFlatPlaylist(t *testing.T) {
	payload := playlistJSON{Entries: []entryJSON{
		{Index: 1, Title: "Song A", ID: "abc"},
		{Index: 2, Title: "Song B", WebpageURL: "https://youtu.be/def", ID: "def"},
	}}
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{output: data}
	client := YTDLP{Path: "/tmp/yt-dlp", Runner: runner}

	entries, err := client.List(context.Background(), "playlist-url")
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}

	want := []Entry{
		{Index: 1, Title: "Song A", URL: "https://www.youtube.com/watch?v=abc", ID: "abc"},
		{Index: 2, Title: "Song B", URL: "https://youtu.be/def", ID: "def"},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %#v, want %#v", entries, want)
	}
	if !reflect.DeepEqual(runner.outputArgs, []string{"--dump-single-json", "--flat-playlist", "--no-warnings", "playlist-url"}) {
		t.Fatalf("args = %#v", runner.outputArgs)
	}
}

func TestDownloadArgs(t *testing.T) {
	client := YTDLP{FFmpeg: filepath.Join("cache", "ffmpeg")}
	cfg := Config{Output: "musicas", Quality: "192"}

	args := client.downloadArgs(cfg, "https://youtu.be/abc")
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--extract-audio",
		"--audio-format mp3",
		"--audio-quality 192K",
		"--embed-metadata",
		"--paths musicas",
		"--no-overwrites",
		"https://youtu.be/abc",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("args %q missing %q", joined, want)
		}
	}
}

func TestRunWithDryRunCreatesOutputAndListsEntries(t *testing.T) {
	tmp := t.TempDir()
	outDir := filepath.Join(tmp, "musicas")
	payload := playlistJSON{Entries: []entryJSON{{Index: 1, Title: "Song A", ID: "abc"}}}
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{output: data}
	tools := fakeTools{toolset: Toolset{YTDLPPath: "/bin/yt-dlp", FFmpegPath: "/bin/ffmpeg"}}
	var stdout, stderr bytes.Buffer

	code := RunWith(context.Background(), Config{URL: "playlist", Output: outDir, Quality: "192", DryRun: true}, &stdout, &stderr, tools, runner)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %s", code, stderr.String())
	}
	if _, err := os.Stat(outDir); err != nil {
		t.Fatalf("output dir not created: %v", err)
	}
	if !strings.Contains(stdout.String(), "Song A") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if len(runner.runArgs) != 0 {
		t.Fatalf("download should not run in dry-run")
	}
}

func TestRunWithContinuesAndReturnsErrorOnPartialFailure(t *testing.T) {
	tmp := t.TempDir()
	payload := playlistJSON{Entries: []entryJSON{
		{Index: 1, Title: "Song A", ID: "abc"},
		{Index: 2, Title: "Song B", ID: "def"},
	}}
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{output: data, runErrs: []error{errors.New("failed"), nil}}
	tools := fakeTools{toolset: Toolset{YTDLPPath: "/bin/yt-dlp", FFmpegPath: "/bin/ffmpeg"}}
	var stdout, stderr bytes.Buffer

	code := RunWith(context.Background(), Config{URL: "playlist", Output: tmp, Quality: "192"}, &stdout, &stderr, tools, runner)
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if len(runner.runArgs) != 2 {
		t.Fatalf("run count = %d, want 2", len(runner.runArgs))
	}
	if !strings.Contains(stdout.String(), "Resumo: 1 baixadas, 0 ignoradas, 1 com erro") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

type fakeTools struct {
	toolset Toolset
	err     error
}

func (f fakeTools) Prepare(context.Context) (Toolset, error) {
	return f.toolset, f.err
}

type fakeRunner struct {
	output     []byte
	outputErr  error
	outputArgs []string
	runErrs    []error
	runArgs    [][]string
}

func (f *fakeRunner) Output(_ context.Context, _ string, args []string) ([]byte, error) {
	f.outputArgs = append([]string(nil), args...)
	return f.output, f.outputErr
}

func (f *fakeRunner) Run(_ context.Context, _ string, args []string, _, _ io.Writer) error {
	f.runArgs = append(f.runArgs, append([]string(nil), args...))
	if len(f.runErrs) == 0 {
		return nil
	}
	err := f.runErrs[0]
	f.runErrs = f.runErrs[1:]
	return err
}
