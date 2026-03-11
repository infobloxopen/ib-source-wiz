package main

import (
	"context"
	"log"

	"github.com/cloudquery/plugin-sdk/v4/serve"
	internalPlugin "github.com/infobloxopen/ibcq-source-wiz/plugin"
)

func main() {
	ctx := context.Background()
	p := serve.Plugin(internalPlugin.Plugin())
	if err := p.Serve(ctx); err != nil {
		log.Fatalf("failed to serve plugin: %v", err)
	}
}
