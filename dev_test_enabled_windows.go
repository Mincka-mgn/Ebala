//go:build windows && ebala_dev

package main

import (
	"math/rand"
	"strings"
	"time"
)

const devTestEnabled = true

var devSequence = devTestCounters{}
var devRandom = rand.New(rand.NewSource(time.Now().UnixNano()))

func devTestButton(id, x, y, w, h int) { devTestCreate(id, x, y, w, h) }
func devTestNext(id int) int {
	key, count := devTestKey(id)
	return devSequence.takeChoice(key, count)
}
func devSnowKey() (string, string) {
	shape := snowDraft.Shape
	if i := snowSel(snowShape); i >= 0 && i < len(snowKindKeys) {
		shape = snowKindKeys[i]
	}
	right := "none"
	if i := snowSel(snowRoofLShape); i > 0 && i < 6 {
		right = []string{"none", "flat", "mono", "gable", "vault", "skylight"}[i]
	}
	return devSnowTypes(shape, right)
}
func devTestKey(id int) (string, int) {
	switch id {
	case devSnowTest:
		if activePage == "snow" {
			shape, right := devSnowKey()
			return "snow/" + shape + "/" + right, devSnowTestCount(shape)
		}
	case devWindTest:
		if activePage == "wind" {
			return "wind/" + windObjectGeometry(), 3
		}
	case devIceTest:
		if activePage == "ice" {
			return "ice/" + iceShapeKey(get(iceKind)), 3
		}
	case devWeightTest:
		if activePage == "weight" {
			return "weight", 3
		}
	}
	return "", 0
}
func devTestRefreshLabel(id int) { devTestRefreshCombo(id) }
func devTestRefreshAll() {
	for _, id := range []int{devSnowTest, devWindTest, devIceTest, devWeightTest, devTemp20Test, devTemp35Test, devCraneTest, devPlacementTest} {
		devTestRefreshLabel(id)
	}
}
func devTestAction(id int) bool {
	switch id {
	case devSnowTest:
		if activePage != "snow" || snowCurrentTab != 0 {
			return true
		}
		shape, right := devSnowKey()
		n := devTestNext(id)
		s, _ := devSnowExample(shape, right, n, devRandom)
		s.Units = snowDraft.Units
		snowCurrentBlockID = 0
		editingReportBlockID = 0
		project.SnowCalc = nil
		snowFill(s)
		snowRefreshCases()
		snowSetTab(0)
		devTestRefreshLabel(id)
	case devWindTest:
		if activePage != "wind" || windCurrentTab != 0 {
			return true
		}
		g := windObjectGeometry()
		n := devTestNext(id)
		s, _ := devWindExample(g, n, devRandom)
		s.DisplayUnit = windUnit
		windCurrentBlockID = 0
		editingReportBlockID = 0
		windDraft = s
		project.WindDraftRaw = nil
		windCurrentResult = nil
		windSetForm()
		devTestRefreshLabel(id)
	case devIceTest:
		if activePage != "ice" {
			return true
		}
		shape := iceShapeKey(get(iceKind))
		if strings.TrimSpace(shape) == "" {
			shape = "round"
		}
		n := devTestNext(id)
		s, _ := devIceExample(shape, n, devRandom)
		iceCurrentBlockID = 0
		editingReportBlockID = 0
		project.IceLoad = nil
		iceFillDraft(s)
		icePanelStatus()
		set(iceChartStatus, "")
		pSend.Call(controls[iceChartImage], 0x0172, 0, 0)
		if iceChartBitmap != 0 {
			iceGdiDeleteObject.Call(iceChartBitmap)
			iceChartBitmap = 0
		}
		devTestRefreshLabel(id)
	case devWeightTest:
		if activePage != "weight" {
			return true
		}
		n := devTestNext(id)
		weightHideCellEdit()
		editingReportBlockID = 0
		weightCurrentBlockID = 0
		w := devWeightExample(n, devRandom)
		project.Weight = &w
		set(900, w.Name)
		weightSkipSnapshot = true
		weightRenderRows(0)
		weightSkipSnapshot = false
		devTestRefreshLabel(id)
	case devCraneTest:
		if activePage != "temp_cranes" {
			return true
		}
		n := snowSel(devTestComboID(id)) + 1
		if n < 1 || n > 3 {
			n = 1
		}
		devFillCraneDraft(n)
	case devPlacementTest:
		if activePage != "temp_crane_place" {
			return true
		}
		if _, e := cranePlaceTrains(); e != nil {
			message(e.Error(), true)
			return true
		}
		if trains, e := cranePlaceTrains(); e == nil {
			set(cranePlaceTrainInfo, cranePlaceTrainDescription(trains))
		}
		cranePlaceCurrentBlockID = 0
		cranePlaceResult = CranePlacementResult{}
		cranePlacePopulateResult()
		pSend.Call(controls[cranePlaceImage], 0x0172, 0, 0)
		if cranePlaceBitmap != 0 {
			iceGdiDeleteObject.Call(cranePlaceBitmap)
			cranePlaceBitmap = 0
		}
		set(cranePlaceLengths, devRandomPlacement(devRandom))
		devTestRefreshLabel(id)
	default:
		return false
	}
	return true
}

var devThreeCraneCycle int

func devFillCraneDraft(n int) {
	selections, err := devCatalogCraneExample(tempCatalogData.Records, n, devThreeCraneCycle, devRandom)
	if err != nil {
		message(err.Error(), true)
		return
	}
	if n == 3 {
		devThreeCraneCycle = (devThreeCraneCycle + 1) % len(devThreePatterns)
	}
	if tempEditActive {
		tempCommitRowEditing()
	}
	editingReportBlockID = 0
	craneSetCurrentID = 0
	craneNewSetRequested = true
	cranePlaceCurrentBlockID = 0
	tempSections.Sections = filterNonCraneSections(tempSections.Sections)
	tempSections.Sections = append(tempSections.Sections, selections...)
	// The test button only changes the draft. Normal save/placement controls
	// perform any writes to report blocks.
	tempUpdateSummary(tempCraneLocalChosen)
	tempCraneSelectRow(0)
}
