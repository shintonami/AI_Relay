package ollama

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shintonami/AI_Relay/internal/monitor"
	"github.com/shintonami/AI_Relay/internal/runtime"
)

type Client struct {
	baseURL    string
	serverURL  *url.URL
	modelsURL  string
	metricsURL string
	chatURL    string
	http       *http.Client
	key        string
}

var directTransport = func() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	transport.MaxResponseHeaderBytes = 64 << 10
	return transport
}()

func NewClient(baseURL string) (*Client, error) {
	base, err := url.Parse(baseURL)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") ||
		base.Hostname() == "" || base.User != nil || base.ForceQuery ||
		base.RawQuery != "" || base.Fragment != "" {
		return nil, fmt.Errorf("Ollama URL must be an HTTP(S) base URL without credentials, query, or fragment")
	}
	return &Client{
		baseURL:    base.Scheme + "://" + base.Host,
		serverURL:  base,
		modelsURL:  base.JoinPath("v1", "models").String(),
		metricsURL: base.JoinPath("api", "metrics").String(),
		chatURL:    base.JoinPath("v1", "chat", "completions").String(),
		http: &http.Client{
			Transport: directTransport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

// NewPeerClient asks a remote Relay for only the models hosted on that device.
func NewPeerClient(baseURL string) (*Client, error) {
	client, err := NewClient(baseURL)
	if err != nil {
		return nil, err
	}
	client.modelsURL += "?scope=local"
	return client, nil
}

// NewSecurePeerClient sends a device key only over certificate-verified HTTPS.
func NewSecurePeerClient(baseURL, key string) (*Client, error) {
	client, err := NewPeerClient(baseURL)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(client.chatURL, "https://") || key == "" {
		return nil, fmt.Errorf("secure peer requires an HTTPS URL and a device key")
	}
	client.key = key
	return client, nil
}

func (c *Client) Endpoint() string {
	return c.baseURL
}

func (c *Client) AuthenticatedHTTPS() bool {
	return c.key != ""
}

var ErrPeerUnauthorized = errors.New("the device rejected the Relay key")

// CheckConnection validates the Serve relay and key without loading a model.
func (c *Client) CheckConnection(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/healthz", nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrPeerUnauthorized
	}
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 128))
	if err != nil || resp.StatusCode != http.StatusOK || strings.TrimSpace(string(payload)) != `{"status":"ok"}` {
		return errors.New("the device did not return a Relay health response")
	}
	return nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
		if req.Method == http.MethodPost {
			req.Header.Set(runtime.ClientHeader, runtime.ClientClass(req.Context()))
		}
	}
	return c.http.Do(req)
}

func (c *Client) ListModels(ctx context.Context) (runtime.ModelList, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.modelsURL, nil)
	if err != nil {
		return runtime.ModelList{}, fmt.Errorf("create Ollama request: %w", err)
	}
	resp, err := c.do(req)
	if err != nil {
		return runtime.ModelList{}, fmt.Errorf("request Ollama: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return runtime.ModelList{}, fmt.Errorf("Ollama returned HTTP %d", resp.StatusCode)
	}

	const maxBytes = 4 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return runtime.ModelList{}, fmt.Errorf("read Ollama response: %w", err)
	}
	if len(raw) > maxBytes {
		return runtime.ModelList{}, fmt.Errorf("Ollama model list exceeds %d bytes", maxBytes)
	}
	var list runtime.ModelList
	if err := json.Unmarshal(raw, &list); err != nil {
		return runtime.ModelList{}, fmt.Errorf("decode Ollama model list: %w", err)
	}
	if list.Object != "list" || list.Data == nil {
		return runtime.ModelList{}, fmt.Errorf("unexpected Ollama model list format")
	}
	return list, nil
}

// OpenChat returns a response whose body the caller must close.
func (c *Client) OpenChat(ctx context.Context, payload json.RawMessage) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.chatURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create Ollama chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.do(req)
	if err != nil {
		return nil, fmt.Errorf("request Ollama chat: %w", err)
	}
	return resp, nil
}

func (c *Client) FetchMetrics(ctx context.Context) (monitor.Snapshot, error) {
	return monitor.Fetch(ctx, c.do, c.metricsURL)
}
