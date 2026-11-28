//go:build ebala_dev

package main

import (
	"math/rand"
	"testing"
)

func Test066PairedExamples(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for _, a := range []string{"flat", "mono", "gable", "vault", "skylight"} {
		for _, b := range []string{"flat", "mono", "gable", "vault", "skylight"} {
			for n := 1; n <= 3; n++ {
				s, _ := devSnowExample(a, b, n, rng)
				if s.RightRoof == nil || s.RightRoof.Width == s.Width {
					t.Fatal(a, b, n, "missing distinct geometry")
				}
				if _, e := SnowCompute(s); e != nil {
					t.Fatal(a, b, n, e)
				}
			}
		}
	}
}
