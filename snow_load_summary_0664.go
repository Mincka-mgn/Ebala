package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

const snowPartialReportNote0664 = "Частичные загружения приведены для полноты расчёта. Согласно п. 10.4 СП 20.13330.2016, их необходимо учитывать только в тех случаях, когда частичное загружение покрытия создаёт более неблагоприятные условия работы конструкций. Это характерно, например, для неразрезных балок, многопролётных рам, арок, сводов, куполов и висячих покрытий. Необходимость проверки определяется проектировщиком с учётом конструктивной схемы сооружения."
const snowPairReportNote0664 = "При расчёте несущих конструкций необходимо рассматривать все возможные сочетания снеговых загружений смежных покрытий: каждое загружение левого покрытия должно рассматриваться совместно с каждым загружением правого покрытия."

// Strip only presentation numbering and roof prefixes, never normative variants.
func snowCleanLoadName0664(t string) string {
	t = strings.TrimSpace(t)
	for {
		old := t
		for _, p := range []string{"Левое покрытие", "Правое покрытие", "Верхнее покрытие", "Нижнее покрытие", "Левый пролёт", "Правый пролёт"} {
			if strings.HasPrefix(t, p+" · ") {
				t = strings.TrimSpace(strings.TrimPrefix(t, p+" · "))
			}
			if strings.HasPrefix(t, p+":") {
				t = strings.TrimSpace(strings.TrimPrefix(t, p+":"))
			}
		}
		if i := strings.Index(t, ". "); i >= 0 {
			p := strings.TrimPrefix(t[:i], "Загружение ")
			p = strings.TrimPrefix(strings.TrimPrefix(p, "L"), "R")
			if _, e := strconv.Atoi(p); e == nil {
				t = strings.TrimSpace(t[i+2:])
			}
		}
		if old == t {
			break
		}
	}
	// Normalize grammar, not engineering description.
	for _, p := range [][2]string{{"Равномерная", "Равномерное"}, {"Неравномерная", "Неравномерное"}, {"Симметричная", "Симметричное"}, {"Несимметричная", "Несимметричное"}, {"Частичная нагрузка", "Частичное загружение"}} {
		if strings.HasPrefix(t, p[0]) {
			t = p[1] + strings.TrimPrefix(t, p[0])
			break
		}
	}
	for _, p := range []string{"Равномерное", "Неравномерное", "Симметричное", "Несимметричное", "Частичное"} {
		if strings.HasPrefix(t, p+" загружение") {
			t = p + strings.TrimPrefix(t, p+" загружение")
			break
		}
	}
	if t != "" {
		r := []rune(t)
		r[0] = unicode.ToUpper(r[0])
		t = string(r)
	}
	return t
}

// Count distinct displayed loading arrangements, not simultaneous longitudinal sections.
// Full includes non-uniform load over the full footprint; local drift is separate.
func snowLoadKind0664(v SnowLoadView) int {
	t := strings.ToLower(v.Title)
	if strings.Contains(t, "частичн") {
		return 1
	}
	for _, c := range v.Cases {
		if c.StepDrift {
			return 2
		}
	}
	if strings.Contains(t, "местн") || strings.Contains(t, "снегомеш") || strings.Contains(t, "перепад") {
		return 2
	}
	// Some older cases carry only the normative source, not a descriptive title.
	// Combined lantern full-load cases also cite 10.4, so do not classify by source alone.
	if !strings.Contains(t, "полн") {
		for _, c := range v.Cases {
			if strings.Contains(strings.ToLower(c.Source), "10.4") && !strings.Contains(strings.ToLower(c.LanternGroup), "полн") {
				return 1
			}
		}
	}
	return 0
}
func snowLoadSummary0664(s SnowCalc, views []SnowLoadView) string {
	var b strings.Builder
	var count [3][3]int // group 0=single/shared, 1=left, 2=right
	paired := s.RightRoof != nil && s.RightRoof.Shape != "none" && s.RoofAssembly == nil
	for _, v := range views {
		g := 0
		if paired && len(v.Cases) > 0 {
			g = snowContextActive(s, v.Cases[0])
			if g < 0 || g > 2 {
				g = 0
			}
		}
		count[g][snowLoadKind0664(v)]++
	}
	total := func(g int) int { return count[g][0] + count[g][1] + count[g][2] }
	if paired && total(1)+total(2) > 0 {
		rows := [][]string{}
		for i, label := range []string{"Полные", "Частичные", "Местные (перепад высот и др.)"} {
			if i > 0 && count[1][i]+count[2][i] == 0 {
				continue
			}
			rows = append(rows, []string{label, strconv.Itoa(count[1][i]), strconv.Itoa(count[2][i])})
		}
		rows = append(rows, []string{"Итого", strconv.Itoa(total(1)), strconv.Itoa(total(2))})
		b.WriteString(snow68Table("", []string{"Расчётные загружения", "Левое покрытие", "Правое покрытие"}, rows, []int{4500, 2500, 2500}))
		if total(0) > 0 {
			b.WriteString(snowWordParagraph(fmt.Sprintf("Совместные схемы для обоих покрытий (не входят в число независимых загружений): %d, в том числе полных — %d, частичных — %d, местных — %d.", total(0), count[0][0], count[0][1], count[0][2])))
		}
		if total(1) > 0 && total(2) > 0 {
			b.WriteString(snowWordParagraph(snowPairReportNote0664))
			for _, c := range s.Cases {
				if c.StepDrift && c.LocalRoof != nil {
					b.WriteString(snowWordParagraph("Местная эпюра снегового мешка является самостоятельным вариантом нижнего покрытия и не прибавляется к его обычным эпюрам."))
					break
				}
			}
			if snowHasStepGroups(s) && s.StepGap > 1.5 {
				b.WriteString(snowWordParagraph("При разрыве более 1,5 м нагрузки определяются независимо; совместные сочетания рассматриваются для общих несущих конструкций."))
			}
		}
	} else {
		b.WriteString(snowWordParagraph(fmt.Sprintf("Число вариантов снегового загружения: %d.", len(views))))
		t := fmt.Sprintf("В том числе полных — %d", count[0][0])
		if count[0][1] > 0 {
			t += fmt.Sprintf(", частичных — %d", count[0][1])
		}
		if count[0][2] > 0 {
			t += fmt.Sprintf(", местных — %d", count[0][2])
		}
		b.WriteString(snowWordParagraph(t + "."))
	}
	if count[0][1]+count[1][1]+count[2][1] > 0 {
		b.WriteString(snowWordParagraph(snowPartialReportNote0664))
	}
	return b.String()
}
