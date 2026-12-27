package scenario_test

import (
	"bufio"
	"errors"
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

// newCommand builds cmd/pre-github and returns it, not started, with the given arguments.
func newCommand(t *testing.T, arguments ...string) *exec.Cmd {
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
	return exec.Command(executable, arguments...)
}

// startCommand runs the command on a free loopback port. It returns the running command, the address the command
// reports in its log, and the rest of the log. The command is killed when the test ends, if it is still running.
func startCommand(t *testing.T) (command *exec.Cmd, address string, log *bufio.Reader) {
	t.Helper()
	command = newCommand(t, "-addr", "127.0.0.1:0")
	stderr, err := command.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = command.Process.Kill()
		// Reaps the process. It only returns an error when waitForExit has done so already.
		_ = command.Wait()
	})
	log = bufio.NewReader(stderr)
	line, err := log.ReadString('\n')
	if err != nil {
		t.Fatalf("reading the first log line: %v", err)
	}
	_, address, found := strings.Cut(strings.TrimSpace(line), "listening on ")
	if !found {
		t.Fatalf("first log line has no address: %q", line)
	}
	if strings.HasSuffix(address, ":8080") {
		t.Fatalf("-addr was ignored: listening on the default port, %s", address)
	}
	return command, address, log
}

// waitForExit returns the rest of the log and what Wait returned once the command has ended. The test fails if that
// takes longer than commandDeadline.
func waitForExit(t *testing.T, command *exec.Cmd, log *bufio.Reader) (logText string, exitErr error) {
	t.Helper()
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		// Wait closes the pipe, so the log has to be read first. A read error leaves the log short, which the callers
		// that look at it notice.
		remainingLog, _ := io.ReadAll(log)
		logText, exitErr = string(remainingLog), command.Wait()
	}()
	select {
	case <-exited:
		return logText, exitErr
	case <-time.After(commandDeadline):
		t.Fatal("the command did not exit")
		return "", nil
	}
}

// dial connects to address. Reads and writes on the connection fail after commandDeadline.
func dial(t *testing.T, address string) net.Conn {
	t.Helper()
	connection, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	if err := connection.SetDeadline(time.Now().Add(commandDeadline)); err != nil {
		t.Fatal(err)
	}
	return connection
}

// healthBody is the request body of the health query.
const healthBody = `{"query":"{ health }"}`

// startHealthRequest sends a health query without its body and returns once the server is waiting for the body, so
// that the request is in progress. The client finishes it by writing healthBody to the connection.
func startHealthRequest(t *testing.T, address string) (connection net.Conn, reader *bufio.Reader) {
	t.Helper()
	connection = dial(t, address)
	if _, err := fmt.Fprintf(connection, "POST /api/graphql HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nContent-Length: %d\r\nExpect: 100-continue\r\n\r\n", address, len(healthBody)); err != nil {
		t.Fatal(err)
	}
	// net/http sends "100 Continue" when the handler starts reading the body.
	reader = bufio.NewReader(connection)
	if line, err := reader.ReadString('\n'); err != nil || !strings.HasPrefix(line, "HTTP/1.1 100 ") {
		t.Fatalf("waiting for 100 Continue: %q, %v", line, err)
	}
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	return connection, reader
}

// An operator stops the command, from a container platform (SIGTERM) or with Ctrl-C (interrupt), while a client is in
// the middle of a request: new connections are refused, the client still gets its answer, and the exit status is 0.
func TestOperatorStopsCommandDuringRequest(t *testing.T) {
	t.Parallel()
	for name, stopSignal := range map[string]os.Signal{"SIGTERM": syscall.SIGTERM, "interrupt": os.Interrupt} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			command, address, log := startCommand(t)
			requireHealthy(t, "http://"+address)
			connection, reader := startHealthRequest(t, address)

			if err := command.Process.Signal(stopSignal); err != nil {
				t.Fatal(err)
			}
			// The listener closes within milliseconds of the signal, so a longer pause would only slow the test down.
			for deadline := time.Now().Add(commandDeadline); ; time.Sleep(10 * time.Millisecond) {
				probe, err := net.Dial("tcp", address)
				if err != nil {
					break
				}
				probe.Close()
				if time.Now().After(deadline) {
					t.Fatal("still accepts connections after the signal")
				}
			}

			if _, err := io.WriteString(connection, healthBody); err != nil {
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
			if logText, err := waitForExit(t, command, log); err != nil {
				t.Fatalf("the command did not exit with status 0: %v\n%s", err, logText)
			}
		})
	}
}

// An operator stops the command while a client never finishes its request: the command does not wait forever, and it
// ends with a failure status because a request was cut off. It gives the request the promised 8 seconds, and is gone
// before "docker stop" would kill it after 10.
func TestOperatorStopsCommandDespiteStuckRequest(t *testing.T) {
	t.Parallel()
	command, address, log := startCommand(t)
	startHealthRequest(t, address)

	stopRequestedAt := time.Now()
	if err := command.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	logText, err := waitForExit(t, command, log)
	if waited := time.Since(stopRequestedAt); waited < 8*time.Second || waited >= 10*time.Second {
		t.Errorf("the command ended %v after the signal, want 8 to 10 seconds", waited)
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("want exit status 1, got %v\n%s", err, logText)
	}
	if !strings.Contains(logText, "context deadline exceeded") {
		t.Fatalf("the log does not say that the time to stop ran out: %q", logText)
	}
}

// A client that stops sending is disconnected, wherever it stops, and others are still served.
func TestServerDisconnectsSilentClient(t *testing.T) {
	t.Parallel()
	_, address, _ := startCommand(t)
	for name, silence := range map[string]struct {
		// begin connects and sends what the client sends before it falls silent.
		begin func(t *testing.T) (net.Conn, *bufio.Reader)
		// limit is how long the server waits.
		limit time.Duration
	}{
		"unfinished headers": {func(t *testing.T) (net.Conn, *bufio.Reader) {
			connection := dial(t, address)
			if _, err := io.WriteString(connection, "POST /api/graphql HTTP/1.1\r\nHost: "); err != nil {
				t.Fatal(err)
			}
			return connection, bufio.NewReader(connection)
		}, 10 * time.Second},
		"unfinished body": {func(t *testing.T) (net.Conn, *bufio.Reader) {
			return startHealthRequest(t, address)
		}, 30 * time.Second},
		"after an answer": {func(t *testing.T) (net.Conn, *bufio.Reader) {
			connection, reader := startHealthRequest(t, address)
			if _, err := io.WriteString(connection, healthBody); err != nil {
				t.Fatal(err)
			}
			response, err := http.ReadResponse(reader, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if _, err := io.Copy(io.Discard, response.Body); err != nil {
				t.Fatal(err)
			}
			return connection, reader
		}, 30 * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			startedAt := time.Now()
			connection, reader := silence.begin(t)
			if err := connection.SetDeadline(startedAt.Add(silence.limit + commandDeadline)); err != nil {
				t.Fatal(err)
			}
			if received, err := io.ReadAll(reader); err != nil {
				t.Fatalf("the connection was not closed by the server: %v, received %q", err, received)
			}
			// The upper bound leaves two seconds for a slow machine.
			if waited := time.Since(startedAt); waited < silence.limit || waited >= silence.limit+2*time.Second {
				t.Errorf("the connection was closed after %v, want %v", waited, silence.limit)
			}
			requireHealthy(t, "http://"+address)
		})
	}
}

// An operator starts a second command on an address that is taken: it ends with a failure status and says why, and
// the first one keeps running.
func TestOperatorStartsCommandOnTakenAddress(t *testing.T) {
	t.Parallel()
	_, address, _ := startCommand(t)
	output, err := newCommand(t, "-addr", address).CombinedOutput()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("want exit status 1, got %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "address already in use") {
		t.Fatalf("the output does not say that the address is taken: %s", output)
	}
	requireHealthy(t, "http://"+address)
}

// An operator reads the help and sees that, without -addr, only this machine can connect. The help is used because the
// default port may be taken on the machine that runs the tests.
func TestOperatorSeesLoopbackDefaultInHelp(t *testing.T) {
	t.Parallel()
	output, err := newCommand(t, "-help").CombinedOutput()
	if err != nil {
		t.Fatalf("-help: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), `(default "127.0.0.1:8080")`) {
		t.Fatalf("the help does not show the loopback default: %s", output)
	}
}
