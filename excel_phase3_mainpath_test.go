package main

import (
	"testing"
)

// Main-window XLSX export must use the same accepted locality inputs as the
// temporary-loads window. Previously selectedReport did not carry Site at all.
func TestExcelPhase3MainWindowRetainsLocalitySnapshot(t *testing.T) {
	p := Project{Site: Site{Region: "=Ставрополь", SnowZone: "IV", ClimateJanuary: -12, ClimateJanuarySet: true},
		SavedBlocks: []SavedReportBlock{{ID: 1, Kind: "weight", Title: "Постоянная нагрузка", Weight: &ProjectWeightLine{Name: "Слой", Norm: 1.2, Gamma: 1.1, Design: 1.32}}}}
	report := p.selectedReport()
	if report.Site == nil || report.Site.SnowZone != "IV" || report.Site.ClimateJanuary != -12 {
		t.Fatal("main-window report dropped the accepted locality inputs")
	}
	// Changing project site after creating the report must not modify its
	// accepted source snapshot.
	p.Site.SnowZone = "I"
	if report.Site.SnowZone != "IV" {
		t.Fatal("locality source is not a stable snapshot")
	}
}

// An accepted locality is not itself a complete load report. The separate
// locality export handles that use case and general report stays nonempty.
