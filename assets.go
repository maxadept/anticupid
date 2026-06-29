package main

import (
	"embed"
	"os"
)

//go:embed fonts/* data/*.json data/levels/*.json
var assetsFS embed.FS

func readAsset(path string) ([]byte, error) {
	data, err := assetsFS.ReadFile(path)
	if err == nil {
		return data, nil
	}
	return os.ReadFile(path)
}
