package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pickCity(t *testing.T, name string) ClimateRecord {
	t.Helper()
	for _, v := range climateRecords() {
		if v.Place == name {
			return v
		}
	}
	t.Fatalf("city missing: %s", name)
	return ClimateRecord{}
}
func TestClimateCitiesAndRegions(t *testing.T) {
	if len(climateRecords()) < 150 {
		t.Fatalf("too few records: %d", len(climateRecords()))
	}
	if got := matchingRecords(climateRecords(), "казань"); len(got) != 1 || got[0].Place != "Казань" {
		t.Fatalf("city search: %#v", got)
	}
	if got := matchingRecords(climateRecords(), "краснодарский край"); len(got) < 3 {
		t.Fatalf("regional search: %#v", got)
	}
	if got := matchingRecords(climateRecords(), "темрюкский район"); len(got) != 0 {
		t.Fatalf("empty district must not appear: %#v", got)
	}
	if got := matchingRecords(climateRecords(), "орел"); len(got) < 1 {
		t.Fatalf("ё/e search")
	}
	if len(matchingRecords(climateRecords(), "несуществующее место")) != 0 {
		t.Fatal("false matches")
	}
}
func TestClimateMappings(t *testing.T) {
	if v, ok := snowForZone("IV"); !ok || v != 2 {
		t.Fatal("snow IV")
	}
	if v, ok := windForZone("VI"); !ok || v != .73 {
		t.Fatal("wind VI")
	}
	if v, ok := windForZone("Ia"); !ok || v != .17 {
		t.Fatal("wind Ia")
	}
	if v, ok := iceForZone("V"); !ok || v != 20 {
		t.Fatal("ice V")
	}
	if _, ok := iceForZone("VII"); ok {
		t.Fatal("wrong ice VII")
	}
}
func TestSitePropagationAndOverrides(t *testing.T) {
	p := initialProject()
	if p.WindOverride {
		t.Fatal("initial project should accept site wind")
	}
	s := climateFromRecord(pickCity(t, "Казань"))
	if s.SnowGround != 2.3 || s.SnowZone != "IV" || s.WindZone != "II" {
		t.Fatalf("bad Kazan: %#v", s)
	}
	p.SetSite(s)
	if p.Wind.W0 != .3 {
		t.Fatalf("wind from Kazan: %f", p.Wind.W0)
	}
	s = climateFromRecord(pickCity(t, "Краснодар"))
	p.SetSite(s)
	if p.Wind.W0 != .73 {
		t.Fatalf("wind from Krasnodar: %f", p.Wind.W0)
	}
	p.WindOverride = true
	p.Wind.W0 = .49
	p.SetSite(climateFromRecord(pickCity(t, "Москва")))
	if p.Wind.W0 != .23 || p.WindOverride {
		t.Fatal("selection of a new site must override local wind settings")
	}
	p.WindOverride = false
	p.SetSite(p.Site)
	if p.Wind.W0 != .23 {
		t.Fatalf("restore site wind: %f", p.Wind.W0)
	}
	if p.Site.SnowGround != 1.45 {
		t.Fatal("Moscow app K wrong")
	}
	p.Snow = ClimateOverride{Enabled: true, Zone: "V", Value: 2.8}
	if zone, sg, ov := p.SnowInputs(); zone != "V" || sg != 2.8 || !ov {
		t.Fatal("manual snow")
	}
	p.SetSite(climateFromRecord(pickCity(t, "Казань")))
	if _, sg, ov := p.SnowInputs(); sg != 2.3 || ov {
		t.Fatal("new site must replace manual snow override")
	}
	p.Snow = ClimateOverride{}
	if _, sg, ov := p.SnowInputs(); sg != 2.3 || ov {
		t.Fatal("snow restore")
	}
	if zone, value, ov := p.IceInputs(); zone != "" || value != 0 || ov {
		t.Fatal("unknown ice must be blank")
	}
	p.Ice = ClimateOverride{Enabled: true, Zone: "III", Value: 10}
	if zone, value, ov := p.IceInputs(); zone != "III" || value != 10 || !ov {
		t.Fatal("ice manual")
	}
}
func TestSaveNewClimateLegacy(t *testing.T) {
	p := initialProject()
	p.SetSite(climateFromRecord(pickCity(t, "Казань")))
	p.Snow = ClimateOverride{Enabled: true, Zone: "III", Value: 1.6}
	fn := filepath.Join(t.TempDir(), "new.json")
	if err := p.Save(fn); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadProject(fn)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Site.Place != "Казань" || loaded.WindOverride || loaded.Snow.Value != 1.6 {
		t.Fatalf("roundtrip: %#v", loaded)
	}
	legacy := `{"format_version":1,"layers":[{"name":"Стяжка","thickness_m":0.05,"unit_weight_kn_m3":20,"gamma_f":1.1}],"wind":{"w0_kpa":0.51,"k_z":1,"c":0.8,"gamma_f":1.4}}`
	if err = os.WriteFile(fn, []byte(legacy), 0644); err != nil {
		t.Fatal(err)
	}
	old, err := LoadProject(fn)
	if err != nil {
		t.Fatal(err)
	}
	if !old.WindOverride || old.Wind.W0 != .51 {
		t.Fatalf("legacy lost wind: %#v", old)
	}
}
func TestClimateExcelWordExport(t *testing.T) {
	p := initialProject()
	p.SetSite(climateFromRecord(pickCity(t, "Казань")))
	w := filepath.Join(t.TempDir(), "result.docx")
	if err := ExportWord(p, w); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ file, part, needle string }{
		{w, "word/document.xml", "Казань"},
	} {
		z, err := zip.OpenReader(tc.file)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, f := range z.File {
			if f.Name == tc.part {
				r, err := f.Open()
				if err != nil {
					t.Fatal(err)
				}
				b, err := io.ReadAll(r)
				r.Close()
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(b), tc.needle) {
					found = true
				}
				break
			}
		}
		z.Close()
		if !found {
			t.Fatalf("missing %s in %s", tc.needle, tc.part)
		}
	}
}

func TestClimateK1CompleteAndRegional(t *testing.T) {
	if len(snowKTable) != 180 {
		t.Fatalf("K.1 rows=%d, want 180", len(snowKTable))
	}
	for _, mode := range []string{"external", "embedded"} {
		t.Run(mode, func(t *testing.T) {
			path := "Maps/Climate/settlements.tsv"
			if mode == "embedded" {
				path = filepath.Join(t.TempDir(), "missing.tsv")
			}
			t.Setenv("EBALA_CLIMATE_CATALOG_PATH", path)
			rows := climateRecords()
			byKey := make(map[string]ClimateRecord)
			count := 0
			for _, r := range rows {
				if r.IsRegion || r.IsDistrict {
					continue
				}
				key := climateKKey(r.Region, r.Place)
				if _, exists := byKey[key]; exists {
					t.Fatalf("duplicate %s", key)
				}
				byKey[key] = r
				if r.SnowK > 0 {
					count++
					s := climateFromRecord(r)
					if s.SnowGround != r.SnowK || !specialSnowSite(s) || s.SnowNote != climateSnowSource {
						t.Errorf("incorrect K.1 source: %+v", s)
					}
				}
			}
			if count != 180 {
				t.Fatalf("K.1 records=%d", count)
			}
			for _, n := range snowKTable {
				key := climateKKey(n.Region, n.Place)
				r, found := byKey[key]
				if !found || r.SnowK != n.SnowK || !validClimateRecord(r) {
					t.Errorf("missing or incorrect K.1 entry %s", key)
				}
			}
			// Independently selected normative entries, aliases and homonyms.
			for _, tc := range []struct {
				place, region string
				want          float64
			}{
				{"Волжский", "Волгоградская область", 1.0},
				{"Волжский", "Самарская область", 0},
				{"Железногорск", "Курская область", 1.4},
				{"Железногорск", "Красноярский край", 0},
				{"Киселёвск", "Кемеровская область — Кузбасс", 1.6},
				{"Хасавюрт", "Республика Дагестан", .65},
				{"Пушкин", "Санкт-Петербург", 1.3},
				{"Пушкино", "Московская область", 0},
				{"Москва", "Москва", 1.45},
				{"Санкт-Петербург", "Санкт-Петербург", 1.3},
				{"Кропоткин", "Краснодарский край", .7},
				{"Бердск", "Новосибирская область", 1.6},
				{"Саров", "Нижегородская область", 1.65},
				{"Донецк", "Донецкая Народная Республика", 1.1},
				{"Донецк", "Ростовская область", 0},
				{"Горно-Алтайск", "Республика Алтай", 1.9},
				{"Рыбинск", "Ярославская область", 2},
			} {
				r, found := byKey[climateKKey(tc.region, tc.place)]
				if (tc.want > 0 && !found) || r.SnowK != tc.want {
					t.Errorf("%s / %s: K=%g, want %g", tc.region, tc.place, r.SnowK, tc.want)
				}
			}
			r := byKey[climateKKey("Херсонская область", "Херсон")]
			if r.SnowK != .5 || r.SnowZone != "" || r.WindZone != "" || r.IceZone != "" {
				t.Fatalf("K.1-only record has invented zones: %+v", r)
			}
			if len(matchingRecords(rows, "Хасавюрт")) != 1 || len(matchingRecords(rows, "Хасавьюрт")) != 1 {
				t.Fatal("Hasavyurt aliases must find the same single record")
			}
		})
	}
}
