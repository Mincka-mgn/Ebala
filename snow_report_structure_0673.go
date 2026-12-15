package main

import (
	"fmt"
	"reflect"
	"strings"
)

const snowJointNote0673 = "Данное загружение прикладывать только на участке продольного сопряжения левого и правого покрытий. За его пределами рассматривать самостоятельные загружения соответствующего покрытия."

// Classify presentation, not numerical load cases. In particular, the B.8
// flag is not enough when the resulting diagram agrees with an ordinary case.
func snowPairInfluence0673(s SnowCalc, v SnowLoadView) bool {
	if s.RightRoof == nil || s.RightRoof.Shape == "none" || s.RoofAssembly != nil {
		return false
	}
	for _, c := range v.Cases {
		if c.StepDrift && c.LocalRoof != nil {
			same := false
			for _, a := range s.Cases {
				if a.StepDrift || a.LocalRoof == nil || a.RoofGroup != c.RoofGroup {
					continue
				}
				if snowNormSameProfile(a.Intervals, c.Intervals) &&
					snowNormSameProfile(a.Cross, c.Cross) &&
					reflect.DeepEqual(a.Polar, c.Polar) &&
					reflect.DeepEqual(a.PlanMask, c.PlanMask) && reflect.DeepEqual(a.PlanRegions, c.PlanRegions) &&
					snowSameCE(s, a, c) {
					same = true
					break
				}
			}
			if !same {
				return true
			}
		}
		// Aligned lanterns (N-02.2): the shared middle strip or selection
		// of both outside strips is generated only by the paired mask.
		// Single outside-strip cases remain ordinary individual partial loads.
		if c.LocalRoof == nil && s.Shape == "skylight" && s.RightRoof.Shape == "skylight" {
			if _, mask, ok := strings.Cut(c.LanternGroup, " — частичное загружение: "); ok {
				if strings.Contains(mask, "средний") || mask == "левый, правый" {
					return true
				}
			}
		}
	}
	return false
}

func snowWordResultSection0673(mode wordReportMode) string {
	if mode == wordReportBrief {
		return "3"
	}
	return "4"
}

type snowWordView0673 struct {
	View                 SnowLoadView
	Number, GroupHeading string
}

// Keep the original UI loading numbers, independently of report hierarchy.
func snowWordViews0673(s SnowCalc, views []SnowLoadView, root string) []snowWordView0673 {
	type group struct {
		name  string
		items []SnowLoadView
	}
	var groups []group
	paired := s.RightRoof != nil && s.RightRoof.Shape != "none" && s.RoofAssembly == nil
	if paired {
		groups = []group{{name: "Левый пролёт"}, {name: "Правый пролёт"}, {name: "Общие загружения"}}
		for _, v := range views {
			side := 0
			if len(v.Cases) > 0 {
				side = snowContextActive(s, v.Cases[0])
			}
			index := 2
			if side == 1 || side == 2 {
				index = side - 1
			}
			groups[index].items = append(groups[index].items, v)
		}
	} else {
		hasGroups := false
		for _, v := range views {
			hasGroups = hasGroups || v.RoofGroup != ""
		}
		if !hasGroups {
			out := make([]snowWordView0673, 0, len(views))
			for i, v := range views {
				out = append(out, snowWordView0673{View: v, Number: fmt.Sprintf("%s.%d", root, i+1)})
			}
			return out
		}
		for _, v := range views {
			name := v.RoofGroup
			if name == "" {
				name = "Общие загружения"
			}
			index := -1
			for i, g := range groups {
				if g.name == name {
					index = i
					break
				}
			}
			if index < 0 {
				index = len(groups)
				groups = append(groups, group{name: name})
			}
			groups[index].items = append(groups[index].items, v)
		}
	}
	out := make([]snowWordView0673, 0, len(views))
	if paired && len(groups[0].items) == 0 && len(groups[1].items) == 0 {
		for i, v := range groups[2].items {
			out = append(out, snowWordView0673{View: v, Number: fmt.Sprintf("%s.%d", root, i+1)})
		}
		return out
	}
	n := 0
	for _, g := range groups {
		if len(g.items) == 0 {
			continue
		}
		n++
		number := fmt.Sprintf("%s.%d", root, n)
		for j, v := range g.items {
			x := snowWordView0673{View: v, Number: fmt.Sprintf("%s.%d", number, j+1)}
			if j == 0 {
				x.GroupHeading = number + ". " + g.name
			}
			out = append(out, x)
		}
	}
	return out
}
