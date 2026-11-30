//go:build ebala_dev

package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func Test06513CraneCatalog(t *testing.T) {
	c, e := loadTempCatalog(filepath.Join("Catalog", "cranes_gost_handbook.json"))
	if e != nil {
		t.Fatal(e)
	}
	groups := devCatalogCraneGroups(c.Records)
	total, multi, triple := 0, 0, 0
	for _, g := range groups {
		total += len(g)
		if len(g) >= 3 {
			triple++
		}
		for _, x := range g {
			if len(x.Wheels) > 2 {
				multi++
			}
		}
	}
	t.Logf("eligible models=%d spans=%d multiwheel=%d spans with >=3=%d", total, len(groups), multi, triple)
	if triple == 0 || multi == 0 {
		t.Fatal("insufficient catalogue")
	}
	byID := map[string]TempEntry{}
	for _, x := range c.Records {
		byID[x.ID] = x
	}
	r := rand.New(rand.NewSource(6513))
	seen := map[string]bool{}
	wheelCounts := map[int]bool{}
	same, diff := 0, 0
	for n := 1; n <= 3; n++ {
		for i := 0; i < 120; i++ {
			s, err := devCatalogCraneExample(c.Records, n, i, r)
			if err != nil || len(s) != n {
				t.Fatal(n, i, err, len(s))
			}
			ids := []string{}
			span := tempNumber(s[0], "crane_span_m")
			if span == 0 {
				span = tempNumber(s[0], "span_m")
			}
			for _, x := range s {
				id, ok := x.Params["catalog_id"].(string)
				if !ok {
					t.Fatal("missing id")
				}
				e, ok := byID[id]
				if !ok {
					t.Fatal(id)
				}
				v := tempNumber(x, "crane_span_m")
				if v == 0 {
					v = tempNumber(x, "span_m")
				}
				if v != span || span <= 0 || len(x.Wheels) != len(e.Wheels) || x.Title != e.Title || x.Source != e.Source {
					t.Fatal("catalog mismatch", id)
				}
				for j, w := range x.Wheels {
					if w != e.Wheels[j] {
						t.Fatal("wheel mismatch", id, j)
					}
				}
				ids = append(ids, id)
				seen[id] = true
				wheelCounts[len(x.Wheels)] = true
			}
			if n == 2 {
				if ids[0] == ids[1] {
					same++
				} else {
					diff++
				}
			}
			if n == 3 {
				p := devThreePatterns[i%5]
				for a := range ids {
					for b := range ids {
						if (ids[a] == ids[b]) != (p[a] == p[b]) {
							t.Fatal("pattern mismatch", i, ids)
						}
					}
				}
			}
			if _, err := craneTrainsFromSelections(s); err != nil {
				t.Fatal(err)
			}
		}
	}
	if same < 35 || same > 85 || diff < 35 || len(seen) < 20 || len(wheelCounts) < 2 {
		t.Fatal(same, diff, len(seen), wheelCounts)
	}
	t.Logf("two-crane A-A=%d A-B=%d; distinct catalogue IDs=%d wheel counts=%v", same, diff, len(seen), wheelCounts)
}
func Test06513IceRandom(t *testing.T) {
	r := rand.New(rand.NewSource(6513))
	for _, shape := range []string{"round", "round_wire", "surface_small", "surface_study"} {
		zones, wind, terrain, from, step, mu := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[float64]bool{}, map[float64]bool{}, map[float64]bool{}
		off := 0
		for i := 0; i < 500; i++ {
			s, _ := devIceExample(shape, 4, r)
			if _, e := IceCompute(s); e != nil {
				t.Fatal(shape, i, s, e)
			}
			zones[s.Region] = true
			from[s.HeightStart] = true
			step[s.HeightStep] = true
			mu[s.Mu2] = true
			if s.Wind.Enabled {
				wind[s.Wind.Zone] = true
				terrain[s.Wind.Terrain] = true
			} else {
				off++
			}
		}
		if len(zones) != 5 || len(wind) != 8 || len(terrain) != 3 || len(from) != 5 || len(step) != 3 || off == 0 || off == 500 || (shape == "surface_study" && len(mu) != 10) {
			t.Fatal(shape, zones, wind, terrain, from, step, mu, off)
		}
	}
}
func Test06513Placement(t *testing.T) {
	r := rand.New(rand.NewSource(6513))
	lengths, counts := map[int]bool{}, map[int]bool{}
	for i := 0; i < 500; i++ {
		s := devRandomPlacement(r)
		p := strings.Split(s, "; ")
		counts[len(p)] = true
		if len(p) < 1 || len(p) > 3 {
			t.Fatal(s)
		}
		for _, v := range p {
			n, e := strconv.Atoi(v)
			if e != nil || n < 3 || n > 36 || n%3 != 0 {
				t.Fatal(s)
			}
			lengths[n] = true
		}
	}
	if len(lengths) != 12 || len(counts) != 3 {
		t.Fatal(lengths, counts)
	}
}
func Test06513HelpTargets(t *testing.T) {
	type route struct {
		page, shape    string
		paired         bool
		path, fragment string
	}
	routes := []route{
		{"snow", "", true, "Snow/index.html", "paired"},
		{"snow", "", false, "Snow/index.html", "snow"},
		{"snow", "mono", false, "Snow/index.html", "flat"},
		{"about", "", false, "index.html", ""},
	}
	for _, shape := range []string{"flat", "gable", "vault", "skylight", "shed", "multi_gable", "multi_vault", "parapet", "dome", "cone"} {
		routes = append(routes, route{"snow", shape, false, "Snow/index.html", strings.ReplaceAll(shape, "_", "-")})
	}
	for page, fragment := range map[string]string{"site": "site", "seismic": "site", "seismic_help": "site", "wind": "wind", "ice": "ice", "ice_extra": "ice", "weight": "weight", "temporary": "temporary", "temp_sp20": "temporary", "temp_sp35": "temporary", "temp_cranes": "cranes", "temp_crane_pick": "cranes", "temp_crane_place": "placement"} {
		routes = append(routes, route{page, "", false, "Modules/index.html", fragment})
	}
	for _, v := range routes {
		path, fragment := helpTarget(v.page, v.shape, v.paired)
		if path != v.path || fragment != v.fragment {
			t.Fatal(v, path, fragment)
		}
		data, e := os.ReadFile(filepath.Join("Help", filepath.FromSlash(path)))
		if e != nil {
			t.Fatal(e)
		}
		if fragment != "" && !strings.Contains(string(data), fmt.Sprintf("id=%q", fragment)) {
			t.Fatal(v, path, fragment)
		}
	}
}
