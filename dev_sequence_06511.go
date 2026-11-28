//go:build ebala_dev

package main

// A process-local map stores the number of already generated examples.
// Reading a caption must NEVER mutate the counter.
type devTestCounters map[string]int

func (c devTestCounters) take(key string) int                { c[key]++; return c[key] }
func (c devTestCounters) label(key string, count int) string { return devTestLabel(c[key]+1, count) }
func devSnowTypes(shape, right string) (string, string) {
	switch shape {
	case "flat", "mono", "gable", "vault", "skylight":
		switch right {
		case "flat", "mono", "gable", "vault", "skylight":
			return shape, right
		}
	}
	return shape, "none"
}
func devSnowTestCount(shape string) int {
	switch shape {
	case "parapet":
		return 20
	case "vault", "multi_gable":
		return 6
	case "skylight", "multi_vault":
		return 5
	}
	return 3
}
