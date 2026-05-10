package main

import (
	"context"
	"os"

	"baixar-playlist/internal/app"
)

func main() {
	exitCode := app.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr)
	if exitCode != 0 {
		os.Exit(exitCode)
	}
}
