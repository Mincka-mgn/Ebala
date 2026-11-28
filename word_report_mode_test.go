package main

import "testing"

func Test065WordReportMode(t *testing.T) {
	if wordReportModeFor(304, 304) != wordReportBrief || wordReportModeFor(305, 304) != wordReportFull {
		t.Fatal("wrong button mode")
	}
	if wordReportDetail(nil) != wordReportFull || wordReportDetail([]wordReportMode{wordReportBrief}) != wordReportBrief {
		t.Fatal("wrong report mode default or explicit selection")
	}
	if wordReportBrief.filename("Нагрузки") != "Нагрузки (кратко).docx" || wordReportFull.filename("Нагрузки") != "Нагрузки (полный).docx" {
		t.Fatal("wrong Word file names")
	}
}
