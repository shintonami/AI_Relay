package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Snapshot struct {
	OS          string   `json:"os"`
	CPUPercent  *float64 `json:"cpu_percent"`
	MemoryTotal uint64   `json:"memory_total_bytes,omitempty"`
	MemoryUsed  uint64   `json:"memory_used_bytes,omitempty"`
	GPUs        []GPU    `json:"gpus"`
}

type GPU struct {
	Name           string `json:"name"`
	Utilization    *int   `json:"utilization_percent"`
	MemoryUsedMiB  *int   `json:"memory_used_mib"`
	MemoryTotalMiB *int   `json:"memory_total_mib"`
	Temperature    *int   `json:"temperature_c"`
}

func Fetch(ctx context.Context, do func(*http.Request) (*http.Response, error), address string) (Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Snapshot{}, err
	}
	res, err := do(req)
	if err != nil {
		return Snapshot{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Snapshot{}, fmt.Errorf("metrics returned HTTP %d", res.StatusCode)
	}
	var result Snapshot
	err = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&result)
	if err == nil && result.OS == "" {
		err = fmt.Errorf("missing OS in metrics response")
	}
	return result, err
}
