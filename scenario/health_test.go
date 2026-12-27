package scenario_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/bannzai/pre-github/server"
)

// requireHealthy fails the test unless the health query answers 200 with "ok" and no errors.
func requireHealthy(t *testing.T, baseURL string) {
	t.Helper()
	status, body := post(t, baseURL+"/api/graphql", healthBody)
	response := decode(t, body)
	if status != http.StatusOK || response.Data["health"] != "ok" || len(response.Errors) != 0 {
		t.Fatalf("health query: status %d, body %s", status, body)
	}
}

// A client checks the server, sends requests the server must refuse, and the server keeps answering afterwards.
func TestClientRecoversFromRefusedRequests(t *testing.T) {
	baseURL := startServer(t)

	requireHealthy(t, baseURL)

	status, body := post(t, baseURL+"/api/graphql", `{"query":"{ doesNotExist }"}`)
	response := decode(t, body)
	if status != http.StatusUnprocessableEntity || response.Data != nil || len(response.Errors) != 1 ||
		!strings.Contains(response.Errors[0].Message, "doesNotExist") {
		t.Fatalf("unknown field: status %d, body %s", status, body)
	}

	for name, malformed := range map[string]string{"broken JSON": `{"query":`, "empty body": ""} {
		if status, body := post(t, baseURL+"/api/graphql", malformed); status != http.StatusBadRequest || len(decode(t, body).Errors) == 0 {
			t.Fatalf("%s: status %d, body %s", name, status, body)
		}
	}

	getResponse, err := http.Get(baseURL + "/api/graphql?query=%7Bhealth%7D")
	if err != nil {
		t.Fatal(err)
	}
	getResponse.Body.Close()
	if getResponse.StatusCode != http.StatusBadRequest {
		t.Fatalf("query by GET: status %d", getResponse.StatusCode)
	}

	if status, body := post(t, baseURL+"/graphql", healthBody); status != http.StatusNotFound {
		t.Fatalf("path outside the API: status %d, body %s", status, body)
	}

	requireHealthy(t, baseURL)
}

// A client sends the largest request the server accepts and one that is a byte larger: the first is answered, the second
// is refused with the reason, and the server keeps answering.
func TestClientSendsTooLargeRequest(t *testing.T) {
	baseURL := startServer(t)
	largestBody := healthBody + strings.Repeat(" ", 16_000_000-len(healthBody))

	status, body := post(t, baseURL+"/api/graphql", largestBody)
	if status != http.StatusOK || decode(t, body).Data["health"] != "ok" {
		t.Fatalf("largest request: status %d, body %s", status, body)
	}

	_, body = post(t, baseURL+"/api/graphql", largestBody+" ")
	response := decode(t, body)
	if response.Data != nil || len(response.Errors) != 1 || !strings.Contains(response.Errors[0].Message, "request body too large") {
		t.Fatalf("a byte over the limit: body %s", body)
	}

	requireHealthy(t, baseURL)
}

// A program that embeds the server passes a listener that no longer works: Serve reports the failure instead of
// ending as if it had been stopped on request.
func TestServeReportsBrokenListener(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listener.Close()
	if err := server.Serve(t.Context(), listener); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("want net.ErrClosed, got %v", err)
	}
}

// A program that embeds the server keeps running after Serve returned, while a client never finishes its request: Serve
// says why it ended, and the client's connection is closed, both when the program stops the server and when the
// listener breaks.
func TestServeClosesStuckConnection(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]struct {
		// trigger makes Serve return.
		trigger func(cancel context.CancelFunc, listener net.Listener)
		// wantErr is the error Serve returns.
		wantErr error
	}{
		"stopped":         {func(cancel context.CancelFunc, _ net.Listener) { cancel() }, context.DeadlineExceeded},
		"listener breaks": {func(_ context.CancelFunc, listener net.Listener) { listener.Close() }, net.ErrClosed},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			serveResult := make(chan error, 1)
			go func() { serveResult <- server.Serve(ctx, listener) }()
			_, reader := startHealthRequest(t, listener.Addr().String())

			end.trigger(cancel, listener)
			if err := <-serveResult; !errors.Is(err, end.wantErr) {
				t.Fatalf("want %v, got %v", end.wantErr, err)
			}
			if _, err := reader.ReadByte(); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
				t.Fatalf("the connection is still open after Serve returned: %v", err)
			}
		})
	}
}
