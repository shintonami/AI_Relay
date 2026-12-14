package main

import (
	"fmt"
	"net"
	"net/http"
	"time"
)

func listenLocal(address string) (net.Listener, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("invalid local listen address: %w", err)
	}
	if host == "localhost" {
		host = "127.0.0.1"
	}
	if !net.ParseIP(host).IsLoopback() {
		return nil, fmt.Errorf("the local API requires a loopback address; use -share-port for authenticated remote access")
	}
	return net.Listen("tcp", net.JoinHostPort(host, port))
}

func relayServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      3 * time.Minute,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    32 << 10,
	}
}
