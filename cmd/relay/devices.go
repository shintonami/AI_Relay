package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

var deviceName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

func validDeviceName(name string) bool {
	return name != "local" && deviceName.MatchString(name)
}

func knownDevices(dir string) (map[string]string, error) {
	devices := make(map[string]string)
	data, err := os.ReadFile(filepath.Join(dir, "devices.json"))
	if errors.Is(err, os.ErrNotExist) {
		return devices, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &devices); err != nil {
		return nil, fmt.Errorf("read saved devices: %w", err)
	}
	if devices == nil {
		devices = make(map[string]string)
	}
	return devices, nil
}

func connectDevice(dir string, args []string) error {
	if len(args) < 2 || len(args) > 3 || !validDeviceName(args[0]) {
		return fmt.Errorf("usage: relay connect <name> <https://device.tailnet.ts.net> [device.key]")
	}
	name, address := args[0], args[1]
	peerURL, err := url.Parse(address)
	if err != nil || peerURL.Scheme != "https" || !strings.HasSuffix(strings.ToLower(peerURL.Hostname()), ".ts.net") ||
		peerURL.Port() != "" || peerURL.User != nil || peerURL.RawQuery != "" || peerURL.Fragment != "" ||
		(peerURL.Path != "" && peerURL.Path != "/") {
		return errors.New("use the HTTPS address displayed by Tailscale Serve")
	}
	devices, err := knownDevices(dir)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "peers", name+".key")
	if len(args) == 3 {
		// Read imported keys without changing the source. Store the copy with owner-only access.
		key, err := parseImportedKey(args[2])
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err := writeNewKey(path, key); err != nil {
			existing, readErr := readKey(path)
			if readErr != nil || existing != key {
				return fmt.Errorf("cannot import the device key without replacing an existing key: %w", err)
			}
		}
	}
	key, err := readKey(path)
	if err != nil {
		return err
	}
	if _, err := ollama.NewSecurePeerClient(address, key); err != nil {
		return err
	}
	devices[name] = address
	data, err := json.MarshalIndent(devices, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".devices-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(data)
	closeErr := tmp.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, "devices.json"))
}

func prepareDeviceShare(dir string, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: relay share")
	}
	path := filepath.Join(dir, "device.key")
	if _, err := readKey(path); errors.Is(err, os.ErrNotExist) {
		if err := makeKey([]string{path}); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}
