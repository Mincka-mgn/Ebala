package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Report-only numbering: retained diagrams first, compressed partial cases last.
// The original cases and their numerical arrays remain untouched.
func snow693NumberViews(s SnowCalc, views []SnowLoadView) []SnowLoadView {
	kept, _ := snowCompactReport(s, views)
	order, _ := snow693Sections(s, kept, "4")
	assigned := make([]bool, len(views))
	out := append([]SnowLoadView(nil), views...)
	counters := map[string]int{}
	assign := func(i int) {
		v := views[i]
		prefix := ""
		if s.RightRoof != nil && s.RightRoof.Shape != "none" && s.RoofAssembly == nil && len(v.Cases) > 0 {
			switch snowContextActive(s, v.Cases[0]) {
			case 1:
				prefix = "L"
			case 2:
				prefix = "R"
			}
		}
		counters[prefix]++
		name := snowCleanLoadName0664(snow692Title(v.Title))
		if len(v.Cases) > 0 && len(v.Cases[0].Boundary) > 0 && !strings.Contains(name, "граничный уклон") {
			name += snow694Suffix(v.Cases[0].Boundary)
		}
		name = strings.ReplaceAll(name, "Обязательная неравномерная", "Неравномерное")
		name = strings.ReplaceAll(name, "Проверочная неравномерная", "Неравномерное")
		name = strings.ReplaceAll(name, " (фаза 1)", " (положение 1)")
		name = strings.ReplaceAll(name, " (фаза 2)", " (положение 2)")
		name = strings.ReplaceAll(name, "Вариант 3 Накопление у конька", "Накопление у конька (вариант 3 рисунка Б.1)")
		name = strings.ReplaceAll(name, "Вариант 3 Б.1. Накопление у конька", "Накопление у конька (вариант 3 рисунка Б.1)")
		out[i].Title = fmt.Sprintf("Загружение %s%d. %s", prefix, counters[prefix], name)
		assigned[i] = true
	}
	for _, section := range order {
		for i, v := range views {
			if !assigned[i] && v.Title == section.View.Title && v.RoofGroup == section.View.RoofGroup {
				assign(i)
				break
			}
		}
	}
	for i := range views {
		if !assigned[i] {
			assign(i)
		}
	}
	return out
}
func snow693Sections(s SnowCalc, views []SnowLoadView, root string) ([]snowWordView0673, string) {
	var normal, partial []SnowLoadView
	for _, v := range views {
		if strings.Contains(strings.ToLower(v.Title), "частичн") {
			partial = append(partial, v)
		} else {
			normal = append(normal, v)
		}
	}
	out := snowWordViews0673(s, normal, root)
	next := 1
	for _, sec := range out {
		parts := strings.Split(sec.Number, ".")
		n, _ := strconv.Atoi(parts[len(strings.Split(root, "."))])
		if n >= next {
			next = n + 1
		}
	}
	pr := fmt.Sprintf("%s.%d", root, next)
	return append(out, snowWordViews0673(s, partial, pr)...), pr
}
func snow693LoadNumber(title string) string {
	if a, _, ok := strings.Cut(title, ". "); ok {
		return a
	}
	return title
}

// A uniform load on the whole roof, not a local or partially loaded diagram.
func snow693Purlin(v SnowLoadView) bool {
	if len(v.Cases) == 0 || snowLoadKind0664(v) != 0 {
		return false
	}
	for _, c := range v.Cases {
		if c.StepDrift || len(c.Intervals) == 0 || len(c.Polar) > 0 || len(c.PlanRegions) > 0 || c.PlanMask != nil || c.Sector != nil {
			return false
		}
		mu := c.Intervals[0].Mu
		if mu <= 0 {
			return false
		}
		for _, q := range c.Intervals {
			if math.Abs(q.Mu-mu) > 1e-9 || math.Abs(q.endMu()-mu) > 1e-9 {
				return false
			}
		}
	}
	return true
}

const snow693PurlinNote = "При расчёте прогонов покрытия значения снеговой нагрузки данного равномерного загружения следует умножать на коэффициент 1,1 согласно примечанию 4 к п. 10.4 СП 20.13330.2016."
const snow693DriftNote = "Снеговой мешок является самостоятельным загружением нижнего покрытия (его не требуется прибавлять к другим эпюрам нижнего покрытия)."

func snow693GeometryTable(title, shape string, rows [][]string, step bool, upper ...bool) string {
	out := make([][]string, 0, len(rows))
	for _, r := range rows {
		if len(r) < 2 {
			continue
		}
		label := r[0]
		symbol := "—"
		switch {
		case strings.Contains(label, "фонаря lф"):
			symbol = "a"
		case strings.Contains(label, "фонаря hф"):
			symbol = "h₁"
		case strings.Contains(label, "фонаря fф"):
			symbol = "f"
		case strings.Contains(label, "основного ската"):
			symbol = "h"
		case strings.Contains(label, "Верхний участок L1"):
			symbol = "l₁"
		case strings.Contains(label, "Нижний участок L2"):
			symbol = "l₂"
		case strings.Contains(label, "Пролёт L") || strings.Contains(label, "Пролёт l"):
			symbol = "l"
			if shape == "vault" || shape == "multi_vault" || shape == "multi_gable" {
				symbol = "L"
			}
			if strings.Contains(label, "L1") && step {
				symbol = "l₁"
			} else if strings.Contains(label, "L2") && step {
				symbol = "l₂"
			}
		case strings.Contains(label, "Длина покрытия B") || strings.Contains(label, "Длина B"):
			symbol = "B"
			if step {
				symbol = "a"
			}
		case strings.Contains(label, "Высота до конька") || strings.Contains(label, "Высота до вершины") || strings.Contains(label, "Высота от земли до") || strings.Contains(label, "Высота верхнего покрытия") || strings.Contains(label, "Высота верхней точки") || strings.Contains(label, "Высота до верхней кромки"):
			symbol = "H"
			if strings.Contains(label, "H₁") {
				symbol = "H₁"
			} else if strings.Contains(label, "H₂") {
				symbol = "H₂"
			}
		case strings.Contains(label, "Диаметр D"):
			symbol = "d (10.8); D (прил. Б)"
		case strings.Contains(label, "Радиус конуса r"):
			symbol = "r"
		case strings.Contains(label, "Разрыв δ"):
			symbol = "δ"
		case strings.Contains(label, "Разность отметок h") || strings.Contains(label, "Высота парапета h"):
			symbol = "h"
		case strings.Contains(label, "Отметка кромки Z1"):
			symbol = "Z₁"
		case strings.Contains(label, "Отметка кромки Z2"):
			symbol = "Z₂"
		case strings.Contains(label, "Угол касательной α₁"):
			symbol = "α₁"
		case strings.Contains(label, "Уклон") || strings.Contains(label, "Угол наклона"):
			symbol = "α"
		case strings.Contains(label, "Подъём") || strings.Contains(label, "Стрела подъёма"):
			symbol = "f"
			if shape == "gable" || shape == "mono" || shape == "multi_gable" {
				symbol = "h"
			}
		case strings.Contains(label, "Высота ската h"):
			symbol = "h"
		case strings.Contains(label, "Ширина центральной зоны b"):
			symbol = "b"
		case strings.Contains(label, "Число") && strings.Contains(label, "пролёт"):
			symbol = "n"
		case strings.Contains(label, "Шаг") && strings.Contains(label, "шеда"):
			symbol = "l"
		case strings.Contains(label, "Полная ширина"):
			symbol = "n·l"
		case strings.Contains(label, "Размер вдоль снегопереноса"):
			symbol = "L"
		case strings.Contains(label, "Размер поперёк снегопереноса"):
			symbol = "B"
		case strings.Contains(label, "Шаг β"):
			symbol = "Δβ"
		case strings.Contains(label, "f/D"):
			symbol = "f/D"
		case strings.Contains(label, "H−f"):
			symbol = "H−f"
		}
		if step && len(upper) > 0 {
			if strings.Contains(label, "Пролёт L") {
				if upper[0] {
					symbol = "l₁"
				} else {
					symbol = "l₂"
				}
			}
			if strings.Contains(label, "Длина покрытия B") && upper[0] {
				symbol = "B"
			}
		}
		out = append(out, []string{label, symbol, r[1]})
	}
	return snow68Table(title, []string{"Параметр", "Обозначение в формулах СП", "Значение"}, out, []int{4450, 2500, 2550})
}

var snow693ParagraphRE = regexp.MustCompile("(?s)<w:p>.*?</w:p>")

func snow693FigureLayout(body string) string {
	// The existing exporters emit caption first. Move it after its associated
	// image, preserving relationships and figure numbering.
	var out strings.Builder
	loc := snow693ParagraphRE.FindAllStringIndex(body, -1)
	last := 0
	for i := 0; i < len(loc); i++ {
		a := loc[i]
		p := body[a[0]:a[1]]
		out.WriteString(body[last:a[0]])
		if strings.Contains(p, "Рисунок SNOW68_FIGURE.") && i+1 < len(loc) {
			b := loc[i+1]
			q := body[b[0]:b[1]]
			if strings.TrimSpace(body[a[1]:b[0]]) == "" && strings.Contains(q, "<w:drawing>") {
				q = snow693ImageCenter(q, true)
				p = strings.ReplaceAll(p, "<w:keepNext/>", "")
				p = strings.Replace(p, "</w:pPr>", `<w:jc w:val="center"/></w:pPr>`, 1)
				out.WriteString(q)
				out.WriteString(p)
				last = b[1]
				i++
				continue
			}
		}
		if strings.Contains(p, "<w:drawing>") {
			p = snow693ImageCenter(p, false)
		}
		out.WriteString(p)
		last = a[1]
	}
	out.WriteString(body[last:])
	return out.String()
}
func snow693ImageCenter(p string, keep bool) string {
	props := `<w:keepLines/>`
	if keep {
		props = `<w:keepNext/>` + props
	}
	props += `<w:jc w:val="center"/>`
	if strings.Contains(p, "<w:pPr>") {
		p = strings.ReplaceAll(p, "<w:keepNext/>", "")
		p = strings.ReplaceAll(p, "<w:keepLines/>", "")
		p = strings.Replace(p, "</w:pPr>", props+"</w:pPr>", 1)
	} else {
		p = strings.Replace(p, "<w:p>", "<w:p><w:pPr>"+props+"</w:pPr>", 1)
	}
	return p
}

// Display precision is separate from the full-precision calculation.
var snow693FinalNumber = regexp.MustCompile(`([=])(-?[0-9]+,[0-9]{4,})([^0-9]*)$`)

func snow695Angle(v float64) string {
	t := decimalInput(v, 1)
	if t == "-0" {
		return "0"
	}
	return t
}

var snow695AngleTextRE = regexp.MustCompile(`(-?[0-9]+[,.][0-9]{2,})°`)

func snow695AngleText(t string) string {
	return snow695AngleTextRE.ReplaceAllStringFunc(t, func(x string) string {
		v, e := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSuffix(x, "°"), ",", "."), 64)
		if e != nil {
			return x
		}
		return snow695Angle(v) + "°"
	})
}
func snow693EquationResult(t string) string {
	t = snow695AngleText(t)
	if strings.ContainsAny(t, "≤≥<>") {
		return t
	}
	return snow693FinalNumber.ReplaceAllStringFunc(t, func(m string) string {
		parts := snow693FinalNumber.FindStringSubmatch(m)
		v, e := strconv.ParseFloat(strings.ReplaceAll(parts[2], ",", "."), 64)
		if e != nil {
			return m
		}
		return parts[1] + word68Number(v, 3) + parts[3]
	})
}

func snow693PairCoefficientText(s SnowCalc, views []SnowLoadView) string {
	var b strings.Builder
	seen := map[string]bool{}
	for side := 1; side <= 2; side++ {
		for _, v := range views {
			for _, c := range v.Cases {
				active := snowContextActive(s, c)
				if active != side && active != 0 {
					continue
				}
				z := snowCaseCalc(s, c)
				if len(c.Boundary) > 0 || (word68Close(z.CE, s.CE) && word68Close(z.CT, s.CT)) {
					continue
				}
				key := fmt.Sprintf("%d:%g:%g", side, z.CE, z.CT)
				if seen[key] {
					continue
				}
				seen[key] = true
				name := []string{"", "левого пролёта", "правого пролёта"}[side]
				line := fmt.Sprintf("Для %s ce=%s, ct=%s.", name, word68Number(z.CE, 3), word68Number(z.CT, 3))
				if z.CE < 1 {
					line += " Снижение от сноса снега принято по пп. 10.6–10.9 СП 20.13330.2016."
				}
				if z.CT < 1 {
					line += " Неутеплённое покрытие с повышенным тепловыделением, уклоном более 3% и отводом талой воды (п. 10.10)."
				}
				b.WriteString(snowWordParagraph(line))
			}
		}
	}
	return b.String()
}
