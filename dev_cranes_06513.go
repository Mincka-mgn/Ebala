//go:build ebala_dev

package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

func devCatalogCraneGroups(records []TempEntry) map[float64][]TempEntry {
	groups := map[float64][]TempEntry{}
	for _, e := range records {
		if !strings.HasPrefix(e.Group, "Краны · ") || len(e.Wheels) < 2 {
			continue
		}
		s := tempSectionFromEntry(e)
		span := tempNumber(s, "crane_span_m")
		if span <= 0 {
			span = tempNumber(s, "span_m")
		}
		overall := tempNumber(s, "overall_length_mm")
		if span <= 0 || math.IsNaN(span) || math.IsInf(span, 0) || overall <= 0 {
			continue
		}
		valid := true
		for i, w := range e.Wheels {
			// Do not invent a wheel coordinate for an incomplete entry.
			if !w.XKnown || w.PKN <= 0 || math.IsNaN(w.PKN) || math.IsInf(w.PKN, 0) || math.IsNaN(w.XMM) || math.IsInf(w.XMM, 0) || (i > 0 && w.XMM <= e.Wheels[i-1].XMM) {
				valid = false
				break
			}
		}
		if !valid || overall < e.Wheels[len(e.Wheels)-1].XMM-e.Wheels[0].XMM {
			continue
		}
		// Exclude duplicate physical models within a span: same capacity, kind,
		// dimensions and wheel loads/coordinates, regardless of catalogue ID.
		duplicate := false
		for _, old := range groups[span] {
			if devSameCraneModel(e, old) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			groups[span] = append(groups[span], e)
		}
	}
	return groups
}
func devSameCraneModel(a, b TempEntry) bool {
	if len(a.Wheels) != len(b.Wheels) {
		return false
	}
	for i, w := range a.Wheels {
		if w.XMM != b.Wheels[i].XMM || w.PKN != b.Wheels[i].PKN {
			return false
		}
	}
	x, y := tempSectionFromEntry(a), tempSectionFromEntry(b)
	return tempNumber(x, "capacity_t") == tempNumber(y, "capacity_t") && tempNumber(x, "overall_length_mm") == tempNumber(y, "overall_length_mm") && tempCraneKind(x) == tempCraneKind(y)
}

var devThreePatterns = [][]int{{0, 0, 0}, {0, 1, 0}, {0, 0, 1}, {0, 1, 1}, {0, 1, 2}}

func devCranePattern(count, cycle int, r *rand.Rand) []int {
	switch count {
	case 1:
		return []int{0}
	case 2:
		if r.Intn(2) == 0 {
			return []int{0, 0}
		}
		return []int{0, 1}
	case 3:
		return devThreePatterns[cycle%len(devThreePatterns)]
	}
	return nil
}
func devCatalogCraneExample(records []TempEntry, count, cycle int, r *rand.Rand) ([]TempSelection, error) {
	pattern := devCranePattern(count, cycle, r)
	if len(pattern) == 0 {
		return nil, fmt.Errorf("Выберите 1, 2 или 3 крана")
	}
	need := 1
	for _, i := range pattern {
		if i+1 > need {
			need = i + 1
		}
	}
	groups := devCatalogCraneGroups(records)
	spans := []float64{}
	for span, entries := range groups {
		if len(entries) >= need {
			spans = append(spans, span)
		}
	}
	if len(spans) == 0 {
		return nil, fmt.Errorf("Нет подходящих кранов с одинаковым пролётом и полными колёсными данными")
	}
	sort.Float64s(spans)
	entries := groups[spans[r.Intn(len(spans))]]
	// Select distinct models without replacement. Wheel count follows the model.
	ix := r.Perm(len(entries))
	out := make([]TempSelection, 0, count)
	for _, i := range pattern {
		s := tempSectionFromEntry(entries[ix[i]])
		// Copy mutable params, including the catalogue identity for traceability.
		p := map[string]interface{}{}
		for k, v := range s.Params {
			p[k] = v
		}
		p["catalog_id"] = entries[ix[i]].ID
		s.Params = p
		out = append(out, s)
	}
	return out, nil
}
func devRandomPlacement(r *rand.Rand) string {
	a := make([]string, 1+r.Intn(3))
	for i := range a {
		a[i] = fmt.Sprint(3 * (1 + r.Intn(12)))
	}
	return strings.Join(a, "; ")
}
