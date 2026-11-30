package main

import (
	"path/filepath"
	"testing"
)

func Test041BlocksCanRepeatMoveDeleteAndPersist(t *testing.T) {
	p := initialProject()
	a := p.addBlock(SavedReportBlock{Kind: "snow", Title: "Двускатная крыша"})
	b := p.addBlock(SavedReportBlock{Kind: "snow", Title: "Свод"})
	c := p.addBlock(SavedReportBlock{Kind: "ice", Title: "Трос"})
	if !p.moveBlock(b, -1) || p.SavedBlocks[0].ID != b {
		t.Fatal("cannot reorder snow blocks")
	}
	if p.moveBlock(c, -1) {
		t.Fatal("moved across groups")
	}
	if !p.removeBlock(a) || len(p.SavedBlocks) != 2 {
		t.Fatal("cannot remove")
	}
	f := filepath.Join(t.TempDir(), "project.json")
	if err := p.Save(f); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadProject(f)
	if err != nil || len(loaded.SavedBlocks) != 2 || loaded.SavedBlocks[0].Title != "Свод" {
		t.Fatalf("project did not persist: %v %+v", err, loaded.SavedBlocks)
	}
}

func Test041Mu2DoesNotRequireNarrativeSource(t *testing.T) {
	s := IceLoadCalc{Region: "III", BaseMM: 10, Shape: "surface_study", Mu2: 0.6, HeightStart: 5, HeightEnd: 50, HeightStep: 5, HighZone: "ordinary"}
	if _, err := IceCompute(s); err != nil {
		t.Fatalf("user-specified mu2 is a valid calculation input without a separate source description: %v", err)
	}
}
