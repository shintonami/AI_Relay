package gateway

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func setupStatus(w http.ResponseWriter, engine string) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, struct {
		OS          string `json:"os"`
		Engine      string `json:"engine"`
		OllamaFound bool   `json:"ollama_found"`
	}{runtime.GOOS, engine, engine == "ollama" && ollamaInstalled()})
}

func ollamaInstalled() bool {
	_, err := exec.LookPath("ollama")
	found := err == nil
	if !found && runtime.GOOS == "darwin" {
		home, err := os.UserHomeDir()
		if err == nil {
			found = exists(filepath.Join(home, "Applications", "Ollama.app"))
		}
		found = found || exists("/Applications/Ollama.app") || exists("/opt/homebrew/bin/ollama") || exists("/usr/local/bin/ollama")
	}
	return found
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
