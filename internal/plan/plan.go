package plan

func Plan(source, dest map[string]string) (toCopy, toUpdate, toDelete []string) {
	toCopy = make([]string, 0)
	toUpdate = make([]string, 0)
	toDelete = make([]string, 0)
	for key, srcHash := range source {
		if destHash, exists := dest[key]; !exists {
			toCopy = append(toCopy, key)
		} else if srcHash != destHash {
			toUpdate = append(toUpdate, key)
		}
	}
	for key := range dest {
		if _, exists := source[key]; !exists {
			toDelete = append(toDelete, key)
		}
	}
	return toCopy, toUpdate, toDelete
}
