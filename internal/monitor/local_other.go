//go:build !linux

package monitor

import (
	"context"
	"runtime"
)

func Local(context.Context) Snapshot {
	return Snapshot{OS: runtime.GOOS, GPUs: []GPU{}}
}
