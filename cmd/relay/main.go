package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/shintonami/AI_Relay/internal/gateway"
	"github.com/shintonami/AI_Relay/internal/hostpower"
	relayruntime "github.com/shintonami/AI_Relay/internal/runtime"
	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

const version = "1.0.3"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("AI Relay " + version)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "models" {
		if err := listModels(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "keygen" {
		if err := makeKey(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	configDir = filepath.Join(configDir, "ai-relay")
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "connect":
			if err := connectDevice(configDir, os.Args[2:]); err != nil {
				log.Fatal(err)
			}
			return
		case "share":
			if err := prepareDeviceShare(configDir, os.Args[2:]); err != nil {
				log.Fatal(err)
			}
			return
		}
	}
	listenAddr := flag.String("listen", "127.0.0.1:8080", "Loopback HTTP listen address")
	engine := flag.String("engine", "", "Local model engine: ollama or lmstudio")
	engineURL := ""
	flag.StringVar(&engineURL, "engine-url", engineURL, "Local model server base URL without /v1")
	flag.StringVar(&engineURL, "ollama-url", engineURL, "Alias for -engine-url")
	desktop := flag.Bool("desktop", false, "Enable installed desktop features")
	sharePort := flag.Uint("share-port", 0, "Loopback port for the authenticated compute API behind Tailscale Serve")
	shareKey := flag.String("share-key-file", filepath.Join(configDir, "device.key"), "Owner-only device key file for the share listener")
	peerKeys := flag.String("peer-key-dir", filepath.Join(configDir, "peers"), "Directory with device key files named <node>.key")
	peers := make(map[string]relayruntime.Backend)
	var secureNodes []string
	flag.Func("secure-node", "Authenticated device as name=https://host (repeatable)", func(value string) error {
		secureNodes = append(secureNodes, value)
		return nil
	})
	flag.Parse()
	if *desktop && *sharePort == 0 {
		if _, err := os.Lstat(*shareKey); err == nil {
			*sharePort = 8788
		} else if !os.IsNotExist(err) {
			log.Fatal(err)
		}
	}
	if engineURL != "" && *engine == "" {
		*engine = "ollama"
	}
	launched := make(map[string]string)
	for _, value := range secureNodes {
		name, address, ok := strings.Cut(value, "=")
		if !ok || !validDeviceName(name) {
			log.Fatal("expected name=URL with a lowercase node name other than local")
		}
		if _, exists := peers[name]; exists {
			log.Fatalf("duplicate node name %q", name)
		}
		key, err := readKey(filepath.Join(*peerKeys, name+".key"))
		if err != nil {
			log.Fatalf("node %q: %v", name, err)
		}
		peer, err := ollama.NewSecurePeerClient(address, key)
		if err != nil {
			log.Fatalf("node %q: %v", name, err)
		}
		peers[name] = peer
		launched[name] = address
	}

	if engineURL != "" && (*sharePort != 0 || *engine == "lmstudio") {
		upstream, err := url.Parse(engineURL)
		if err != nil || (!strings.EqualFold(upstream.Hostname(), "localhost") && !net.ParseIP(upstream.Hostname()).IsLoopback()) {
			log.Fatal("device sharing and LM Studio require a model server on a loopback address")
		}
	}
	backend, err := loadEngine(filepath.Join(configDir, "engine"), *engine, engineURL, *engine != "" || engineURL != "")
	if err != nil {
		log.Fatal(err)
	}
	router := relayruntime.NewRouter(backend, peers)
	if *desktop {
		configured, err := knownDevices(configDir)
		if err != nil {
			log.Fatal(err)
		}
		labels, err := loadDeviceValues(configDir, deviceLabelsFile)
		if err != nil {
			log.Fatal(err)
		}
		for id := range launched {
			router.SetPeerLabel(id, labels[id])
		}
		for id, address := range configured {
			if !validDeviceName(id) {
				log.Fatal("invalid saved device ID")
			}
			if launched[id] != "" {
				continue
			}
			key, err := readKey(filepath.Join(*peerKeys, id+".key"))
			if err != nil {
				log.Fatalf("node %q: %v", id, err)
			}
			peer, err := ollama.NewSecurePeerClient(address, key)
			if err != nil {
				log.Fatalf("node %q: %v", id, err)
			}
			router.SetPeer(id, peer, labels[id])
		}
	}
	if err := router.LoadRouting(filepath.Join(configDir, "routing.json")); err != nil {
		log.Fatalf("load routing profile: %v", err)
	}
	queue, err := gateway.LoadQueue(filepath.Join(configDir, "queue.json"))
	if err != nil {
		log.Fatalf("load queue settings: %v", err)
	}
	handler := gateway.NewScheduledHandler(router, queue, "ollama")
	handler = gateway.WithDesktopSettings(handler, backend, *desktop, *sharePort)
	handler = gateway.WithUpdateCheck(handler, version)
	if *desktop {
		handler = gateway.WithDeviceManagement(handler, deviceManager{
			dir: configDir, keys: *peerKeys, router: router, launched: launched,
		})
	}
	if *desktop && (runtime.GOOS == "linux" || runtime.GOOS == "darwin" || runtime.GOOS == "windows") {
		power, err := hostpower.Open(configDir)
		if err != nil {
			log.Printf("load host power settings: %v", err)
		}
		if power != nil {
			handler = gateway.WithHostPower(handler, power)
		}
	}
	server := relayServer(gateway.NewLocalHandler(handler))
	listener, err := listenLocal(*listenAddr)
	if err != nil {
		log.Fatal(err)
	}
	if *sharePort != 0 {
		shareListener, shareServer, err := startShare(*sharePort, *shareKey, backend, queue)
		if err != nil {
			log.Fatalf("start device share: %v", err)
		}
		log.Printf("Authenticated device share on %s", shareListener.Addr())
		go func() {
			if err := shareServer.Serve(shareListener); err != nil {
				log.Fatalf("serve device share: %v", err)
			}
		}()
	}
	log.Printf("AI Relay listening on http://%s", listener.Addr())
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
