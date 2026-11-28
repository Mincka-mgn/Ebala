package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestProjectWorkingSnapshotKeepsItsOwnBlock(t *testing.T) {
	p := initialProject()
	first := p.putSnowCalc(0, SnowCalc{Span: 12})
	last := p.putSnowCalc(0, SnowCalc{Span: 22})
	p.SnowCalc = nil

	path := filepath.Join(t.TempDir(), "case.json")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	reopened, err := LoadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	id, _, _ := reopened.currentReportBlockIDs()
	if id != 0 {
		t.Fatalf("blank draft attached to block %d", id)
	}
	newID := reopened.putSnowCalc(id, SnowCalc{Span: 32})
	if newID == last || len(reopened.SavedBlocks) != 3 || reopened.SavedBlocks[1].Snow.Span != 22 {
		t.Fatal("new calculation overwrote a saved roof")
	}

	reopened.SnowCalc = reopened.SavedBlocks[0].Snow
	if id, _, _ = reopened.currentReportBlockIDs(); id != first {
		t.Fatalf("working calculation attached to %d, want %d", id, first)
	}
}

func TestProjectOrdinaryOpenRejectsExperimentalSavedCalculation(t *testing.T) {
	p := initialProject()
	p.putSnowCalc(0, SnowCalc{RoofAssembly: &SnowRoofAssembly{}})
	p.SnowCalc = nil
	if projectCanOpen(p, false) == nil || projectCanOpen(p, true) != nil {
		t.Fatal("experimental calculation has incorrect open permissions")
	}
}

func TestProjectSaveReplacementKeepsPreviousFileOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "case.json")
	p := initialProject()
	p.Site.Place = "Первый"
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	p.Site.Place = "Второй"
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	p.Wind.W0 = math.NaN()
	if err := p.Save(path); err == nil {
		t.Fatal("non-finite value serialized")
	}
	got, err := LoadProject(path)
	if err != nil || got.Site.Place != "Второй" {
		t.Fatalf("previous file lost after error: %v, %q", err, got.Site.Place)
	}
	items, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(items) != 1 {
		t.Fatalf("leftover temporary files: %v, %v", items, err)
	}
}
