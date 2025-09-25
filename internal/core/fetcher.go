package core

// Plugin defines a registry plugin.
type Plugin interface {
	// Name returns plugin name
	Name() string
	// Fetch returns list of packages from the registry
	Fetch() ([]string, error)
}

// Fetcher queries all registered plugins for packages.
type Fetcher struct {
	plugins []Plugin
}

// NewFetcher creates a new fetcher
func NewFetcher() *Fetcher {
	return &Fetcher{}
}

// Register adds a plugin
func (f *Fetcher) Register(p Plugin) {
	f.plugins = append(f.plugins, p)
}

// Fetch aggregates packages from all plugins
func (f *Fetcher) Fetch() ([]string, error) {
	var result []string
	for _, p := range f.plugins {
		pkgs, err := p.Fetch()
		if err != nil {
			return nil, err
		}
		result = append(result, pkgs...)
	}
	return result, nil
}
