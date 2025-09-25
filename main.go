package main

import (
	"log"

	"github.com/example/typoshield/internal/core"
	"github.com/example/typoshield/internal/inventory"
	"github.com/example/typoshield/plugins/npm"
	"github.com/example/typoshield/plugins/pypi"
)

func main() {
	inv, err := inventory.New("internal_packages.txt")
	if err != nil {
		log.Fatalf("inventory: %v", err)
	}

	fetcher := core.NewFetcher()
	// Example packages. In real setup, fetch from registry APIs
	fetcher.Register(npm.New([]string{"express", "internalpackage", "pypl"}))
	fetcher.Register(pypi.New([]string{"numpy", "internalutils", "internlutils"}))

	external, err := fetcher.Fetch()
	if err != nil {
		log.Fatalf("fetch: %v", err)
	}

	similar := core.Detect(inv.List(), external, 0.9)
	core.HandleAlerts(similar)
}
