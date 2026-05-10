# baixar-playlist

CLI em Go para baixar músicas de playlists do YouTube/YouTube Music em MP3.

## Uso

```bash
baixar-playlist "https://www.youtube.com/playlist?list=..." --output ./musicas
```

Flags:

- `--output, -o`: pasta de destino. Padrao: `./downloads`.
- `--quality`: qualidade do MP3 em kbps. Padrao: `192`.
- `--overwrite`: sobrescreve arquivos existentes.
- `--dry-run`: lista os itens da playlist sem baixar.

## Build

```bash
go test ./...
go build -buildvcs=false -o baixar-playlist .
```

O binario embute os executaveis de `yt-dlp` e `ffmpeg` em `internal/app/assets`.
Antes de gerar uma release real, substitua os placeholders pelos binarios corretos:

- `internal/app/assets/linux-amd64/yt-dlp`
- `internal/app/assets/linux-amd64/ffmpeg`
- `internal/app/assets/windows-amd64/yt-dlp.exe`
- `internal/app/assets/windows-amd64/ffmpeg.exe`

Voce pode baixar os assets suportados com:

```bash
bash scripts/fetch-assets.sh
```

Na primeira execucao, a CLI extrai esses arquivos para o cache do usuario e executa o `yt-dlp` apontando para o `ffmpeg` extraido.
