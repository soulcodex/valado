package typescript

import (
	"fmt"

	adaptercollector "github.com/soulcodex/valado/internal/adapters/analysis/collector"
)

func compareEntries(logical string, observed []adaptercollector.DirectoryEntry, declared []collectorEntry) error {
	if len(observed) != len(declared) {
		return fmt.Errorf("directory %q changed after observation", logical)
	}
	for index, entry := range observed {
		if entry.Name != declared[index].Name || string(entry.Kind) != declared[index].Type {
			return fmt.Errorf("directory %q changed after observation", logical)
		}
	}
	return nil
}
