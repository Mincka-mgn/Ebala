//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"testing"
)

func TestNorms20261127B9(t *testing.T) {
	left := snowB8Result{applicable: true, b: 6, peak: 3}
	right := snowB8Result{applicable: true, b: 5, peak: 2.5}
	a, e := snowB9Merge(8, .4, left, right)
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, a.overlap, 3)
	normsNear(t, a.leftAtOverlap, 1.6)
	normsNear(t, a.rightAtOverlap, 1.58)
	if a.envelope || len(a.intervals) != 3 {
		t.Fatal(a)
	}
	normsNear(t, a.intervals[1].X1, 3)
	normsNear(t, a.intervals[1].X2, 6)
	normsNear(t, a.intervals[1].Mu, 1.6)
	normsNear(t, a.intervals[1].endMu(), 1.58)
	for _, l := range []float64{11, 14} {
		v, e := snowB9Merge(l, .4, left, right)
		if e != nil {
			t.Fatal(e)
		}
		if v.envelope || v.overlap > 0 {
			t.Fatal(v)
		}
		if l > 11 {
			normsNear(t, v.intervals[1].Mu, .2)
		}
	}
	left.b = 12
	a, e = snowB9Merge(8, .4, left, right)
	if e != nil || !a.envelope {
		t.Fatal(e, a)
	}
	for _, x := range []float64{.1, 2, 4, 6, 7.9} {
		l := left.peak + (.2-left.peak)*x/12
		r := .2
		if 8-x < 5 {
			r = right.peak + (.2-right.peak)*(8-x)/5
		}
		want := l
		if r > l {
			want = r
		}
		qaRoofMu(t, SnowCase{Intervals: a.intervals}, x, want)
	}
	right.applicable = false
	a, e = snowB9Merge(15, .4, left, right)
	if e != nil || len(a.intervals) != 2 {
		t.Fatal(e, a)
	}
	normsNear(t, a.intervals[1].Mu, .2)
}
