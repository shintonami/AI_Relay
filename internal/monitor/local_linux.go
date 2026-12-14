package monitor

import (
	"bufio"
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func Local(ctx context.Context) Snapshot {
	snapshot := Snapshot{OS: "linux", GPUs: []GPU{}}
	total, available, err := readMemory()
	if err == nil {
		snapshot.MemoryTotal = total
		snapshot.MemoryUsed = total - available
	}
	firstTotal, firstIdle, err := readCPU()
	if err == nil {
		timer := time.NewTimer(180 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return snapshot
		case <-timer.C:
		}
		total, idle, err := readCPU()
		if err == nil && total > firstTotal && idle >= firstIdle && idle-firstIdle <= total-firstTotal {
			percent := 100 * float64((total-firstTotal)-(idle-firstIdle)) / float64(total-firstTotal)
			snapshot.CPUPercent = &percent
		}
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	if output, err := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=name,utilization.gpu,memory.used,memory.total,temperature.gpu", "--format=csv,noheader,nounits").Output(); err == nil {
		snapshot.GPUs = parseGPUs(string(output))
	}
	return snapshot
}

func readCPU() (total, idle uint64, err error) {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return 0, 0, fmt.Errorf("missing CPU counters")
	}
	fields := strings.Fields(scanner.Text())
	if len(fields) < 9 || fields[0] != "cpu" {
		return 0, 0, fmt.Errorf("invalid CPU counters")
	}
	for i, field := range fields[1:9] {
		value, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return 0, 0, err
		}
		total += value
		if i == 3 || i == 4 {
			idle += value
		}
	}
	return total, idle, nil
}

func readMemory() (total, available uint64, err error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, err
	}
	values := map[string]uint64{}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 3 && (fields[0] == "MemTotal:" || fields[0] == "MemAvailable:") && fields[2] == "kB" {
			if value, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
				values[fields[0]] = value * 1024
			}
		}
	}
	total = values["MemTotal:"]
	available, found := values["MemAvailable:"]
	if total == 0 || !found || available > total {
		return 0, 0, fmt.Errorf("missing or invalid memory counters")
	}
	return total, available, nil
}

func parseGPUs(output string) []GPU {
	result := []GPU{}
	reader := csv.NewReader(strings.NewReader(output))
	reader.FieldsPerRecord = 5
	rows, err := reader.ReadAll()
	if err != nil {
		return result
	}
	number := func(s string) *int {
		value, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			return nil
		}
		return &value
	}
	for _, row := range rows {
		result = append(result, GPU{
			Name: strings.TrimSpace(row[0]), Utilization: number(row[1]),
			MemoryUsedMiB: number(row[2]), MemoryTotalMiB: number(row[3]), Temperature: number(row[4]),
		})
	}
	return result
}
