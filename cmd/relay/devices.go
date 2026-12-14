package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/shintonami/AI_Relay/internal/gateway"
	"github.com/shintonami/AI_Relay/internal/runtime"
	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

var (
	deviceName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	serveHost  = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.ts\.net$`)
)

const (
	deviceAddressesFile = "devices.json"
	deviceLabelsFile    = "device-labels.json"
)

func validDeviceName(name string) bool {
	return name != "local" && deviceName.MatchString(name)
}

func knownDevices(dir string) (map[string]string, error) {
	return loadDeviceValues(dir, deviceAddressesFile)
}

func loadDeviceValues(dir, file string) (map[string]string, error) {
	values := make(map[string]string)
	data, err := os.ReadFile(filepath.Join(dir, file))
	if errors.Is(err, os.ErrNotExist) {
		return values, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}
	if values == nil {
		values = make(map[string]string)
	}
	return values, nil
}

func saveDeviceValues(dir, file string, values map[string]string) error {
	tmp, err := os.CreateTemp(dir, ".devices-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	if err := errors.Join(enc.Encode(values), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, file))
}

func serveAddress(value string) (string, string, error) {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Scheme != "https" || parsed.ForceQuery || parsed.RawQuery != "" ||
		parsed.Fragment != "" || parsed.User != nil || (parsed.EscapedPath() != "" && parsed.EscapedPath() != "/") {
		return "", "", gateway.ErrDeviceAddress
	}
	host := strings.ToLower(parsed.Host)
	if !serveHost.MatchString(host) {
		return "", "", gateway.ErrDeviceAddress
	}
	id, _, _ := strings.Cut(host, ".")
	return "https://" + host, id, nil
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
		return gateway.ErrDeviceAddress
	}
	unlock, err := lockDevices(dir)
	if err != nil {
		return err
	}
	defer unlock()
	devices, err := knownDevices(dir)
	if err != nil {
		return err
	}
	keyPath := filepath.Join(dir, "peers", name+".key")
	if len(args) == 3 {
		key, err := parseImportedKey(args[2])
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(keyPath), 0700); err != nil {
			return err
		}
		if err := writeNewKey(keyPath, key); err != nil {
			existing, readErr := readKey(keyPath)
			if readErr != nil || existing != key {
				return fmt.Errorf("cannot import the device key without replacing an existing key: %w", err)
			}
		}
	}
	key, err := readKey(keyPath)
	if err != nil {
		return err
	}
	if _, err := ollama.NewSecurePeerClient(address, key); err != nil {
		return err
	}
	devices[name] = address
	return saveDeviceValues(dir, deviceAddressesFile, devices)
}

type deviceManager struct {
	dir      string
	keys     string
	router   *runtime.Router
	launched map[string]string
}

func deviceLabel(label string) (string, error) {
	label = strings.TrimSpace(label)
	if !utf8.ValidString(label) || label == "" || utf8.RuneCountInString(label) > 64 ||
		strings.ContainsFunc(label, unicode.IsControl) {
		return "", gateway.ErrDeviceLabel
	}
	return label, nil
}

func (m deviceManager) AddDevice(ctx context.Context, address, label, key string) (string, error) {
	address, baseID, err := serveAddress(address)
	if err != nil {
		return "", err
	}
	label, err = deviceLabel(label)
	if err != nil {
		return "", err
	}
	key, err = validateKey(key)
	if err != nil {
		return "", gateway.ErrDeviceKey
	}
	peer, err := ollama.NewSecurePeerClient(address, key)
	if err != nil {
		return "", err
	}
	if err := peer.CheckConnection(ctx); err != nil {
		if errors.Is(err, ollama.ErrPeerUnauthorized) {
			return "", gateway.ErrDeviceUnauthorized
		}
		return "", gateway.ErrDeviceUnreachable
	}
	unlock, err := lockDevices(m.dir)
	if err != nil {
		return "", err
	}
	defer unlock()
	devices, err := knownDevices(m.dir)
	if err != nil {
		return "", err
	}
	for id, device := range devices {
		if m.launched[id] == "" && sameServeAddress(device, address) {
			return "", gateway.ErrDeviceExists
		}
	}
	for _, existing := range m.launched {
		if sameServeAddress(existing, address) {
			return "", gateway.ErrDeviceExists
		}
	}
	labels, err := loadDeviceValues(m.dir, deviceLabelsFile)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(m.keys, 0700); err != nil {
		return "", err
	}
	for suffix := 1; suffix <= len(devices)+len(m.launched)+128; suffix++ {
		id := baseID
		if suffix > 1 {
			num := "-" + strconv.Itoa(suffix)
			id = id[:min(len(id), 63-len(num))] + num
		}
		if !validDeviceName(id) || m.launched[id] != "" {
			continue
		}
		if _, exists := devices[id]; exists {
			continue
		}
		keyPath := filepath.Join(m.keys, id+".key")
		if err := writeNewKey(keyPath, key); errors.Is(err, os.ErrExist) {
			continue
		} else if err != nil {
			return "", err
		}
		// Commit the address last. Readers ignore labels without an address or launch argument.
		labels[id] = label
		if err := saveDeviceValues(m.dir, deviceLabelsFile, labels); err != nil {
			return "", errors.Join(err, os.Remove(keyPath))
		}
		devices[id] = address
		if err := saveDeviceValues(m.dir, deviceAddressesFile, devices); err != nil {
			delete(labels, id)
			return "", errors.Join(err, saveDeviceValues(m.dir, deviceLabelsFile, labels), os.Remove(keyPath))
		}
		m.router.SetPeer(id, peer, label)
		return id, nil
	}
	return "", errors.New("no available device ID")
}

func sameServeAddress(existing, address string) bool {
	canonical, _, err := serveAddress(existing)
	return err == nil && canonical == address
}

func (m deviceManager) RenameDevice(id, label string) error {
	if !validDeviceName(id) {
		return gateway.ErrDeviceNotFound
	}
	label, err := deviceLabel(label)
	if err != nil {
		return err
	}
	unlock, err := lockDevices(m.dir)
	if err != nil {
		return err
	}
	defer unlock()
	devices, err := knownDevices(m.dir)
	if err != nil {
		return err
	}
	if devices[id] == "" && m.launched[id] == "" {
		return gateway.ErrDeviceNotFound
	}
	labels, err := loadDeviceValues(m.dir, deviceLabelsFile)
	if err != nil {
		return err
	}
	labels[id] = label
	if err := saveDeviceValues(m.dir, deviceLabelsFile, labels); err != nil {
		return err
	}
	m.router.SetPeerLabel(id, label)
	return nil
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
