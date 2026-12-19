package migrator

import "fmt"

// State describes the migration revision recorded in the database.
type State struct {
	Applied  bool
	Revision uint
	Dirty    bool
}

// String formats state for CLI output.
func (s State) String() string {
	if !s.Applied {
		return "version: none"
	}
	return fmt.Sprintf("version: %d dirty: %v", s.Revision, s.Dirty)
}
