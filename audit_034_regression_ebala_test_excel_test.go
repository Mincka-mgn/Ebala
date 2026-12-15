//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"io"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func TestAudit034A01ExcelAndGoPairedDeferredExcel(t *testing.T) {
	s := auditedSnow()
	s.WarmRoof = true
	s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 18, Width: 24, Angle: 5, Rise: s.Rise, RoofHeight: 10, WarmRoof: false}
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	if out.CE != 1 || out.CT != 1 || math.Abs(out.Q(1)-2) > 1e-10 {
		t.Fatalf("A01 core mismatch ce=%v ct=%v q=%v", out.CE, out.CT, out.Q(1))
	}
	fn := filepath.Join(t.TempDir(), "two_roofs.xlsx")
	if err = ExportSnowExcel(out, fn); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(fn)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	found := false
	for _, f := range z.File {
		if !strings.Contains(f.Name, "worksheets/snow") {
			continue
		}
		rc, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		content, e := io.ReadAll(rc)
		rc.Close()
		if e != nil {
			t.Fatal(e)
		}
		x := string(content)
		if strings.Contains(x, "На этом листе вычисляются коэффициенты ce") {
			found = true
			if !strings.Contains(x, "Исходные данные") || !strings.Contains(x, "Таблица 11.2") || !strings.Contains(x, "Таблица 10.2") {
				t.Fatalf("A01: Excel ce/ct must compute from source cells and SP tables: %s", f.Name)
			}
		}
	}
	if !found {
		t.Fatal("coefficient sheet not found")
	}
}
