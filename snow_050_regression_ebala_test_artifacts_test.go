//go:build ebala_test_artifacts

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func Test050QAExport(t *testing.T) {
	dir := os.Getenv("EBALA_QA_OUT")
	if dir == "" {
		t.Skip("export fixtures on demand")
	}
	if e := os.MkdirAll(dir, 0755); e != nil {
		t.Fatal(e)
	}
	for _, item := range []struct {
		name string
		calc SnowCalc
	}{
		{"sphere_alpha2", snow050Sample()},
		{"sphere_alpha1_strict", func() SnowCalc { s := snow050Sample(); s.SphereStrictFormula = true; return s }()},
		{"dome", func() SnowCalc { s := sampleSnow("dome"); s.Span = 24; s.Rise = 3.5; return s }()},
		{"cone", func() SnowCalc { s := sampleSnow("cone"); s.Angle = 25; return s }()},
	} {
		c, e := SnowCompute(item.calc)
		if e != nil {
			t.Fatalf("%s: %v", item.name, e)
		}
		for ext, fn := range map[string]func(SnowCalc, string) error{"docx": ExportSnowWord, "xlsx": ExportSnowExcel} {
			name := filepath.Join(dir, fmt.Sprintf("%s.%s", item.name, ext))
			if e := fn(c, name); e != nil {
				t.Fatalf("%s: %v", name, e)
			}
		}
	}
}
