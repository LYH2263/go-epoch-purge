package epochpurge
func Purge(files map[int]string, minAlive int) []int {
	var removed []int
	for ep := range files {
		if ep <= minAlive { removed = append(removed, ep) }
	}
	return removed
}
