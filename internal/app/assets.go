package app

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

//go:embed assets/*
var assetFS embed.FS

type Toolset struct {
	YTDLPPath  string
	FFmpegPath string
}

type ToolProvider interface {
	Prepare(context.Context) (Toolset, error)
}

type BundledToolProvider struct{}

func (BundledToolProvider) Prepare(context.Context) (Toolset, error) {
	platform, err := currentPlatform()
	if err != nil {
		return Toolset{}, err
	}

	cacheRoot, err := os.UserCacheDir()
	if err != nil {
		return Toolset{}, fmt.Errorf("nao foi possivel resolver o cache do usuario: %w", err)
	}

	targetDir := filepath.Join(cacheRoot, "baixar-playlist", "tools", platform)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return Toolset{}, fmt.Errorf("nao foi possivel criar cache de ferramentas: %w", err)
	}

	ytdlpName := "yt-dlp"
	ffmpegName := "ffmpeg"
	if runtime.GOOS == "windows" {
		ytdlpName += ".exe"
		ffmpegName += ".exe"
	}

	ytdlpPath, err := extractAsset(platform, ytdlpName, targetDir)
	if err != nil {
		return Toolset{}, err
	}
	ffmpegPath, err := extractAsset(platform, ffmpegName, targetDir)
	if err != nil {
		return Toolset{}, err
	}

	return Toolset{YTDLPPath: ytdlpPath, FFmpegPath: ffmpegPath}, nil
}

func currentPlatform() (string, error) {
	switch runtime.GOOS + "-" + runtime.GOARCH {
	case "linux-amd64":
		return "linux-amd64", nil
	case "windows-amd64":
		return "windows-amd64", nil
	default:
		return "", fmt.Errorf("plataforma nao suportada: %s-%s", runtime.GOOS, runtime.GOARCH)
	}
}

func extractAsset(platform, name, targetDir string) (string, error) {
	assetPath := filepath.ToSlash(filepath.Join("assets", platform, name))
	data, err := assetFS.ReadFile(assetPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("asset ausente para %s: %s", platform, name)
		}
		return "", fmt.Errorf("nao foi possivel ler asset %s: %w", assetPath, err)
	}
	if len(data) == 0 {
		return "", fmt.Errorf("asset vazio para %s: %s", platform, name)
	}

	targetPath := filepath.Join(targetDir, name)
	needsWrite := true
	if existing, err := os.ReadFile(targetPath); err == nil {
		needsWrite = sha256Hex(existing) != sha256Hex(data)
	}
	if needsWrite {
		if err := os.WriteFile(targetPath, data, 0o755); err != nil {
			return "", fmt.Errorf("nao foi possivel extrair %s: %w", name, err)
		}
	}
	if err := os.Chmod(targetPath, 0o755); err != nil {
		return "", fmt.Errorf("nao foi possivel ajustar permissao de %s: %w", name, err)
	}
	return targetPath, nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
