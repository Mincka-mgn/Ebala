package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Complete API combinations. Legacy loads remain the independent numerical
// basis for existing clients; combined_loads is ready for direct import.
type snowAPIGroup struct {
	title string
	cases []SnowCase
	side  int
}

func snowAPIGroups(s SnowCalc, cases []SnowCase) []snowAPIGroup {
	var out []snowAPIGroup
	grouped := map[string]int{}
	for _, c := range cases {
		side := 0
		if c.LocalRoof != nil {
			side = snowContextActive(s, c)
		}
		if c.LanternGroup != "" {
			key := fmt.Sprintf("%d:%s:%s", side, c.RoofGroup, c.LanternGroup)
			if i, ok := grouped[key]; ok {
				out[i].cases = append(out[i].cases, c)
				continue
			}
			grouped[key] = len(out)
		}
		title := c.Title
		if c.LanternGroup != "" {
			title = c.LanternGroup
		}
		out = append(out, snowAPIGroup{title, []SnowCase{c}, side})
	}
	return out
}
func snowAPICombined(s SnowCalc) []any {
	// Unaligned longitudinal zones are deliberately not assigned fictitious
	// common y coordinates. Each part keeps its own coordinate origin.
	if s.RightRoof == nil && s.Shape != "step" {
		return nil
	}
	groups := snowAPIGroups(s, s.Cases)
	var left, right, common []snowAPIGroup
	for _, g := range groups {
		switch g.side {
		case 1:
			left = append(left, g)
		case 2:
			right = append(right, g)
		default:
			common = append(common, g)
		}
	}
	// Pair forms not covered by a common normative geometry: supply the
	// full independent cross product in addition to the legacy cases.
	independent := s.RightRoof != nil && len(left) == 0 && len(right) == 0 && !snowStandardPairApplied(s) && !snowGeneralPairApplied(s) && !snowB7Applied(s) && !(s.Shape == "skylight" && s.RightRoof.Shape == "skylight" && s.StepGap == 0 && s.Width == s.RightRoof.Width)
	if independent {
		l, r := snowPairParts(s)
		for i, p := range []SnowRoofPart{l, r} {
			x := snowPartCalc(s, p)
			x.RidgeEquipment = p.RidgeEquipment && !snowRidgeSharedJoint(s)
			v, e := snowCases(x)
			if e != nil {
				return nil
			}
			if p.Shape == "skylight" {
				v = snowLanternComplete(x, v)
			}
			v = snowFilterAdditional(s, v)
			for j := range v {
				v[j].LocalRoof = &p
				v[j].RoofGroup = []string{"Левое покрытие", "Правое покрытие"}[i]
			}
			g := snowAPIGroups(s, v)
			if i == 0 {
				left = g
			} else {
				right = g
			}
		}
		// The factual local cross product replaces the ordinary combined
		// profiles, but the boundary cases are already authoritative
		// complete combinations. Never discard or recalculate them.
		kept := common[:0]
		for _, g := range common {
			if len(g.cases) > 0 && len(g.cases[0].Boundary) > 0 {
				kept = append(kept, g)
			}
		}
		common = kept
	}
	xRight := s.Span + s.StepGap
	if s.Shape == "step" && s.RightRoof == nil {
		u, l := s.stepRoofs()
		xRight = u.Span + s.StepGap
		if s.StepWallAtRight {
			xRight = l.Span + s.StepGap
		}
	}
	var parts func(g snowAPIGroup) []any
	parts = func(g snowAPIGroup) []any {
		out := []any{}
		// Preserve the two actual roof coordinate systems even for the
		// additional complete combinations of an independent pair.
		if independent && g.side == 0 && len(g.cases) > 0 && len(g.cases[0].Boundary) > 0 {
			l, r := snowPairParts(s)
			for i, p := range []SnowRoofPart{l, r} {
				dx := 0.
				if i == 1 {
					dx = xRight
				}
				localGroup := snowAPIGroup{title: g.title, side: i + 1}
				for _, c := range g.cases {
					q := c
					q.LocalRoof = &p
					q.Intervals = nil
					q.PlanRegions = nil
					for _, v := range c.Intervals {
						a, b := math.Max(v.X1, dx), math.Min(v.X2, dx+p.Span)
						if b > a {
							q.Intervals = append(q.Intervals, snowLinearInterval(a-dx, b-dx, v.muAt(a), v.muAt(b)))
						}
					}
					for _, v := range c.PlanRegions {
						if v.RoofSide != "" && v.RoofSide != []string{"left", "right"}[i] {
							continue
						}
						a, b := math.Max(v.X1, dx), math.Min(v.X2, dx+p.Span)
						if b > a {
							m1, m2 := v.Mu+(v.MuEnd-v.Mu)*(a-v.X1)/(v.X2-v.X1), v.Mu+(v.MuEnd-v.Mu)*(b-v.X1)/(v.X2-v.X1)
							v.X1, v.X2, v.Mu, v.MuEnd = a-dx, b-dx, m1, m2
							q.PlanRegions = append(q.PlanRegions, v)
						}
					}
					localGroup.cases = append(localGroup.cases, q)
				}
				out = append(out, parts(localGroup)...)
			}
			return out
		}
		for _, c := range g.cases {
			local := snowCaseCalc(s, c)
			dx := 0.
			if g.side == 2 {
				dx = xRight
			}
			intervals := snowShiftIntervals(c.Intervals, dx)
			entry := map[string]any{"title": c.Title, "source": c.Source, "note": c.Note, "lantern_group": c.LanternGroup, "ground_kpa": local.Ground, "norm_kpa_per_mu": local.Q(1), "design_kpa_per_mu": local.QDesign(1), "roof_side": []string{"whole", "left", "right"}[g.side], "lantern_zone": c.LanternZone, "ce": local.CE, "ct": local.CT, "gamma": local.Gamma, "width_m": local.Width, "x_offset_m": dx, "intervals": apiSnowIntervals(local, intervals)}
			if len(c.PlanRegions) > 0 {
				p := append([]SnowPlanRegion(nil), c.PlanRegions...)
				for i := range p {
					p[i].X1 += dx
					p[i].X2 += dx
				}
				entry["intervals"] = []apiSnowInterval{}
				entry["plan_regions"] = apiSnowPlanRegions(local, p)
				entry["intervals_role"] = "plan_regions_only"
			}
			out = append(out, entry)
		}
		return out
	}
	out := []any{}
	add := func(title string, p []any) {
		entry := map[string]any{"combination_index": len(out), "title": title, "parts": p}
		if s.RightRoof != nil && s.RightRoof.Width > 0 && s.Width != s.RightRoof.Width {
			entry["longitudinal_alignment_required"] = true
		}
		out = append(out, entry)
	}
	for _, g := range common {
		if !independent {
			add(g.title, parts(g))
		}
	}
	for _, l := range left {
		for _, r := range right {
			add(l.title+" / "+r.title, append(parts(l), parts(r)...))
		}
	}
	if independent {
		for _, g := range common {
			add(g.title, parts(g))
		}
	}
	return out
}

// Compress partial masks only when the exact numerical epures are recoverable
// from a retained base view. Nonrepresentable cases remain individually drawn.
func snowCompactReport(s SnowCalc, views []SnowLoadView) ([]SnowLoadView, string) {
	if s.RightRoof == nil || s.RightRoof.Shape == "none" {
		return snow692CompactSingle(s, views)
	}
	if s.RoofAssembly != nil {
		return views, ""
	}
	type row struct {
		base  string
		zones string
		masks []string
	}
	var rows []row
	var out []SnowLoadView
	isPartial := func(v SnowLoadView) bool {
		return len(v.Cases) > 0 && len(v.Cases[0].Boundary) == 0 && strings.Contains(strings.ToLower(v.Title+" "+v.Cases[0].Title+" "+v.Cases[0].LanternGroup), "частичн")
	}
	boundaries := func(c SnowCase) []float64 {
		var points []float64
		add := func(p SnowRoofPart, dx float64) {
			if len(points) == 0 {
				points = append(points, dx)
			}
			switch p.Shape {
			case "gable", "vault":
				points = append(points, dx+p.Span/2)
			case "skylight":
				b := (p.Span - p.SkylightWidth) / 2
				points = append(points, dx+b, dx+b+p.SkylightWidth)
			}
			points = append(points, dx+p.Span)
		}
		if c.LocalRoof != nil {
			add(*c.LocalRoof, 0)
		} else {
			l, r := snowPairParts(s)
			add(l, 0)
			add(r, l.Span)
		}
		return points
	}
	for _, v := range views {
		if !isPartial(v) {
			out = append(out, v)
			continue
		}
		c := v.Cases[0]
		if len(c.Intervals) == 0 || len(c.PlanRegions) > 0 || len(c.Polar) > 0 || c.PlanMask != nil {
			out = append(out, v)
			continue
		}
		xs := boundaries(c)
		n := len(xs) - 1
		if n < 2 || n > 8 {
			out = append(out, v)
			continue
		}
		found := false
		for _, base := range views {
			if isPartial(base) || len(base.Cases) != len(v.Cases) || base.RoofGroup != v.RoofGroup {
				continue
			}
			bc := base.Cases[0]
			if bc.StepDrift || strings.Contains(bc.Title, "местн") || bc.LocalRoof == nil && c.LocalRoof != nil || bc.LocalRoof != nil && c.LocalRoof == nil {
				continue
			}
			if bc.LocalRoof != nil && c.LocalRoof != nil && bc.LocalRoof.Shape != c.LocalRoof.Shape {
				continue
			}
			for bits := 1; bits < (1<<n)-1; bits++ {
				var m []SnowInterval
				var names []string
				for i := 0; i < n; i++ {
					u := 0.
					if bits&(1<<i) != 0 {
						u = 1
						names = append(names, strconv.Itoa(i+1))
					}
					m = append(m, snowMuInterval(xs[i], xs[i+1], u))
				}
				good := true
				for i, q := range v.Cases {
					p := base.Cases[i]
					if q.LanternZone != p.LanternZone || !snowSameCE(s, q, p) || !snowNormSameProfile(q.Intervals, snowNormMaskedProfile(p.Intervals, m)) {
						good = false
						break
					}
				}
				if !good {
					continue
				}
				var geom []string
				for i := 0; i < n; i++ {
					geom = append(geom, fmt.Sprintf("%d: %s–%s", i+1, word68Number(xs[i], 3), word68Number(xs[i+1], 3)))
				}
				g := strings.Join(geom, "; ")
				name := strings.Join(names, ", ")
				label := v.Title
				if i := strings.Index(label, ". "); i >= 0 {
					label = label[:i]
				}
				name = label + ": " + name
				idx := -1
				for i, r := range rows {
					if r.base == base.Title && r.zones == g {
						idx = i
						break
					}
				}
				if idx < 0 {
					rows = append(rows, row{base.Title, g, []string{name}})
				} else {
					dup := false
					for _, p := range rows[idx].masks {
						dup = dup || p == name
					}
					if !dup {
						rows[idx].masks = append(rows[idx].masks, name)
					}
				}
				found = true
				break
			}
			if found {
				break
			}
		}
		if !found {
			out = append(out, v)
		}
	}
	if len(rows) == 0 {
		return out, ""
	}
	data := [][]string{}
	for _, r := range rows {
		data = append(data, []string{snow692Title(r.base), r.zones, strings.Join(r.masks, "; ")})
	}
	note := snowWordParagraph("На нагруженных участках сохраняются ординаты исходной эпюры, на остальных нагрузка равна нулю.")
	return out, note + snow68Table("Частичные загружения", []string{"Исходная эпюра", "Участки x, м", "Нагруженные участки"}, data, []int{3300, 3400, 2800})
}
func snowPairSameLevelNote(s SnowCalc) string {
	if s.RightRoof == nil {
		return ""
	}
	l, r := snowPairParts(s)
	h := math.Abs(l.EdgeLevel - r.EdgeLevel)
	if s.StepGap == 0 && h > 1e-6 && h < s.Ground/2 && (snowGeneralPairApplied(s) || snowB7Applied(s)) {
		return fmt.Sprintf("Перепад h=%s м < Sg/2=%s м: местная нагрузка у перепада не учитывается (примечание 3 к Б.8). Для выбора общей схемы покрытия принимаем малый перепад как незначительный; фактическая геометрия сохранена.", decimalInput(h, 3), decimalInput(s.Ground/2, 3))
	}
	return ""
}
