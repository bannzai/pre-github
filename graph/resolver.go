// Package graph holds the GraphQL schema, the code gqlgen generates from it, and the resolvers.
package graph

//go:generate go tool gqlgen generate

// Resolver is the root that gqlgen attaches the resolvers of every schema file to.
type Resolver struct{}
