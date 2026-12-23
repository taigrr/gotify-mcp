package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

type failingTransport struct {
	err   error
	calls int
}

func (transport *failingTransport) RoundTrip(_ *http.Request) (*http.Response, error) {
	transport.calls++
	return nil, transport.err
}

func TestSendPreservesTransportError(t *testing.T) {
	cause := errors.New("transport unavailable")
	transport := &failingTransport{err: cause}
	client := &GotifyClient{
		URL:        "https://gotify.example.test",
		Token:      "test-token",
		HTTPClient: &http.Client{Transport: transport},
	}

	err := client.Send(context.Background(), GotifyMessage{Message: "test"})
	if !errors.Is(err, cause) {
		t.Fatalf("Send error = %v, want wrapped transport error", err)
	}
	if !strings.Contains(err.Error(), "failed to send message") {
		t.Errorf("Send error lacks operation context: %v", err)
	}
	if transport.calls != 1 {
		t.Errorf("transport calls = %d, want 1", transport.calls)
	}
}

func TestSendRejectsMalformedURLBeforeTransport(t *testing.T) {
	for _, test := range []struct {
		name string
		url  string
		want string
	}{
		{name: "invalid escape", url: "https://gotify.example.test/%zz", want: "failed to build gotify message URL"},
		{name: "invalid host", url: "https://[invalid", want: "failed to build gotify message URL"},
		{name: "control character", url: "https://gotify.example.test/\n", want: "failed to build gotify message URL"},
	} {
		t.Run(test.name, func(t *testing.T) {
			transport := &failingTransport{err: errors.New("unexpected transport call")}
			client := &GotifyClient{
				URL:        test.url,
				Token:      "test-token",
				HTTPClient: &http.Client{Transport: transport},
			}
			err := client.Send(context.Background(), GotifyMessage{Message: "test"})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Send error = %v, want %q", err, test.want)
			}
			if transport.calls != 0 {
				t.Errorf("transport calls = %d, want 0", transport.calls)
			}
		})
	}
}
