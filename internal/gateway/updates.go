package gateway

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const releasePage = "https://github.com/shintonami/AI_Relay/releases"

var releaseDigest = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

var releaseClient = http.Client{
	Timeout: 8 * time.Second,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type releaseInfo struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name   string `json:"name"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

func stableVersion(tag string) ([3]uint64, bool) {
	var version [3]uint64
	parts := strings.Split(strings.TrimPrefix(tag, "v"), ".")
	if len(parts) != len(version) {
		return version, false
	}
	for i, part := range parts {
		number, err := strconv.ParseUint(part, 10, 32)
		if err != nil || strconv.FormatUint(number, 10) != part {
			return version, false
		}
		version[i] = number
	}
	return version, true
}

func newerVersion(current, latest [3]uint64) bool {
	for i := range current {
		if current[i] != latest[i] {
			return latest[i] > current[i]
		}
	}
	return false
}

// WithUpdateCheck lets the local dashboard check public release metadata.
func WithUpdateCheck(next http.Handler, version string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/version", loopbackControl(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"version": version})
	}))
	mux.HandleFunc("POST /api/update-check", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet,
			"https://api.github.com/repos/shintonami/AI_Relay/releases/latest", nil)
		if err != nil {
			http.Error(w, "Update check unavailable", http.StatusBadGateway)
			return
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "AI-Relay")
		// Do not use any GitHub credentials or forward incoming request headers.
		resp, err := releaseClient.Do(req)
		if err != nil {
			http.Error(w, "Update check unavailable", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		var release releaseInfo
		if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&release) != nil {
			http.Error(w, "Update check unavailable", http.StatusBadGateway)
			return
		}
		current, currentOK := stableVersion(version)
		latest, latestOK := stableVersion(release.Tag)
		if !currentOK || !latestOK || !strings.HasPrefix(release.Tag, "v") {
			http.Error(w, "Invalid release version", http.StatusBadGateway)
			return
		}
		newer := newerVersion(current, latest)
		link := fmt.Sprintf("%s/tag/%s", releasePage, release.Tag)
		var filename string
		var installable bool
		switch runtime.GOOS {
		case "linux":
			filename = fmt.Sprintf("ai-relay-linux-%s-%s.tar.gz", runtime.GOARCH, release.Tag)
		case "darwin":
			filename = fmt.Sprintf("AI-Relay-macOS-%s-%s.zip", runtime.GOARCH, release.Tag)
		case "windows":
			filename = fmt.Sprintf("AI-Relay-Windows-%s-%s-Setup.exe", runtime.GOARCH, release.Tag)
		}
		for _, asset := range release.Assets {
			if filename != "" && asset.Name == filename {
				link = fmt.Sprintf("%s/download/%s/%s", releasePage, release.Tag, filename)
				installable = runtime.GOOS == "linux" && releaseDigest.MatchString(asset.Digest)
				break
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{
			"installed": version, "latest": release.Tag, "available": newer,
			"ahead": newerVersion(latest, current), "url": link, "installable": installable,
		})
	}))
	mux.Handle("/", next)
	return mux
}
