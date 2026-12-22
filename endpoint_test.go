package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGotifyClientSendEndpoint(t *testing.T) {
	tests := []struct {
		name       string
		base       string
		requestURI string
	}{
		{name: "root", requestURI: "/message"},
		{name: "proxy prefix", base: "/notifications/gotify", requestURI: "/notifications/gotify/message"},
		{name: "trailing slash", base: "/notifications/gotify/", requestURI: "/notifications/gotify/message"},
		{name: "escaped prefix", base: "/tenant%2Fname/gotify", requestURI: "/tenant%2Fname/gotify/message"},
		{name: "query and fragment", base: "/gotify/?route=a%2Fb&route=c+d#local", requestURI: "/gotify/message?route=a%2Fb&route=c+d"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, defaultClient := range []bool{false, true} {
				name := "explicit client"
				if defaultClient {
					name = "default client"
				}
				t.Run(name, func(t *testing.T) {
					message := GotifyMessage{
						Message:  "Hello 世界\n\"quoted\" \\ <>&",
						Title:    "Notification 🔔",
						Priority: 0,
						Extras:   &Extras{ClientDisplay: ClientDisplay{ContentType: contentTypeMD}},
					}
					requests := 0
					server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
						requests++
						if request.Method != http.MethodPost || request.RequestURI != test.requestURI {
							t.Errorf("request = %s %s, want POST %s", request.Method, request.RequestURI, test.requestURI)
						}
						if got := request.Header.Get("Content-Type"); got != "application/json" {
							t.Errorf("Content-Type = %q, want application/json", got)
						}
						if got := request.Header.Get("X-Gotify-Key"); got != "test-token" {
							t.Errorf("X-Gotify-Key = %q, want test-token", got)
						}
						var received GotifyMessage
						decodeRequestBody(t, request, &received)
						if !reflect.DeepEqual(received, message) {
							t.Errorf("payload = %#v, want %#v", received, message)
						}
						if err := json.NewEncoder(writer).Encode(map[string]int{"id": 1}); err != nil {
							t.Errorf("write response: %v", err)
						}
					}))
					defer server.Close()
					client := &GotifyClient{URL: server.URL + test.base, Token: "test-token"}
					if !defaultClient {
						client.HTTPClient = server.Client()
					}
					if err := client.Send(context.Background(), message); err != nil {
						t.Fatalf("Send: %v", err)
					}
					if requests != 1 {
						t.Errorf("requests = %d, want 1", requests)
					}
				})
			}
		})
	}
}
