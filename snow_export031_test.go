package main

import (
	"testing"
)

func TestSnow031SVGAndExcelLinks(t *testing.T) {
	for _, shape := range []string{"mono", "gable", "vault", "skylight", "cone", "dome"} {
		s := defaultSnowCalc()
		s.Shape = shape
		_, e := snowRoofImage(s)
		if e != nil {
			t.Fatalf("%s: %v", shape, e)
		}
	}
}
