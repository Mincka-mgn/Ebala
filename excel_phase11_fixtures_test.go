package main

type excelPhase11GoldCase struct {
	File   string             `json:"file"`
	Shape  string             `json:"shape"`
	Span   float64            `json:"span"`
	Angle  float64            `json:"angle"`
	Ground float64            `json:"ground"`
	Gamma  float64            `json:"gamma"`
	Cases  []excelPhase11Case `json:"cases"`
}
type excelPhase11Case struct {
	Name      string  `json:"name"`
	PeakMu    float64 `json:"peak_mu"`
	Intervals int     `json:"intervals"`
}
