package main

import (
	_ "embed"
	"fmt"
	"strings"
	"unicode"
)

//go:embed climate_places.tsv
var placesText string

//go:embed region_capitals.tsv
var regionCapitals string

type ClimateRecord struct {
	Place, Region, District         string
	SnowZone, WindZone, IceZone     string
	SnowK                           float64
	IsDistrict, IsCapital, IsRegion bool
}

// Pilot city wind/snow zones are imported from a secondary published directory,
// and MUST be verified against maps E.1-E.3 at the exact site before final use.
const climateZoneSource = "Предварительный справочник EVRAZ; сверить по картам приложения Е СП 20.13330.2016"
const climateSnowSource = "СП 20.13330.2016, п. 10.2, приложение К (таблица К.1)"

var snowByZone = map[string]float64{"I": .5, "II": 1, "III": 1.5, "IV": 2, "V": 2.5, "VI": 3, "VII": 3.5, "VIII": 4}
var windByZone = map[string]float64{"IA": .17, "I": .23, "II": .30, "III": .38, "IV": .48, "V": .60, "VI": .73, "VII": .85}
var iceByZone = map[string]float64{"I": 3, "II": 5, "III": 10, "IV": 15, "V": 20}

func romanZone(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "А", "A")
	if s == "1A" || s == "IA" {
		return "IA"
	}
	if s == "" {
		return ""
	}
	// Leave only valid roman notation: I, II, ..., VIII.
	if _, ok := snowByZone[s]; ok {
		return s
	}
	return ""
}
func snowForZone(s string) (float64, bool) { v, ok := snowByZone[romanZone(s)]; return v, ok }
func windForZone(s string) (float64, bool) { v, ok := windByZone[romanZone(s)]; return v, ok }
func iceForZone(s string) (float64, bool)  { v, ok := iceByZone[romanZone(s)]; return v, ok }

func climateRecords() []ClimateRecord {
	// External climate zones take priority over legacy auxiliary zones.
	// The normative K.1 weight always takes priority over both.
	norms := make(map[string]ClimateRecord, len(snowKTable))
	for _, r := range snowKTable {
		norms[climateKKey(r.Region, r.Place)] = r
	}
	cities := make([]ClimateRecord, 0)
	present := map[string]bool{}
	appendCity := func(r ClimateRecord) {
		key := climateKKey(r.Region, r.Place)
		if present[key] {
			return
		}
		present[key] = true
		if n, ok := norms[key]; ok {
			r.SnowK = n.SnowK

		}
		cities = append(cities, r)
	}
	for _, r := range loadExternalClimateCatalog() {
		appendCity(r)
	}
	for _, line := range strings.Split(strings.TrimSpace(placesText), "\n") {
		cols := strings.Split(strings.TrimSpace(line), "|")
		if len(cols) != 4 {
			continue
		}
		appendCity(ClimateRecord{Place: cols[0], Region: cols[1], SnowZone: cols[2], WindZone: cols[3]})
	}
	for _, r := range snowKTable {
		appendCity(r) // K.1-only records intentionally have no wind/ice zones.
	}

	// Region entries can be selected without auto-filling a misleading capital.
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(regionCapitals), "\n") {
		cols := strings.SplitN(strings.TrimSpace(line), "|", 2)
		if len(cols) != 2 {
			continue
		}
		reg := strings.TrimSpace(cols[0])
		key := normalizeSearch(reg)
		if seen[key] {
			continue
		}
		seen[key] = true
		cities = append(cities, ClimateRecord{Region: reg, IsRegion: true})
	}
	return cities
}
func normalizeSearch(s string) string {
	s = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), "ё", "е")
	var b strings.Builder
	for _, c := range s {
		if unicode.IsLetter(c) || unicode.IsNumber(c) {
			b.WriteRune(c)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.ReplaceAll(strings.Join(strings.Fields(b.String()), " "), "хасавюрт", "хасавьюрт")
}
func matchingRecords(records []ClimateRecord, q string) []ClimateRecord {
	q = normalizeSearch(q)
	var out []ClimateRecord
	// Put independent region entries first in search results.
	for _, isRegion := range []bool{true, false} {
		for _, r := range records {
			if r.IsRegion != isRegion {
				continue
			}
			s := normalizeSearch(r.Place + " " + r.Region + " " + r.District)
			if (validClimateRecord(r) || r.IsRegion) && (q == "" || strings.Contains(s, q)) {
				out = append(out, r)
			}
		}
	}
	return out
}
func recordTitle(r ClimateRecord) string {
	if r.IsRegion {
		return "Регион: " + r.Region
	}
	if r.IsDistrict {
		return fmt.Sprintf("Район: %s  ·  %s  [без авто-районов]", r.District, r.Region)
	}
	mark := ""
	if r.SnowK > 0 {
		mark = "★ К.1  "
	}
	return fmt.Sprintf("%s%s  ·  %s", mark, r.Place, r.Region)
}
func climateFromRecord(r ClimateRecord) Site {
	sg, ok := snowForZone(r.SnowZone)
	if !ok {
		sg = 0
	}
	source := "По табл. 10.1; районирование уточнить по карте прил. Е"
	if r.SnowK > 0 {
		sg = r.SnowK
		source = climateSnowSource
	}
	ref := climateZoneSource
	if r.SnowZone == "" && r.WindZone == "" && r.SnowK > 0 {
		ref = "Снег по таблице К.1; остальные районы установить по картам приложения Е СП 20.13330.2016"
	}
	return Site{Region: r.Region, District: r.District, Place: r.Place, SnowZone: r.SnowZone, WindZone: r.WindZone, IceZone: r.IceZone, SnowGround: sg, SnowNote: source, Reference: ref}
}
