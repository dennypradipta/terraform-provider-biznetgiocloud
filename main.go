package main

import (
	"context"
	"flag"
	"log"

	"github.com/dennypradipta/terraform-provider-biznetgiocloud/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// version is set through -ldflags in release builds.
var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider with debugger support (delve)")
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/dennypradipta/biznetgiocloud",
		Debug:   debug,
	}

	if err := providerserver.Serve(context.Background(), provider.New(version), opts); err != nil {
		log.Fatal(err.Error())
	}
}
