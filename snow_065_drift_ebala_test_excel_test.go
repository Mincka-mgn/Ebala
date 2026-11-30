//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"strings"
	"testing"
)

func Test065ParapetExcelGrid(t *testing.T) {
	s := sampleSnow("parapet")
	s.Span = 90
	s.Width = 1
	s.Ground = 1.5
	s.H = 2
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	nodes := snowExcelSampleNodes(out)
	if len(nodes) != 4 || !strings.Contains(nodes[1], "16") || !strings.Contains(nodes[2], "$B$15") {
		t.Fatalf("bad nodes %v", nodes)
	}
	for i, c := range out.Cases {
		data := snowExcelVariantDataWithStatus(out, c, i, "Да")
		if !strings.Contains(data, "*16/16") {
			t.Fatal("missing exact grid boundary")
		}
		if strings.Contains(c.Title, "Дополнительная проверка") {
			f, _ := snowExcelMuFormula(out, c, SnowInterval{}, 5)
			if !strings.Contains(f, "SQRT") || !strings.Contains(f, "MIN(8,") {
				t.Fatalf("wrong B.8 expression %s", f)
			}
		}
	}
}
