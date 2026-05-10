package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	defaultOutput  = "downloads"
	defaultQuality = "192"
)

type Config struct {
	URL       string
	Output    string
	Quality   string
	Overwrite bool
	DryRun    bool
}

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	cfg, err := ParseArgs(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintf(stderr, "erro: %v\n", err)
		return 2
	}

	return RunWith(ctx, cfg, stdout, stderr, BundledToolProvider{}, CommandRunner{})
}

func RunWith(ctx context.Context, cfg Config, stdout, stderr io.Writer, tools ToolProvider, runner Runner) int {
	if err := validateConfig(cfg); err != nil {
		fmt.Fprintf(stderr, "erro: %v\n", err)
		return 2
	}

	if err := os.MkdirAll(cfg.Output, 0o755); err != nil {
		fmt.Fprintf(stderr, "erro: nao foi possivel criar a pasta de saida: %v\n", err)
		return 1
	}

	toolset, err := tools.Prepare(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "erro: %v\n", err)
		return 1
	}

	client := YTDLP{
		Path:     toolset.YTDLPPath,
		FFmpeg:   toolset.FFmpegPath,
		Runner:   runner,
		Stdout:   stdout,
		Stderr:   stderr,
		Platform: runtime.GOOS + "-" + runtime.GOARCH,
	}

	entries, err := client.List(ctx, cfg.URL)
	if err != nil {
		fmt.Fprintf(stderr, "erro: nao foi possivel listar a playlist: %v\n", err)
		return 1
	}

	if cfg.DryRun {
		printEntries(stdout, entries)
		return 0
	}

	summary := Summary{}
	for _, entry := range entries {
		result := client.Download(ctx, cfg, entry)
		switch result {
		case Downloaded:
			summary.Downloaded++
		case Skipped:
			summary.Skipped++
		case Failed:
			summary.Failed++
		}
	}

	fmt.Fprintf(stdout, "\nResumo: %d baixadas, %d ignoradas, %d com erro\n", summary.Downloaded, summary.Skipped, summary.Failed)
	if summary.Failed > 0 {
		return 1
	}
	return 0
}

func ParseArgs(args []string, stderr io.Writer) (Config, error) {
	cfg := Config{}
	fs := newFlagSet(&cfg, stderr)

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	positionals := fs.Args()
	if len(positionals) != 1 {
		var err error
		args, positionals, err = splitInterspersedArgs(args)
		if err != nil {
			return Config{}, err
		}
		cfg = Config{}
		fs = newFlagSet(&cfg, stderr)
		if err := fs.Parse(args); err != nil {
			return Config{}, err
		}
	}
	if len(positionals) != 1 {
		fs.Usage()
		return Config{}, errors.New("informe exatamente uma URL de playlist")
	}
	cfg.URL = positionals[0]
	return cfg, nil
}

func newFlagSet(cfg *Config, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("baixar-playlist", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&cfg.Output, "output", defaultOutput, "pasta de destino")
	fs.StringVar(&cfg.Output, "o", defaultOutput, "pasta de destino")
	fs.StringVar(&cfg.Quality, "quality", defaultQuality, "qualidade do MP3 em kbps")
	fs.BoolVar(&cfg.Overwrite, "overwrite", false, "sobrescreve arquivos existentes")
	fs.BoolVar(&cfg.DryRun, "dry-run", false, "lista itens sem baixar")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Uso: baixar-playlist <playlist-url> [--output ./musicas] [--quality 192] [--overwrite] [--dry-run]")
		fs.PrintDefaults()
	}
	return fs
}

func splitInterspersedArgs(args []string) ([]string, []string, error) {
	knownValueFlags := map[string]bool{
		"--output":  true,
		"-o":        true,
		"--quality": true,
	}
	knownBoolFlags := map[string]bool{
		"--overwrite": true,
		"--dry-run":   true,
	}

	flags := make([]string, 0, len(args))
	positionals := make([]string, 0, 1)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "--output=") || strings.HasPrefix(arg, "--quality=") {
			flags = append(flags, arg)
			continue
		}
		if knownValueFlags[arg] {
			if i+1 >= len(args) {
				return nil, nil, fmt.Errorf("flag precisa de valor: %s", arg)
			}
			flags = append(flags, arg, args[i+1])
			i++
			continue
		}
		if knownBoolFlags[arg] {
			flags = append(flags, arg)
			continue
		}
		if strings.HasPrefix(arg, "-") {
			return nil, nil, fmt.Errorf("flag desconhecida: %s", arg)
		}
		positionals = append(positionals, arg)
	}
	return flags, positionals, nil
}

func validateConfig(cfg Config) error {
	if strings.TrimSpace(cfg.URL) == "" {
		return errors.New("URL da playlist e obrigatoria")
	}
	if strings.TrimSpace(cfg.Output) == "" {
		return errors.New("pasta de saida e obrigatoria")
	}
	if strings.TrimSpace(cfg.Quality) == "" {
		return errors.New("qualidade e obrigatoria")
	}
	quality, err := strconv.Atoi(cfg.Quality)
	if err != nil || quality <= 0 {
		return errors.New("quality deve ser um numero positivo em kbps, exemplo: 192")
	}
	if !filepath.IsLocal(cfg.Output) && !filepath.IsAbs(cfg.Output) {
		return errors.New("pasta de saida invalida")
	}
	return nil
}

func printEntries(w io.Writer, entries []Entry) {
	for _, entry := range entries {
		if entry.Index > 0 {
			fmt.Fprintf(w, "%d\t%s\t%s\n", entry.Index, entry.Title, entry.URL)
			continue
		}
		fmt.Fprintf(w, "%s\t%s\n", entry.Title, entry.URL)
	}
	fmt.Fprintf(w, "\nTotal: %d itens\n", len(entries))
}

type Summary struct {
	Downloaded int
	Skipped    int
	Failed     int
}
