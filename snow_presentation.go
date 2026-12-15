package main

import (
	"fmt"
	"strings"
)

// One engineering loading arrangement can comprise several longitudinal
// cross sections. The A/B/C sections act simultaneously.
type SnowLoadView struct {
	Title     string
	Note      string
	Cases     []SnowCase
	Zones     []string
	RoofGroup string
	// Presentation-only classification. The numerical cases are unchanged.
	MultiSpan bool
	JointNote string
}

func snowPresentations(s SnowCalc) []SnowLoadView {
	out := make([]SnowLoadView, 0, len(s.Cases))
	groups := map[string]int{}
	hasGroups := false
	for _, c := range s.Cases {
		if c.LanternGroup != "" {
			hasGroups = true
			break
		}
	}
	if hasGroups {
		for _, c := range s.Cases {
			if c.LanternGroup == "" {
				out = append(out, SnowLoadView{Title: snowLocalGroupTitle(c), Cases: []SnowCase{c}, RoofGroup: c.RoofGroup})
				continue
			}
			i, ok := groups[c.LanternGroup]
			if !ok {
				i = len(out)
				groups[c.LanternGroup] = i
				note := "Продольные зоны A, B, C действуют одновременно."
				if c.LocalRoof != nil || (s.Shape == "skylight" && (s.RightRoof == nil || s.RightRoof.Shape == "none")) {
					note += " Зона A имеет ширину 1,5 м по длине здания."
				}
				out = append(out, SnowLoadView{Title: c.LanternGroup, Note: note, RoofGroup: c.RoofGroup})
			}
			out[i].Cases = append(out[i].Cases, c)
			out[i].Zones = append(out[i].Zones, c.LanternZone)
		}
		return snowNumberRoofViews(s, out)
	}
	if s.Shape == "skylight" && (s.RightRoof == nil || s.RightRoof.Shape == "none") {
		used := map[int]bool{}
		for variant := 1; variant <= 9; variant++ {
			title := fmt.Sprintf("Вариант %d. Совместное загружение зон A, B, C", variant)
			if variant >= 3 && variant <= 6 {
				title = fmt.Sprintf("Частичное загружение: вариант %d, %s участок шириной b", (variant-3)/2+1, []string{"левый", "правый"}[(variant-3)%2])
			}
			if snowLanternFactors(s).mu3 < 1 && (variant == 2 || variant == 5 || variant == 6) {
				title += ". Реализация А (формула СП)"
			}
			if variant == 7 {
				title = "Вариант 2. Реализация Б (μ₃=1), совместное загружение зон A, B, C"
			}
			if variant >= 8 {
				title = "Частичное загружение: вариант 2, реализация Б (μ₃=1), " + []string{"левый", "правый"}[variant-8] + " участок шириной b"
			}
			v := SnowLoadView{Title: title, Note: "Зоны A, B и C действуют одновременно; зона A имеет ширину 1,5 м по длине здания."}
			for _, z := range []string{"A", "C"} {
				prefix := fmt.Sprintf("%d%s.", variant, z)
				for i, c := range s.Cases {
					if strings.HasPrefix(c.Title, prefix) {
						v.Cases = append(v.Cases, c)
						v.Zones = append(v.Zones, z)
						used[i] = true
					}
				}
			}
			if len(v.Cases) == 0 {
				continue
			}
			b := snowCase("Зона B", snowNormSource+", Б.3", "Зона B: μ=1,0", snowMuInterval(0, s.Span, 1))
			if (variant >= 3 && variant <= 6) || variant >= 8 {
				p := snowLanternFactors(s)
				x1, x2 := 0., p.b
				if variant == 4 || variant == 6 || variant == 9 {
					x1, x2 = p.b+p.a, s.Span
				}
				b.Intervals = snowLanternStrip(b.Intervals, s.Span, x1, x2)
				b.Note = "Зона B: μ=1 на выбранном участке шириной b, остальная площадь не загружена."
			}
			v.Cases = append(v.Cases, b)
			v.Zones = append(v.Zones, "B")
			// Display A, B, C in natural order.
			if len(v.Cases) == 3 {
				v.Cases[1], v.Cases[2] = v.Cases[2], v.Cases[1]
				v.Zones[1], v.Zones[2] = v.Zones[2], v.Zones[1]
			}
			out = append(out, v)
		}
		for i, c := range s.Cases {
			if !used[i] {
				out = append(out, SnowLoadView{Title: c.Title, Cases: []SnowCase{c}})
			}
		}
		return snowNumberRoofViews(s, out)
	}
	for _, c := range s.Cases {
		if c.RoofGroup == "" && s.Shape == "vault" && strings.Contains(strings.ToLower(c.Title), "зеркальн") {
			continue
		}
		title := strings.ReplaceAll(c.Title, "Б.1. ", "")
		v := SnowLoadView{Title: title, Cases: []SnowCase{c}, RoofGroup: c.RoofGroup}
		if s.Shape == "hanging" {
			v.Note = c.Note
		}
		if c.RoofGroup != "" {
			v.Title = snowLocalGroupTitle(c)
			v.Note = ""
		}
		if s.Shape == "vault" && (strings.Contains(strings.ToLower(c.Title), "несимметричн") || strings.HasPrefix(c.Title, "Частичное загружение")) {
			v.Note = "Данная схема снегового загружения может применяться также в зеркальном отображении."
		}
		out = append(out, v)
	}
	return snowNumberRoofViews(s, out)
}
func snowNumberRoofViews(s SnowCalc, views []SnowLoadView) []SnowLoadView {
	if s.RoofAssembly != nil {
		return views
	}
	for i := range views {
		t := views[i].Title
		// Remove a legacy leading case number (not the normative variant inside
		// the title) and use the same independent loading number in UI and Word.
		for n := 1; n <= 9; n++ {
			t = strings.TrimPrefix(t, fmt.Sprintf("%d. ", n))
		}
		views[i].Title = fmt.Sprintf("Загружение %d. %s", i+1, t)
	}
	return views
}

func (v SnowLoadView) zoneTitle(index int) string {
	if index >= len(v.Zones) || v.Zones[index] == "" {
		return ""
	}
	zone := "Зона " + v.Zones[index]
	if v.Zones[index] == "C" && strings.Contains(v.Cases[index].Source, "Б.3") && !strings.Contains(v.Cases[index].Source, "Б.7") {
		loading := strings.ToLower(v.Title)
		if strings.Contains(loading, "частичное") {
			return zone
		}
		if strings.Contains(loading, "вариант 1") {
			return zone + ". По бокам фонаря и сам фонарь"
		}
		if strings.Contains(loading, "вариант 2") {
			return zone + ". У боковых стенок фонаря"
		}
	}
	return zone
}

func (v SnowLoadView) MaxMu() float64 {
	max := 0.
	for _, c := range v.Cases {
		if c.PeakMu > max {
			max = c.PeakMu
		}
		for _, interval := range c.Intervals {
			if interval.maxMu() > max {
				max = interval.maxMu()
			}
		}
	}
	return max
}
