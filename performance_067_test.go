package main

import (
	"os"
	"testing"
	"time"
)

// Exact original predicate/order is the regression oracle.
func seismicAutoMatchBefore067(region, place string) (SeismicRecord, bool) {
	for _, r := range seismicCatalog {
		if canonicalRegionMatch(r.Region, region) && normalizeGeo(r.Place) == normalizeGeo(place) {
			return r, true
		}
	}
	return SeismicRecord{}, false
}

func Test067CityMatchPreserved(t *testing.T) {
	raw, e := os.ReadFile("Maps/Seismic/settlements.tsv")
	if e != nil {
		t.Fatal(e)
	}
	old, reviews := seismicCatalog, seismicReviews
	defer func() { seismicCatalog, seismicReviews = old, reviews }()
	seismicCatalog = parseSeismicTSV(string(raw))
	queries := [][2]string{
		{"Краснодарский край", "Сочи"}, {"Республика Адыгея", "Майкоп"},
		{"Республика Саха", "Якутск"}, {"Ростовская область", "Ростов-на-Дону"},
		{"Краснодарский край", "Не существующее место"}, {"Несуществующий регион", "Сочи"},
		{"", ""}, {"Республика Татарстан (Татарстан)", "Казань"},
	}
	var before, after time.Duration
	for _, q := range queries {
		s := time.Now()
		want, ok := seismicAutoMatchBefore067(q[0], q[1])
		before += time.Since(s)
		s = time.Now()
		got, gotOK := seismicAutoMatch(q[0], q[1])
		after += time.Since(s)
		if got != want || ok != gotOK {
			t.Fatalf("%v: got %v %v, want %v %v", q, got, gotOK, want, ok)
		}
	}
	t.Logf("Seismic lookup, %d catalog records, %d queries: before %v; after %v", len(seismicCatalog), len(queries), before, after)
}
