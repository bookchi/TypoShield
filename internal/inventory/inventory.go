package inventory

import (
	"bufio"
	"os"
)

// Inventory holds internal package names
type Inventory struct {
	packages map[string]struct{}
}

// New creates a new inventory from a file
func New(file string) (*Inventory, error) {
	inv := &Inventory{packages: make(map[string]struct{})}
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		inv.packages[line] = struct{}{}
	}
	return inv, scanner.Err()
}

// List returns the inventory items
func (i *Inventory) List() []string {
	lst := make([]string, 0, len(i.packages))
	for p := range i.packages {
		lst = append(lst, p)
	}
	return lst
}
