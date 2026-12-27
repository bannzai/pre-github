// Package scenario_test holds the end-to-end tests of the Go server. Each test starts the real server and
// drives it over HTTP the way a client does, through one short sequence of operations.
package scenario_test

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/bannzai/pre-github/server"
)

// startServer runs the server on a free loopback port and returns its base URL. When the test ends the server is
// stopped, and the test fails if it did not stop cleanly.
func startServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	serveResult := make(chan error, 1)
	go func() { serveResult <- server.Serve(ctx, listener) }()
	t.Cleanup(func() {
		cancel()
		if err := <-serveResult; err != nil {
			t.Errorf("server stopped with an error: %v", err)
		}
	})
	return "http://" + listener.Addr().String()
}

// graphQLResponse is the response body the GraphQL specification defines.
// Source: https://spec.graphql.org/October2021/#sec-Response-Format
type graphQLResponse struct {
	// Data holds the answer by field name. It is nil when the query was refused before it ran.
	Data map[string]any `json:"data"`
	// Errors lists what went wrong. It is empty when the whole query succeeded.
	Errors []struct {
		// Message describes the error to the developer of the client.
		Message string `json:"message"`
	} `json:"errors"`
}

// post sends body as JSON to url and returns the HTTP status and the raw response body.
func post(t *testing.T, url, body string) (int, []byte) {
	t.Helper()
	response, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, responseBody
}

// decode parses a response body of the GraphQL endpoint.
func decode(t *testing.T, body []byte) graphQLResponse {
	t.Helper()
	var response graphQLResponse
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("response is not JSON: %v\n%s", err, body)
	}
	return response
}
