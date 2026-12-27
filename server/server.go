// Package server exposes the GraphQL schema over HTTP.
package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"github.com/bannzai/pre-github/graph"
)

// graphQLPath is the path of the GraphQL endpoint on GitHub Enterprise Server, which GitHub clients use for hosts
// other than github.com.
// Source: https://docs.github.com/en/enterprise-server@latest/graphql/guides/forming-calls-with-graphql
const graphQLPath = "/api/graphql"

// readHeaderTimeout is how long a client may take to send the request headers. Headers are small, so a client that
// needs longer is broken or is holding the connection open on purpose.
const readHeaderTimeout = 10 * time.Second

// shutdownTimeout is how long requests in flight may take to finish after a stop is requested. `docker stop` kills
// the process 10 seconds after SIGTERM, so the server gives up before that.
// Source: https://docs.docker.com/reference/cli/docker/container/stop/
const shutdownTimeout = 8 * time.Second

// newHandler returns the handler that answers GraphQL requests sent by POST to graphQLPath, and 404 for other paths.
func newHandler() http.Handler {
	graphQL := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}}))
	graphQL.AddTransport(transport.POST{})

	mux := http.NewServeMux()
	mux.Handle(graphQLPath, graphQL)
	return mux
}

// Serve answers requests on listener until ctx is cancelled, then waits up to shutdownTimeout for the requests in
// flight and closes the connections that are left. It closes listener. It returns nil when every request finished
// after ctx was cancelled, and an error when that time ran out or when listener failed before ctx was cancelled.
func Serve(ctx context.Context, listener net.Listener) error {
	httpServer := &http.Server{Handler: newHandler(), ReadHeaderTimeout: readHeaderTimeout}

	serveResult := make(chan error, 1)
	go func() { serveResult <- httpServer.Serve(listener) }()

	select {
	case err := <-serveResult:
		return err
	case <-ctx.Done():
	}

	// ctx is already cancelled here, so the shutdown needs a deadline of its own.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return errors.Join(err, httpServer.Close())
	}
	if err := <-serveResult; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
