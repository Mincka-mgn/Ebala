//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func Test044NamedWeightBlocksAndIndependentCopiesDeferredExcel(t *testing.T) {
	p := initialProject()
	floor := WeightCalc{Name: "Конструкция пола", Rows: []WeightRow{
		{Name: "Плиты", Kind: "direct", GNorm: 290, Gamma: 1.1},
		{Name: "Стяжка", Kind: "direct", GNorm: 76, Gamma: 1.3}}}
	roof := WeightCalc{Name: "Утеплённая кровля", Rows: []WeightRow{
		{Name: "Утеплитель", Kind: "direct", GNorm: 8, Gamma: 1.2}}}
	id := p.putWeightCalc(0, floor)
	p.putWeightCalc(0, roof)
	// Deliberately edit original memory after saving to verify snapshots are isolated.
	floor.Rows[0].GNorm = 9999
	if p.SavedBlocks[0].WeightCalc.Rows[0].GNorm != 290 {
		t.Fatal("stored weight shares mutable layer slice")
	}
	if p.SavedBlocks[0].Title != "Конструкция пола" || p.SavedBlocks[1].Title != "Утеплённая кровля" {
		t.Fatal("wrong default names")
	}
	p.renameBlock(id, "Перекрытие второго этажа")
	if p.SavedBlocks[0].WeightCalc.Name != "Перекрытие второго этажа" {
		t.Fatal("rename did not sync construction name")
	}
	r := p.selectedReport()
	if len(r.WeightBlocks) != 2 || r.WeightBlocks[0].Title != "Перекрытие второго этажа" || len(r.WeightBlocks[0].Rows) != 2 {
		t.Fatalf("lost separate takeoffs: %+v", r.WeightBlocks)
	}
	if diff := (r.WeightBlocks[0].Rows[0].Norm + r.WeightBlocks[0].Rows[1].Norm) - kgfM2ToKpa(366); math.Abs(diff) > 1e-9 {
		t.Fatal("normative subtotal")
	}
	dir := t.TempDir()
	word := filepath.Join(dir, "report.docx")
	excel := filepath.Join(dir, "report.xlsx")
	if err := exportTempWord(r, word); err != nil {
		t.Fatal(err)
	}
	if err := exportTempExcel(r, excel); err != nil {
		t.Fatal(err)
	}
	w := zipDocumentPart(t, word, "word/document.xml")
	x := zipDocumentPart(t, excel, "xl/worksheets/sheet1.xml")
	for _, name := range []string{"Перекрытие второго этажа", "Утеплённая кровля", "ИТОГО"} {
		if !strings.Contains(w, name) || !strings.Contains(x, name) {
			t.Fatalf("missing %s in group exports", name)
		}
	}
	if strings.Count(w, "ИТОГО") != 2 || strings.Count(x, "ИТОГО") != 2 {
		t.Fatal("each construction must have an independent subtotal")
	}
	if !strings.Contains(w, `<w:cantSplit/>`) || !strings.Contains(w, `<w:keepNext/>`) || !strings.Contains(w, `<w:tblHeader`) {
		t.Fatal("Word page-break controls missing")
	}
}
