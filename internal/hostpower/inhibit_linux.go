package hostpower

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

func acquireInhibitor() (*inhibitor, error) {
	input, writer, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer input.Close()
	output, childOutput, err := os.Pipe()
	if err != nil {
		writer.Close()
		return nil, err
	}
	defer output.Close()
	defer childOutput.Close()

	// cat starts only after logind has granted the sleep inhibitor. Holding
	// the write end of its stdin keeps the inhibitor alive, even with no UI.
	cmd := exec.Command("/usr/bin/systemd-inhibit", "--no-ask-password", "--what=sleep", "--mode=block",
		"--who=AI Relay", "--why=Keep this compute host available", "/usr/bin/cat")
	cmd.Stdin = input
	cmd.Stdout = childOutput
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		writer.Close()
		return nil, err
	}
	childOutput.Close()
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	if err := output.SetReadDeadline(time.Now().Add(4 * time.Second)); err != nil {
		writer.Close()
		return nil, err
	}
	if _, err := writer.Write([]byte{1}); err != nil {
		writer.Close()
		return nil, err
	}
	var acknowledgement [1]byte
	if _, err := io.ReadFull(output, acknowledgement[:]); err != nil {
		writer.Close()
		return nil, fmt.Errorf("acquire sleep inhibitor: %w", err)
	}
	return &inhibitor{input: writer, done: done}, nil
}
