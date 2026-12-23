package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/perkolatte/terraform-provider-orbi/internal/provider"
)

// Generate the registry docs from the provider schema + examples/.
// Pinned via @version so it needs no entry in go.mod.
//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@v0.20.1 generate --provider-name orbi

// version is set at build time via -ldflags.
var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run with support for debuggers like delve")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/perkolatte/orbi",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}
