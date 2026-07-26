package main

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
)

// version is the released provider version. GoReleaser overwrites it at build
// time (-X main.version={{.Version}}); a locally built binary keeps "dev".
var version = "dev"

func main() {
	plugin.Serve(&plugin.ServeOpts{
		ProviderFunc: Provider,
	})
}
