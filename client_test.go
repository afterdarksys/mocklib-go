package mocklib

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestClientUsesCanonicalBaseURL(t *testing.T) {
	client, err := NewClient("mf_test")
	if err != nil {
		t.Fatal(err)
	}
	if client.BaseURL != "https://mockfactory.io/api/v1" {
		t.Fatalf("unexpected base URL: %s", client.BaseURL)
	}
}

func TestClientUsesAPIKeyHeader(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.Header.Get("X-API-Key"); got != "mf_test" {
			t.Errorf("unexpected API key: %q", got)
		}
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("API key leaked into Authorization: %q", got)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})

	client, _ := NewClientWithConfig(Config{APIKey: "mf_test", BaseURL: "https://example.test"})
	client.HTTPClient.Transport = transport
	if _, err := client.Get("/health"); err != nil {
		t.Fatal(err)
	}
}
