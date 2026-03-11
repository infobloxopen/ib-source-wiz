package resources

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/message"
	"github.com/cloudquery/plugin-sdk/v4/schema"
)

// Querier abstracts the Wiz GraphQL client for testability.
type Querier interface {
	Query(ctx context.Context, query string, variables map[string]any) ([]byte, error)
	PageSize() int
	ProjectIDs() []string
	GetStateKey(ctx context.Context, key string) (string, error)
	SetStateKey(ctx context.Context, key string, value string) error
}

// ResolverFunc is the function signature for table resolvers.
type ResolverFunc func(ctx context.Context, querier Querier, table *schema.Table, res chan<- message.SyncMessage) error

var resolvers = map[string]ResolverFunc{}

func registerResolver(name string, fn ResolverFunc) {
	resolvers[name] = fn
}

// GetResolver returns the resolver for a given table name.
// The returned function is typed for the client package to call.
// It takes an interface{} for the querier to avoid circular imports.
func GetResolver(name string) func(ctx context.Context, querier any, table *schema.Table, res chan<- message.SyncMessage) error {
	fn, ok := resolvers[name]
	if !ok {
		return nil
	}
	return func(ctx context.Context, querier any, table *schema.Table, res chan<- message.SyncMessage) error {
		q, ok := querier.(Querier)
		if !ok {
			return nil
		}
		return fn(ctx, q, table, res)
	}
}
