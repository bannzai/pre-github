// Command pre-github runs the Go server until it receives an interrupt or SIGTERM.
package main

import (
	"context"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/bannzai/pre-github/server"
)

func main() {
	// Loopback only by default, because the server has no authentication yet. The port is the one container platforms
	// such as Cloud Run send requests to by default (https://docs.cloud.google.com/run/docs/container-contract), so
	// a container only has to change the host.
	address := flag.String("addr", "127.0.0.1:8080", "TCP address to listen on")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listener, err := net.Listen("tcp", *address)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", listener.Addr())
	if err := server.Serve(ctx, listener); err != nil {
		log.Fatal(err)
	}
}
