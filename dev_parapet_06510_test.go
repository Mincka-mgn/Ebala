//go:build ebala_dev

package main

import (
	"math/rand"
	"testing"
)

func Test06510ParapetDemoGeometry(t *testing.T) {
	r := rand.New(rand.NewSource(65))
	for i := 1; i <= 300; i++ {
		s, _ := devSnowExample("parapet", "none", i, r)
		if s.Span >= 24 && s.Width < 3 {
			t.Fatal("demo width", i, s)
		}
	}
}
