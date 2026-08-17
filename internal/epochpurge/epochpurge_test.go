package epochpurge_test
import ("testing"; "github.com/LYH2263/go-epoch-purge/internal/epochpurge")
func TestPurgeKeepsActive(t *testing.T) {
	files := map[int]string{1: "a", 2: "b", 3: "c"}
	rem := epochpurge.Purge(files, 2)
	for _, ep := range rem { if ep >= 2 { t.Fatalf("removed active %d", ep) } }
}
