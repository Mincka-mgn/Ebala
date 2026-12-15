//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test043PlacementGroupPersistAndOutputDeferredExcel(t *testing.T) {
	p := initialProject()
	cranes := []TempSelection{{Group: "Краны · ручной ввод", Title: "Кран Т", Source: "Задано пользователем", Wheels: []TempWheel{{XMM: 0, PKN: 100, XKnown: true}}}}
	setID := p.putCraneSet(0, cranes)
	for _, span := range []float64{6000, 12000} {
		result, err := CalculateCranePlacements([]float64{span}, []CraneTrain{{Name: "Кран Т", WheelXMM: []float64{0}, ForcesKN: []float64{100}}})
		if err != nil {
			t.Fatal(err)
		}
		id := p.putCranePlacement(0, setID, decimalInput(span/1000, 0), result)
		if !p.renameBlock(id, "Балка "+decimalInput(span/1000, 0)+" м") {
			t.Fatal("rename")
		}
	}
	g := p.craneGroups()
	if len(g) != 1 || len(g[0].Placements) != 2 || g[0].Placements[0].Result.SpansMM[0] != 6000 || g[0].Placements[1].Result.SpansMM[0] != 12000 {
		t.Fatalf("wrong parent/child %+v", g)
	}
	dir := t.TempDir()
	projectFile := filepath.Join(dir, "project.json")
	if err := p.Save(projectFile); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadProject(projectFile)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.craneGroups()) != 1 || len(loaded.craneGroups()[0].Placements) != 2 {
		t.Fatal("lost crane placements in project")
	}
	r := loaded.selectedReport()
	for _, ext := range []string{"docx", "xlsx"} {
		path := filepath.Join(dir, "report."+ext)
		if ext == "docx" {
			err = exportTempWord(r, path)
		} else {
			err = exportTempExcel(r, path)
		}
		if err != nil {
			t.Fatal(err)
		}
		z, e := zip.OpenReader(path)
		if e != nil {
			t.Fatal(e)
		}
		countPNG := 0
		output := ""
		for _, file := range z.File {
			if strings.HasSuffix(file.Name, ".png") {
				countPNG++
			}
			if strings.HasSuffix(file.Name, "document.xml") || strings.HasSuffix(file.Name, "sheet1.xml") {
				reader, e := file.Open()
				if e != nil {
					t.Fatal(e)
				}
				bytes, e := io.ReadAll(reader)
				reader.Close()
				if e != nil {
					t.Fatal(e)
				}
				if e = xml.Unmarshal(bytes, new(interface{})); e != nil {
					t.Fatalf("bad XML: %v", e)
				}
				output += string(bytes)
			}
		}
		z.Close()
		// The Word contains physical placement drawings. The XLSX is
		// intentionally formula-driven and does not duplicate static PNG
		// charts that become stale when the engineer edits source inputs.
		if ext == "docx" && countPNG < 2 {
			t.Fatalf("%s missing placement drawings (%d)", ext, countPNG)
		}
		if !strings.Contains(output, "Балка 6 м") || !strings.Contains(output, "Балка 12 м") {
			t.Fatalf("%s missing child names", ext)
		}
	}
	if err := os.Remove(projectFile); err != nil {
		t.Fatal(err)
	}
	p.removeBlock(setID)
	if len(p.craneGroups()) != 0 || len(p.SavedBlocks) != 0 {
		t.Fatalf("orphan placement found %+v", p.SavedBlocks)
	}
}
