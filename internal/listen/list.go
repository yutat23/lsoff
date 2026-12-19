package listen

// List returns native host listeners supplemented with Docker-published ports.
func List() ([]Entry, error) {
	entries, err := listPlatform()
	if err != nil {
		return nil, err
	}
	// Convert each host process's raw start token once here rather than inside
	// each platform lister; Docker rows are added afterward and never carry a
	// start token.
	toTime := startClock()
	for i := range entries {
		if entries[i].Start == 0 {
			continue
		}
		if t, ok := toTime(entries[i].Start); ok {
			entries[i].StartTime = t.UTC()
		}
	}
	entries = listWithDocker(entries)
	Sort(entries)
	return entries, nil
}
