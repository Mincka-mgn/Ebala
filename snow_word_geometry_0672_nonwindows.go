//go:build !windows

package main

func snowWordInputGeometrySingle(s SnowCalc) ([]byte, error) { return snowRoofImage(s) }
func snowWordInputGeometry(s SnowCalc) ([]snowWordInputFigure, error) {
	data, e := snowWordInputGeometrySingle(s)
	return []snowWordInputFigure{{data: data}}, e
}
