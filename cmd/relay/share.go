package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/shintonami/AI_Relay/internal/gateway"
	"github.com/shintonami/AI_Relay/internal/runtime"
)

func makeKey(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: relay keygen <new-key-file>")
	}
	path := args[0]
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	return writeNewKey(path, hex.EncodeToString(key))
}

func writeNewKey(path, key string) error {
	file, err := createKeyFile(path)
	if err != nil {
		return err
	}
	_, writeErr := file.WriteString(key + "\n")
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path)
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}
	return nil
}

func readKey(path string) (string, error) {
	expected, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !expected.Mode().IsRegular() {
		return "", fmt.Errorf("key file %s must be a regular file accessible only to its owner", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !os.SameFile(expected, info) || !keyFilePrivate(file, info) {
		return "", fmt.Errorf("key file %s must be a regular file readable only by its owner", path)
	}
	return parseKey(file)
}

func parseImportedKey(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("select a regular device key file")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	actual, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !os.SameFile(info, actual) {
		return "", errors.New("device key file changed while opening")
	}
	return parseKey(file)
}

func parseKey(file *os.File) (string, error) {
	data, err := io.ReadAll(io.LimitReader(file, 128))
	if err != nil {
		return "", err
	}
	key, err := validateKey(string(data))
	if err != nil {
		return "", fmt.Errorf("key file %s: %w", file.Name(), err)
	}
	return key, nil
}

func validateKey(data string) (string, error) {
	key := strings.TrimSpace(data)
	if len(key) != 64 || len(data) >= 128 {
		return "", errors.New("expected a 64-digit hex key")
	}
	if _, err := hex.DecodeString(key); err != nil {
		return "", errors.New("expected a 64-digit hex key")
	}
	return key, nil
}

func startShare(port uint, keyFile string, backend runtime.Backend, queue *gateway.Queue) (net.Listener, *http.Server, error) {
	if port > 65535 {
		return nil, nil, fmt.Errorf("share port must be between 1 and 65535")
	}
	key, err := readKey(keyFile)
	if err != nil {
		return nil, nil, err
	}
	listener, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(port))))
	if err != nil {
		return nil, nil, err
	}
	handler := gateway.NewScheduledShareHandler(backend, key, queue)
	return listener, relayServer(gateway.ServeOnly(handler)), nil
}
