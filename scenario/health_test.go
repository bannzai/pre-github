package scenario_test

import (
	"net/http"
	"strings"
	"testing"
)

// requireHealthy fails the test unless the health query answers 200 with "ok" and no errors.
func requireHealthy(t *testing.T, baseURL string) {
	t.Helper()
	status, body := post(t, baseURL+"/api/graphql", `{"query":"{ health }"}`)
	response := decode(t, body)
	if status != http.StatusOK || response.Data["health"] != "ok" || len(response.Errors) != 0 {
		t.Fatalf("health query: status %d, body %s", status, body)
	}
}

// A client checks the server, sends requests the server must refuse, and the server keeps answering afterwards.
func TestClientRecoversFromRefusedRequests(t *testing.T) {
	baseURL, _ := startServer(t)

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

	if status, body := post(t, baseURL+"/graphql", `{"query":"{ health }"}`); status != http.StatusNotFound {
		t.Fatalf("path outside the API: status %d, body %s", status, body)
	}

	requireHealthy(t, baseURL)
}

// An operator stops a running server: it ends without an error and no longer accepts connections.
func TestOperatorStopsServer(t *testing.T) {
	baseURL, stop := startServer(t)

	requireHealthy(t, baseURL)

	if err := stop(); err != nil {
		t.Fatalf("Serve returned %v after a requested stop", err)
	}
	if response, err := http.Get(baseURL + "/api/graphql"); err == nil {
		response.Body.Close()
		t.Fatalf("server still answers after it stopped: status %d", response.StatusCode)
	}
}
