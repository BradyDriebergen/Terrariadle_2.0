package web

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed all:build
var embeddedFiles embed.FS

func Assets() (fs.FS, error) {
	sub, err := fs.Sub(embeddedFiles, "build")
	if err != nil {
		return nil, fmt.Errorf("load build folder: %w", err)
	}
	return sub, nil
}
