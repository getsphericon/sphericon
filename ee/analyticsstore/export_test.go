package analyticsstore

// OpenFiles is how many Workspaces' files the store has attached now.
func (s *Store) OpenFiles() int { return s.files.openCount() }

// PeakOpenFiles is the most files the store has had attached at once.
func (s *Store) PeakOpenFiles() int { return s.files.peakCount() }
