//go:build windows

package main

import (
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

func Test068CommonPairWordSummary(t *testing.T) {
	s := sampleSnow("gable")
	s.Ground, s.Span, s.Width, s.Angle, s.RoofHeight = 2, 12, 30, 18.435, 10
	s.SlopeMode = "angle"
	s.RightRoof = &SnowRoofPart{Shape: "gable", Span: s.Span, Width: s.Width, Angle: s.Angle, RoofHeight: s.RoofHeight, SlopeMode: "angle"}
	z, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(z.Cases) != 2 {
		t.Fatal("expected 2 complete load cases", len(z.Cases))
	}
	summary := snowLoadSummary0664(z, snowReportViews(z))
	if strings.Contains(summary, "<w:tbl") || !strings.Contains(summary, "Число вариантов снегового загружения: 2.") {
		t.Fatal("empty independent table", summary)
	}
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		p := filepath.Join(t.TempDir(), "pair.docx")
		if e = ExportSnowWordMode(z, p, mode); e != nil {
			t.Fatal(e)
		}
		xml, _ := readSnowWord0655(t, p)
		if strings.Contains(xml, "Число вариантов снегового загружения: 2.") || strings.Contains(xml, "тот же алгоритм") || strings.Contains(xml, "не входят в число независимых загружений") {
			t.Fatal("invalid common pair summary")
		}
	}
}

// Native controls in a hidden test window: exercise the exact production
// geometry resize, the climate-only button and the site-return path.
func Test068SnowNativeInputsAndLayout(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	oldHW, oldControls, oldPages, oldActive, oldBuilding := hwnd, controls, pageControls, activePage, buildingPage
	oldDraft, oldProject, oldTab, oldChanging := snowDraft, project, snowCurrentTab, changingUnits
	oldInputs, oldResults, oldBack := snowInputHandles, snowResultHandles, snowBackButton
	oldGL, oldGK, oldGU := snowGroundFieldLast, snowGroundFieldKpa, snowGroundFieldUnit
	oldSR, oldSG, oldMF, oldMS := snowSiteRegion, snowSiteGround, snowReturnFromMountain, snowBeforeMountainSite
	defer func() {
		hwnd, controls, pageControls, activePage, buildingPage = oldHW, oldControls, oldPages, oldActive, oldBuilding
		snowDraft, project, snowCurrentTab, changingUnits = oldDraft, oldProject, oldTab, oldChanging
		snowInputHandles, snowResultHandles, snowBackButton = oldInputs, oldResults, oldBack
		snowGroundFieldLast, snowGroundFieldKpa, snowGroundFieldUnit = oldGL, oldGK, oldGU
		snowSiteRegion, snowSiteGround, snowReturnFromMountain, snowBeforeMountainSite = oldSR, oldSG, oldMF, oldMS
	}()
	parent, _, _ := pCreate.Call(0, uintptr(unsafe.Pointer(ptr("STATIC"))), uintptr(unsafe.Pointer(ptr("Ebala native QA"))), WS_OVERLAPPEDWINDOW, 0, 0, 1200, 1000, 0, 0, 0, 0)
	if parent == 0 {
		t.Fatal("could not create hidden QA window")
	}
	defer u32.NewProc("DestroyWindow").Call(parent)
	hwnd = parent
	controls = map[int]uintptr{}
	pageControls = map[string][]uintptr{}
	activePage, buildingPage = "snow", "snow"
	snowCurrentTab = 0
	snowDraft = snowBlankDraft()
	project = initialProject()
	buildSnowUI()
	snowFill(snowDraft)
	getRect := u32.NewProc("GetWindowRect")
	overlap := func(a, b tempRect) bool {
		return a.Left < b.Right && b.Left < a.Right && a.Top < b.Bottom && b.Top < a.Bottom
	}
	rect := func(id int) tempRect {
		var r tempRect
		if v, _, _ := getRect.Call(controls[id], uintptr(unsafe.Pointer(&r))); v == 0 {
			t.Fatal("missing native control", id)
		}
		return r
	}
	for _, wh := range [][2]int{{850, 710}, {1000, 850}, {1200, 1000}, {1600, 1000}} {
		tempMoveWindow.Call(parent, 0, 0, uintptr(wh[0]), uintptr(wh[1]), 0)
		snowSetTab(0)
		snowResize()
		a, q := rect(snowSensitive), rect(snowAdditionalQuestion)
		for _, id := range []int{snowTabResults, snowCalcButton, snowSketch, snowZonePlan, snowUnits} {
			if overlap(a, rect(id)) || overlap(q, rect(id)) {
				t.Fatalf("overlap at %v control %d, checkbox=%+v help=%+v other=%+v", wh, id, a, q, rect(id))
			}
		}
		if overlap(a, q) {
			t.Fatal("checkbox/help overlap", wh)
		}
	}
	snowSetSel(snowShape, snowIndex("flat"))
	snowSetSel(snowRoofLShape, 2)
	snowSetSel(snowRoofLMode, 1)
	snowSetSel(snowUnits, 1)
	snowSetSel(snowTerrain, 2)
	snowSetGroundKpa(1.0, "kgf")
	snowBox(snowSensitive, false)
	snowBox(snowExposed, true)
	snowBox(snowRightWarm, true)
	raw := map[int]string{snowRoofHeight: "8,1234", snowSpan: "12,5", snowWidth: "30", snowLongitudinal: "6; 6; 12; 6", snowRoofLLevel: "9,456", snowRoofLSpan: "18,25", snowUpper: "30", snowRoofLValue: "1,2", snowRightLongitudinal: "6; 12; 12", snowRightGap: "0,15", snowGamma: "1,45", snowJanuary: "-12,3", snowWinterWind: "4,7"}
	for id, v := range raw {
		set(id, v)
	}
	snowLayout()
	check := func(stage string) {
		for id, v := range raw {
			if got := get(id); got != v {
				t.Fatalf("%s: field %d changed %q to %q", stage, id, v, got)
			}
		}
		if snowSel(snowShape) != snowIndex("flat") || snowSel(snowRoofLShape) != 2 || snowSel(snowRoofLMode) != 1 || snowSel(snowUnits) != 1 || snowSel(snowTerrain) != 2 || snowIsChecked(snowSensitive) || !snowIsChecked(snowExposed) || !snowIsChecked(snowRightWarm) {
			t.Fatal(stage, "selection/checkbox lost")
		}
	}
	// project.SnowCalc deliberately represents a different old calculated roof.
	old := sampleSnow("gable")
	project.SnowCalc = &old
	project.Site.SnowZone = "IV"
	project.Site.SnowGround = 2
	if !snowAction(snowRestore) {
		t.Fatal("site action not handled")
	}
	check("site button")
	if sg, e := snowReadGroundKpa(); e != nil || math.Abs(sg-2) > 1e-10 {
		t.Fatal("unit conversion", sg, e)
	}
	// Invalid partial raw geometry and a site return cannot be reconstructed
	// from SnowCalc, so this explicitly catches the old full-form refill bug.
	raw[snowRoofLSpan] = ""
	set(snowRoofLSpan, "")
	snowRememberSiteGround()
	project.Site.SnowZone = "III"
	project.Site.SnowGround = 1.5
	refreshClimateUI()
	snowSiteReturned()
	check("return with incomplete draft")
	if sg, e := snowReadGroundKpa(); e != nil || math.Abs(sg-1.5) > 1e-10 {
		t.Fatal("return ground", sg, e)
	}
	snowRememberSiteGround()
	prev := get(snowGround)
	project.Site.SnowZone = ""
	project.Site.SnowGround = 0
	refreshClimateUI()
	snowSiteReturned()
	check("return without locality")
	if get(snowGround) != prev {
		t.Fatal(fmt.Sprintf("ground erased %q -> %q", prev, get(snowGround)))
	}
	snowSetSel(snowRoofLShape, 2)
	set(snowRoofLSpan, "6")
	set(snowRoofLLevel, "10")
	snowSetSel(snowRoofLMode, 0)
	set(snowRoofLValue, "-20,2")
	r, err := snowReadRoofPart(snowRoofLShape, snowRoofLSpan, snowRoofLMode, snowRoofLValue, snowRoofLLevel)
	if err != nil || r.Angle != -20.2 || r.Rise >= 0 {
		t.Fatalf("negative slope: %+v %v", r, err)
	}
	snowSetSel(snowRoofLMode, 1)
	set(snowRoofLValue, "-1,5")
	r, err = snowReadRoofPart(snowRoofLShape, snowRoofLSpan, snowRoofLMode, snowRoofLValue, snowRoofLLevel)
	if err != nil || r.Rise != -1.5 || r.resolvedAngle() >= 0 {
		t.Fatalf("negative rise: %+v %v", r, err)
	}
}
