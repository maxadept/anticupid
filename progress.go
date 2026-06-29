package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

type ProgressData struct {
	LevelStars map[int]int `json:"levelStars"`
}

var (
	wasmProgress     map[int]int
	wasmProgressOnce sync.Once
)

func progressPath() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "progress.json"
	}
	dir := filepath.Join(configDir, "anticupid")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "progress.json"
	}
	return filepath.Join(dir, "progress.json")
}

// LoadProgress reads progress from disk (or memory in WASM)
func LoadProgress() map[int]int {
	if runtime.GOARCH == "wasm" {
		wasmProgressOnce.Do(func() {
			wasmProgress = make(map[int]int)
		})
		return wasmProgress
	}

	path := progressPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return make(map[int]int)
	}
	var progress ProgressData
	if err := json.Unmarshal(data, &progress); err != nil {
		log.Printf("Failed to parse progress.json: %v", err)
		return make(map[int]int)
	}
	if progress.LevelStars == nil {
		progress.LevelStars = make(map[int]int)
	}
	return progress.LevelStars
}

// SaveProgress writes progress to disk (or memory in WASM)
func SaveProgress(stars map[int]int) {
	if runtime.GOARCH == "wasm" {
		wasmProgressOnce.Do(func() {
			wasmProgress = make(map[int]int)
		})
		wasmProgress = stars
		return
	}

	progress := ProgressData{LevelStars: stars}
	data, err := json.MarshalIndent(progress, "", "  ")
	if err != nil {
		log.Printf("Failed to marshal progress: %v", err)
		return
	}
	path := progressPath()
	if err := os.WriteFile(path, data, 0644); err != nil {
		log.Printf("Failed to save progress: %v", err)
	}
}
