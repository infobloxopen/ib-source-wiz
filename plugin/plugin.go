package plugin

import (
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/infobloxopen/ibcq-source-wiz/client"
)

var Version = "development"

func Plugin() *plugin.Plugin {
	return plugin.NewPlugin(
		"ibcq-source-wiz",
		Version,
		client.Configure,
	)
}
