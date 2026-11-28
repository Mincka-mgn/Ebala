package main

// Word modes share the calculation results; the detail choice only changes
// presentation. Modules not yet adapted retain their existing report.
type wordReportMode int

const (
	wordReportFull wordReportMode = iota
	wordReportBrief
)

func wordReportModeFor(id, briefID int) wordReportMode {
	if id == briefID {
		return wordReportBrief
	}
	return wordReportFull
}

func wordReportDetail(modes []wordReportMode) wordReportMode {
	if len(modes) > 0 && modes[0] == wordReportBrief {
		return wordReportBrief
	}
	return wordReportFull
}

func (mode wordReportMode) filename(base string) string {
	if mode == wordReportBrief {
		return base + " (кратко).docx"
	}
	return base + " (полный).docx"
}
