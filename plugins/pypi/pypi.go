package pypi

import "github.com/example/typoshield/internal/core"

// New creates a new PyPI plugin
func New(packages []string) core.Plugin {
	return &pypiPlugin{packages: packages}
}

type pypiPlugin struct {
	packages []string
}

func (p *pypiPlugin) Name() string { return "pypi" }

func (p *pypiPlugin) Fetch() ([]string, error) {
	// TODO: fetch from real PyPI registry
	return p.packages, nil
}
