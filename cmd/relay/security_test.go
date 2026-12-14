package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRefuseNonLoopbackListener(t *testing.T) {
	for _, address := range []string{"0.0.0.0:0", "[::]:0", ":0", "192.0.2.1:0"} {
		if listener, err := listenLocal(address); err == nil {
			listener.Close()
			t.Errorf("accepted %q", address)
		}
	}
}

func TestKeyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "device.key")
	if err := makeKey([]string{path}); err != nil {
		t.Fatal(err)
	}
	first, err := readKey(path)
	if err != nil || len(first) != 64 {
		t.Fatal("could not load generated key", err)
	}
	if err := makeKey([]string{path}); err == nil {
		t.Fatal("overwrote key file")
	}
	if read, err := readKey(path); err != nil || read != first {
		t.Fatal("key changed", err)
	}
	if runtime.GOOS == "windows" {
		checkWindowsKeyPermissions(t, path)
		return
	}
	link := filepath.Join(dir, "link.key")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := readKey(link); err == nil {
		t.Fatal("accepted a symlink")
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := readKey(path); err == nil {
		t.Fatal("accepted a key readable by other users")
	}
}

func TestConnectDeviceStoresKeyAndPreservesExistingKeys(t *testing.T) {
	config := t.TempDir()
	path := filepath.Join(t.TempDir(), "device.key")
	if err := makeKey([]string{path}); err != nil {
		t.Fatal(err)
	}
	address := "https://workstation.example.ts.net"
	if err := connectDevice(config, []string{"home", address, path}); err != nil {
		t.Fatal(err)
	}
	saved, err := knownDevices(config)
	if err != nil || saved["home"] != address {
		t.Fatalf("configured device not saved: %v", err)
	}
	if err := connectDevice(config, []string{"home", address}); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "device.key")
	if err := makeKey([]string{other}); err != nil {
		t.Fatal(err)
	}
	if err := connectDevice(config, []string{"home", address, other}); err == nil {
		t.Fatal("replaced a paired device key")
	}
}
