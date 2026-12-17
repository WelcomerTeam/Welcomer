package main

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestNewProxyClientAndRoundTrip(t *testing.T) {
	var forwarded *http.Request
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		forwarded = request
		return &http.Response{StatusCode: http.StatusNoContent, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	host, err := url.Parse("https://proxy.example")
	if err != nil {
		t.Fatal(err)
	}
	client := NewProxyClient(http.Client{Transport: transport}, *host)

	original, err := http.NewRequest(http.MethodGet, "https://discord.com/users/@me?limit=1", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(original)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		t.Errorf("status = %d, want %d", response.StatusCode, http.StatusNoContent)
	}
	if forwarded.URL.Scheme != "https" || forwarded.URL.Host != "proxy.example" ||
		forwarded.Host != "proxy.example" || forwarded.URL.Path != "/api/v10/users/@me" ||
		forwarded.URL.RawQuery != "limit=1" {
		t.Errorf("forwarded request = %s, want proxy URL with API prefix and original query", forwarded.URL)
	}
	if forwarded.Header.Get("User-Agent") != UserAgent {
		t.Errorf("User-Agent = %q, want %q", forwarded.Header.Get("User-Agent"), UserAgent)
	}
	if original.URL.Host != "discord.com" || original.URL.Path != "/users/@me" {
		t.Errorf("original request was mutated: %s", original.URL)
	}
}

func TestProxyRoundTripPreservesAPIPathAndWrapsError(t *testing.T) {
	host, err := url.Parse("http://proxy.example")
	if err != nil {
		t.Fatal(err)
	}
	var forwardedPath string
	proxy := &proxyTransport{
		host: *host,
		transport: roundTripperFunc(func(request *http.Request) (*http.Response, error) {
			forwardedPath = request.URL.Path
			return nil, errors.New("transport failure")
		}),
	}
	request, err := http.NewRequest(http.MethodGet, "https://discord.com/api/v10/guilds/1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := proxy.RoundTrip(request); err == nil || !strings.Contains(err.Error(), "failed to round trip") {
		t.Fatalf("RoundTrip error = %v, want wrapped transport error", err)
	}
	if forwardedPath != "/api/v10/guilds/1" {
		t.Errorf("API path was changed to %q", forwardedPath)
	}
}

func TestNewProxyClientUsesDefaultTransport(t *testing.T) {
	host := url.URL{Scheme: "https", Host: "proxy.example"}
	client := NewProxyClient(http.Client{}, host)
	if client.Transport == nil {
		t.Fatal("NewProxyClient() left Transport nil")
	}
	if _, ok := client.Transport.(*proxyTransport); !ok {
		t.Errorf("Transport type = %T, want *proxyTransport", client.Transport)
	}
}
