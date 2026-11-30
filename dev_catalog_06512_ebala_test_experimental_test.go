//go:build ebala_test_experimental && ebala_dev

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"strings"
	"testing"
)

func Test06512TestCatalogDeferredExperimental(t *testing.T) {
	c := devTestCounters{}
	shapes := []string{"flat", "mono", "gable", "vault", "skylight", "cone", "dome", "multi_gable", "multi_vault", "shed", "parapet", "double_step", "hanging", "superstructure", "snow_slide"}
	keys := map[string]int{"wind/building": 3, "wind/free_wall": 3, "ice/round": 3, "ice/round_wire": 3, "ice/surface_small": 3, "ice/surface_study": 3, "weight": 3}
	for _, shape := range shapes {
		keys["snow/"+shape+"/none"] = devSnowTestCount(shape)
		if len(devTestCatalog[shape]) != devSnowTestCount(shape) {
			t.Fatal(shape, "catalog count")
		}
		for _, right := range []string{"flat", "mono", "gable", "vault", "skylight"} {
			a, b := devSnowTypes(shape, right)
			if b != "none" {
				keys["snow/"+a+"/"+b] = devSnowTestCount(a)
			}
		}
	}
	for key, count := range keys {
		titles := devTestTitles(key, count)
		if len(titles) != count+1 || titles[count] != "Случайный тест" {
			t.Fatal(key, titles)
		}
		for i := 0; i < count; i++ {
			if !strings.HasPrefix(titles[i], devTestShort(i+1, count)+" — ") {
				t.Fatal(key, i, titles[i])
			}
		}
		if c.nextChoice(key, count) != 1 {
			t.Fatal(key, "initial")
		}
		c.choose(key, count, count)
		if c.nextChoice(key, count) != count || c.takeChoice(key, count) != count {
			t.Fatal(key, "manual selection")
		}
		for i := 0; i < 5; i++ {
			if c.takeChoice(key, count) != count+1 || c.nextChoice(key, count) != count+1 {
				t.Fatal(key, "random must remain selected")
			}
		}
		c.choose(key, 1, count)
		if c.takeChoice(key, count) != 1 || c.nextChoice(key, count) != 2 {
			t.Fatal(key, "repeat")
		}
	}
	for key, count := range keys {
		if c.nextChoice(key, count) != 2 {
			t.Fatal(key, "independent")
		}
	}
	if len(devTestCatalog) != 22 {
		t.Fatal("catalog groups", len(devTestCatalog))
	}
	total := 0
	for _, items := range devTestCatalog {
		total += len(items)
	}
	if total != 93 {
		t.Fatal("catalog entries", total)
	}
}
