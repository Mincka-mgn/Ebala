//go:build windows

package main

func saveProjectFromWindow(path string) {
	switch activePage {
	case "wind":
		windPreserveDraft()
	case "site":
		siteSaveSelectionSilently()
	}
	snowAssemblyStoreDraft()
	compositionEntered()
	saved, err := writeWithLockFallback(path, project.Save)
	if err != nil {
		message(err.Error(), true)
		return
	}
	if !devTestEnabled {
		appSettings.LastProject = saved
	}
	reportDidSave(saved)
	message("Проект сохранён:\n"+saved, false)
}

func openProjectInWindow(path string) {
	if err := loadProjectForWindow(path); err != nil {
		message(err.Error(), true)
		return
	}
	if !devTestEnabled {
		appSettings.LastProject = path
		_ = saveSettings()
	}
	message("Проект открыт.", false)
}

func loadProjectForWindow(path string) error {
	p, err := LoadProject(path)
	if err != nil {
		return err
	}
	if err := projectCanOpen(p, devTestEnabled); err != nil {
		return err
	}

	project = p
	editingReportBlockID = 0
	editingWeightIndex, editingTemporaryIndex = -1, -1
	siteReturnPage = ""
	snowReturnFromMountain = false
	iceReturnFromSite, icePreserveDraft = false, false
	snowAssemblyReset()
	snowDraft, iceDraft = snowBlankDraft(), iceBlankDraft()
	snowCurrentBlockID, iceCurrentBlockID, weightCurrentBlockID = p.currentReportBlockIDs()
	if devTestEnabled && p.SnowDraft.valid() {
		snowCurrentBlockID = p.SnowDraft.BlockID
	}

	tempSections.Sections = nil
	craneSetCurrentID, cranePlaceCurrentBlockID = 0, 0
	craneNewSetRequested = false
	cranePlaceResult = CranePlacementResult{}
	for _, b := range p.SavedBlocks {
		if b.Temporary != nil {
			tempSections.Sections = append(tempSections.Sections, *b.Temporary)
		}
		if b.Kind == "crane_set" {
			craneSetCurrentID = b.ID
		}
	}
	for _, b := range p.SavedBlocks {
		if craneSetCurrentID > 0 && b.ID == craneSetCurrentID {
			tempSections.Sections = append(tempSections.Sections, b.CraneSet...)
			break
		}
	}

	windUnit = "kpa"
	windDraft = windBlankDraft(p.Site.WindZone)
	if p.WindDraft != nil {
		windDraft = *p.WindDraft
		if windDraft.DisplayUnit == "kgf" {
			windUnit = "kgf"
		}
	}
	windCurrentBlockID, windCurrentTab = 0, 0
	windCurrentResult = nil

	refresh()
	if activePage == "weight" {
		weightRenderRows(-1)
	}
	projectHomeOverview()
	return nil
}
