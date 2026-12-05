//go:build windows

package main

import (
	"fmt"
	"strconv"
)

func snowWordSketch(s SnowCalc, suffix string) snowInputSketch {
	v := snowInputSketch{shape: s.Shape, suffix: suffix, height: decimalInput(s.RoofHeight, 3), span: decimalInput(s.Span, 3), width: decimalInput(s.Width, 3), a: decimalInput(s.SkylightWidth, 3), hf: decimalInput(s.H, 3), ff: decimalInput(s.LanternRise, 3), count: fmt.Sprint(s.Count)}
	v.angle = s.SlopeMode != "height" && s.Shape != "vault" && s.Shape != "multi_vault" && s.Shape != "dome"
	v.report = true
	v.reportAlpha = snow695Angle(s.Angle)
	v.reportRise = decimalInput(s.Rise, 3)
	if v.angle {
		v.slope = strconv.FormatFloat(s.Angle, 'f', -1, 64)
	} else {
		v.slope = strconv.FormatFloat(s.Rise, 'f', -1, 64)
	}
	return v
}

func snowWordInputGeometrySingle(s SnowCalc) ([]byte, error) {
	if s.RoofAssembly != nil || snowCADTemplate(s.Shape) == nil && s.Shape != "skylight" {
		return snowRoofImage(s)
	}
	return snowInputGeometryImage(snowWordSketch(s, ""))
}

func snowWordInputGeometry(s SnowCalc) ([]snowWordInputFigure, error) {
	if s.RoofAssembly != nil || s.RightRoof == nil || s.RightRoof.Shape == "none" || s.Shape == "step" {
		data, e := snowWordInputGeometrySingle(s)
		return []snowWordInputFigure{{data: data}}, e
	}
	l := snowWordSketch(s, "₁")
	p := *s.RightRoof
	r := snowWordSketch(snowPartCalc(s, p), "₂")
	if p.RoofHeight == 0 && p.EdgeLevel != 0 {
		r.height = decimalInput(p.EdgeLevel+absWordRise(p.Rise), 3)
	}
	overview, e := snowCADPairOverview(l, r, decimalInput(s.StepGap, 3))
	if e != nil {
		return nil, e
	}
	left, e := snowInputGeometryImage(l)
	if e != nil {
		return nil, e
	}
	right, e := snowInputGeometryImage(r)
	if e != nil {
		return nil, e
	}
	return []snowWordInputFigure{{"Общий контур здания", overview}, {"Левый пролёт: обозначения размеров", left}, {"Правый пролёт: обозначения размеров", right}}, nil
}
func absWordRise(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
