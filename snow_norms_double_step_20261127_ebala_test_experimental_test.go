//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNorms20261127DoubleStepIntegrated(t *testing.T) {
	p := func(l, z float64) SnowRoofPart {
		return SnowRoofPart{Shape: "flat", Span: l, Width: 30, EdgeLevel: z, RoofHeight: z, SlopeMode: "angle"}
	}
	for _, v := range []struct {
		l, h1, h2 float64
		local     bool
	}{{40, 3, 4, true}, {18, 3, 4, true}, {3, 6, 6, true}, {24, .25, 2, true}, {24, .25, .25, false}} {
		s := defaultSnowCalc()
		s.Shape = "double_step"
		s.Ground = 2
		s.DoubleStep = &SnowDoubleStep{Left: p(24, 8+v.h1), Middle: p(v.l, 8), Right: p(30, 8+v.h2)}
		a, e := SnowCompute(s)
		if e != nil {
			t.Fatal(v, e)
		}
		n := 0
		groups := map[string]int{}
		for _, c := range a.Cases {
			if c.RoofGroup == "" || c.LocalRoof == nil {
				t.Fatal("missing roof group")
			}
			groups[c.RoofGroup]++
			if snowB9IsLocal(c) {
				n++
				normsNear(t, c.Intervals[0].X1, 0)
				normsNear(t, c.Intervals[len(c.Intervals)-1].X2, v.l)
				if v.h1 >= 1 && v.h2 >= 1 && v.l >= 30 {
					normsNear(t, c.Intervals[0].Mu, 3)
					normsNear(t, c.Intervals[len(c.Intervals)-1].endMu(), 4)
				}
			}
		}
		if len(groups) != 3 || (n == 1) != v.local {
			t.Fatal(groups, n, v)
		}
		if !v.local {
			continue
		}
		raw, e := json.Marshal(a)
		if e != nil {
			t.Fatal(e)
		}
		var b SnowCalc
		if e = json.Unmarshal(raw, &b); e != nil {
			t.Fatal(e)
		}
		if b.DoubleStep == nil || !snowB9IsLocal(b.Cases[len(b.Cases)-1]) {
			t.Fatal("persistence")
		}
		if v.l != 18 {
			continue
		}
		dir := t.TempDir()
		if p := os.Getenv("EBALA_NORMS_WORD"); p != "" {
			dir = p
			if e = os.MkdirAll(dir, 0755); e != nil {
				t.Fatal(e)
			}
		}
		for _, m := range []wordReportMode{wordReportBrief, wordReportFull} {
			path := filepath.Join(dir, fmt.Sprintf("double_step_%v.docx", m))
			if e = ExportSnowWordMode(a, path, m); e != nil {
				t.Fatal(e)
			}
			xml := normsDocXML(t, path)
			for _, str := range []string{snowDoubleStepRule, "Левое верхнее покрытие", "Правое верхнее покрытие", "Пониженное покрытие", "Местная нагрузка двух перепадов", "b₃=b₁+b₂−l₃"} {
				if !strings.Contains(xml, str) {
					t.Fatal("missing report text", str)
				}
			}
		}
	}
}
