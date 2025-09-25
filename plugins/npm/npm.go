package npm

// Plugin implements core.Plugin interface for NPM

import "github.com/example/typoshield/internal/core"

// New creates a new NPM plugin
func New(packages []string) core.Plugin {
	return &npmPlugin{packages: packages}
}

type npmPlugin struct {
	packages []string
}

func (n *npmPlugin) Name() string { return "npm" }

func (n *npmPlugin) Fetch() ([]string, error) {
	// TODO: fetch from real NPM registry
	return n.packages, nil
}
