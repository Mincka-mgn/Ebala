package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestEbalaAPIContract(t *testing.T) {
	invoke := func(op string, input any, report *apiReport) apiResponse {
		raw, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		r, err := json.Marshal(apiRequest{APIVersion: 1, Operation: op, Input: raw, Report: report})
		if err != nil {
			t.Fatal(err)
		}
		return apiExecute(r, "test")
	}
	s := SnowCalc{Shape: "gable", Region: "III", Ground: 1.5, Terrain: "В", Gamma: 1.4, Span: 24, Width: 30, RoofHeight: 8, SlopeMode: "angle", Angle: 20, JanuarySet: true, JanuaryTemp: -8}
	ref, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "snow.docx")
	r := invoke("snow", s, &apiReport{Path: path, Mode: "brief"})
	if !r.OK {
		t.Fatal(r.Error)
	}
	got := r.Result.(map[string]any)
	x := got["calculation"].(SnowCalc)
	if len(x.Cases) != len(ref.Cases) || x.Ground != ref.Ground || x.CE != ref.CE || x.CT != ref.CT {
		t.Fatal("API differs from core")
	}
	loads := got["loads"].([]any)
	if len(loads) != len(ref.Cases) {
		t.Fatal("missing cases")
	}
	for i, v := range loads {
		c := ref.Cases[i]
		local := snowCaseCalc(ref, c)
		vals := v.(map[string]any)["intervals"].([]apiSnowInterval)
		if len(vals) != len(c.Intervals) {
			t.Fatal("missing intervals")
		}
		for j, p := range vals {
			if math.Abs(p.Design1-local.QDesign(c.Intervals[j].Mu)) > 1e-12 || math.Abs(p.Design2-local.QDesign(c.Intervals[j].endMu())) > 1e-12 {
				t.Fatal("wrong API ordinate")
			}
		}
	}
	old, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if r := invoke("snow", s, &apiReport{Path: path, Mode: "brief"}); r.OK {
		t.Fatal("overwrote document")
	}
	b, e := os.ReadFile(path)
	if e != nil || string(b) != string(old) {
		t.Fatal("document changed")
	}
	s.LeftTransport = &SnowTransportGeometry{}
	if r := invoke("snow", s, nil); r.OK {
		t.Fatal("deferred transport accepted")
	}
	if r := invoke("wind", WindInput{Region: "III", Terrain: "B", Geometry: "building", Height: 10, Depth: 20, Rho: 10, Gamma: 1.4, PulseMode: "dynamic"}, nil); r.OK {
		t.Fatal("unsupported wind mode accepted")
	}
	if r := invoke("weight", map[string]any{"unknown": 1}, nil); r.OK {
		t.Fatal("unknown field accepted")
	}
	if r := apiExecute([]byte("{"), "test"); r.OK || r.Error == "" {
		t.Fatal("invalid JSON accepted")
	}
}

func TestAPIAdvertisedSnowShapes(t *testing.T) {
	d := apiDescribe().(map[string]any)
	shapes, ok := d["snow_shapes"].([]string)
	if !ok {
		t.Fatal("missing advertised snow shapes")
	}
	want := map[string]bool{"flat": true, "mono": true, "gable": true, "vault": true, "skylight": true, "shed": true, "multi_gable": true, "multi_vault": true, "cone": true, "dome": true, "parapet": true}
	for _, shape := range shapes {
		if !want[shape] {
			t.Fatalf("unexpected or duplicate advertised shape %s", shape)
		}
		delete(want, shape)
	}
	if len(want) != 0 {
		t.Fatalf("missing advertised shapes: %v", want)
	}
}
