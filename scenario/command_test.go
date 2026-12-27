package scenario_test

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// commandDeadline is how long the command may take for each step the test waits for. It is longer than the time the
// server gives requests in flight when it stops, so reaching it means that the command hangs.
const commandDeadline = 15 * time.Second

// startCommand builds cmd/pre-github, runs it on a free loopback port, and returns the running command and the
// address it reports in its log. The command is killed when the test ends, if it is still running.
func startCommand(t *testing.T) (command *exec.Cmd, address string) {
	t.Helper()
	// go test reuses a cached result unless a package it imports or a file it reads changed, and a separate go build is
	// neither. Reading the directory makes a change of the command run this test again (see "go help test").
	if _, err := os.ReadDir("../cmd/pre-github"); err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(t.TempDir(), "pre-github")
	if output, err := exec.Command("go", "build", "-o", executable, "../cmd/pre-github").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
	command = exec.Command(executable, "-addr", "127.0.0.1:0")
	log, err := command.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = command.Process.Kill() })
	line, err := bufio.NewReader(log).ReadString('\n')
	if err != nil {
		t.Fatalf("reading the first log line: %v", err)
	}
	_, address, found := strings.Cut(strings.TrimSpace(line), "listening on ")
	if !found {
		t.Fatalf("first log line has no address: %q", line)
	}
	return command, address
}

// An operator runs the command and stops it with SIGTERM while a client is in the middle of a request: new
// connections are refused, the client still gets its answer, and the command exits with status 0.
func TestOperatorStopsCommandDuringRequest(t *testing.T) {
	command, address := startCommand(t)
	requireHealthy(t, "http://"+address)

	connection, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if err := connection.SetDeadline(time.Now().Add(commandDeadline)); err != nil {
		t.Fatal(err)
	}
	const body = `{"query":"{ health }"}`
	fmt.Fprintf(connection, "POST /api/graphql HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nContent-Length: %d\r\nExpect: 100-continue\r\n\r\n", address, len(body))
	// "100 Continue" is sent when the handler starts reading the body, so the request is in progress from here on.
	reader := bufio.NewReader(connection)
	if line, err := reader.ReadString('\n'); err != nil || !strings.HasPrefix(line, "HTTP/1.1 100 ") {
		t.Fatalf("waiting for 100 Continue: %q, %v", line, err)
	}
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}

	if err := command.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(commandDeadline); ; time.Sleep(10 * time.Millisecond) {
		probe, err := net.Dial("tcp", address)
		if err != nil {
			break
		}
		probe.Close()
		if time.Now().After(deadline) {
			t.Fatal("still accepts connections after SIGTERM")
		}
	}

	if _, err := io.WriteString(connection, body); err != nil {
		t.Fatal(err)
	}
	response, err := http.ReadResponse(reader, nil)
	if err != nil {
		t.Fatalf("the request in progress got no answer: %v", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || decode(t, responseBody).Data["health"] != "ok" {
		t.Fatalf("the request in progress: status %d, body %s", response.StatusCode, responseBody)
	}

	exitResult := make(chan error, 1)
	go func() { exitResult <- command.Wait() }()
	select {
	case err := <-exitResult:
		if err != nil {
			t.Fatalf("the command did not exit with status 0: %v", err)
		}
	case <-time.After(commandDeadline):
		t.Fatal("the command did not exit after SIGTERM")
	}
}
