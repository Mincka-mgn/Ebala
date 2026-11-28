//go:build ebala_dev

package main

import (
	"math/rand"
	"testing"
)

func Test06511Counters(t *testing.T) {
	c := devTestCounters{}
	keys := []string{"snow/parapet/none", "snow/vault/none", "snow/vault/gable", "wind/building", "wind/free_wall", "ice/round", "ice/surface_study", "weight", "temp20", "temp35", "cranes", "placement"}
	for i := 1; i <= 25; i++ {
		for _, k := range keys {
			want := devTestLabel(i, 3)
			if c.label(k, 3) != want || c.label(k, 3) != want {
				t.Fatal("read mutated", k, i)
			}
			if got := c.take(k); got != i {
				t.Fatal(k, got, i)
			}
			if c.label(k, 3) != devTestLabel(i+1, 3) {
				t.Fatal("next label", k)
			}
		}
	}
	for _, sh := range []string{"parapet", "cone", "dome", "multi_gable", "multi_vault", "shed"} {
		_, r := devSnowTypes(sh, "gable")
		if r != "none" {
			t.Fatal(sh, r)
		}
	}
	r := rand.New(rand.NewSource(11))
	for i := 1; i <= 6; i++ {
		s, n := devSnowExample("vault", "none", i, r)
		if n != 6 {
			t.Fatal(n)
		}
		if _, e := SnowCompute(s); e != nil {
			t.Fatal(i, e)
		}
	}
}
