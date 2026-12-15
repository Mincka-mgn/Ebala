package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func snowGeometryNarrative(s SnowCalc) string {
	if s.RoofAssembly != nil {
		return fmt.Sprintf("Многопролётное покрытие: %d пролётов, общая ширина %s м, длина %s м.", len(s.RoofAssembly.Spans), decimalInput(s.Span, 3), decimalInput(s.Width, 3))
	}
	if snowSpecialShape(s.Shape) {
		return strings.Join(snowSpecialNotes(s), " ")
	}
	switch s.Shape {
	case "step":
		u, l := s.stepRoofs()
		return fmt.Sprintf("Верхняя кровля: %s, L1=%s м, α1=%s°, h1=%s м, Z1=%s м. Нижняя кровля: %s, L2=%s м, α2=%s°, h2=%s м, Z2=%s м. Перепад H=%s м. Длина B=%s м.", snowShapeTitle(u.Shape), decimalInput(u.Span, 2), decimalInput(u.resolvedAngle(), 1), decimalInput(u.Rise, 2), decimalInput(u.EdgeLevel, 2), snowShapeTitle(l.Shape), decimalInput(l.Span, 2), decimalInput(l.resolvedAngle(), 1), decimalInput(l.Rise, 2), decimalInput(l.EdgeLevel, 2), decimalInput(s.H, 2), decimalInput(s.Width, 2))
	case "skylight":
		return fmt.Sprintf("Кровля с фонарём: L=%s м, B=%s м, lф=%s м (ширина фонаря), hф=%s м (высота стенки), fф=%s м (подъём покрытия фонаря), α=%s° или f=%s м (основной скат).", decimalInput(s.Span, 2), decimalInput(s.Width, 2), decimalInput(s.SkylightWidth, 2), decimalInput(s.H, 2), decimalInput(s.LanternRise, 2), decimalInput(s.Angle, 1), decimalInput(s.Rise, 2))
	case "shed":
		return fmt.Sprintf("Шедовое покрытие: n=%d пролётов с шагом L=%s м; длина кровли B=%s м; отметка конька H=%s м над землёй.", s.Count, decimalInput(s.Span, 2), decimalInput(s.Width, 2), decimalInput(s.RoofHeight, 2))
	case "sphere_cone":
		return fmt.Sprintf("Сфера с конусом: H=%s м, f=%s м, D=%s м, α=%s°, r=%s м. Модель: касательное сопряжение сферической и конической частей; α₁=%s°, отметка стенки H−f=%s м; шаг β=%s°.", decimalInput(s.RoofHeight, 3), decimalInput(s.H, 3), decimalInput(s.Span, 3), snow695Angle(s.Angle), decimalInput(s.SkylightWidth, 3), decimalInput(sphereConeTangentAngle(s), 1), decimalInput(s.RoofHeight-s.H, 3), snow695Angle(s.BetaStep))
	case "parapet":
		return fmt.Sprintf("Плоское покрытие с парапетом: высота парапета h=%s м; длина участка L=%s м; ширина B=%s м.", decimalInput(s.H, 2), decimalInput(s.Span, 2), decimalInput(s.Width, 2))
	case "multi_gable":
		return fmt.Sprintf("Число пролётов n=%d, L одного пролёта=%s м, B=%s м, уклон α=%s°, высота ската h=%s м.", s.Count, decimalInput(s.Span, 2), decimalInput(s.Width, 2), decimalInput(s.Angle, 1), decimalInput(s.Rise, 2))
	case "multi_vault":
		return fmt.Sprintf("Число пролётов n=%d, L одного пролёта=%s м, B=%s м, уклон α=%s°, подъём f=%s м.", s.Count, decimalInput(s.Span, 2), decimalInput(s.Width, 2), decimalInput(s.Angle, 1), decimalInput(s.Rise, 2))
	default:
		return fmt.Sprintf("Размеры: L=%s м, B=%s м, α=%s°, f/h=%s м.", decimalInput(s.Span, 2), decimalInput(s.Width, 2), decimalInput(s.Angle, 1), decimalInput(s.Rise, 2))
	}
}
func snowWordHeaderRow(values []string, widths []int) string {
	return tempTableHeaderRow(values, widths)
}
func snowWordRow(values []string, widths []int) string {
	return tempTableRow(values, widths)
}

var snowWordExtent = regexp.MustCompile(`cx="[0-9]+" cy="[0-9]+"`)

// Geometry images have exact height 3 cm while preserving original width/height.
func snowWordGeometryPicture(id int, data []byte) string {
	conf, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || conf.Height == 0 {
		return tempWordImageInline(id, 1400, 470)
	}
	cy := int64(2160000) // 6 cm at actual document scale
	cx := cy * int64(conf.Width) / int64(conf.Height)
	if cx > int64(5400000) {
		cx = 5400000
		cy = cx * int64(conf.Height) / int64(conf.Width)
	}
	pic := tempWordImageInline(id, conf.Width, conf.Height)
	pic = snowWordExtent.ReplaceAllString(pic, fmt.Sprintf(`cx="%d" cy="%d"`, cx, cy))
	return strings.Replace(pic, "<w:p>", `<w:p><w:pPr><w:keepLines/></w:pPr>`, 1)
}
func snow692NormPicture(id int, data []byte) string {
	conf, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || conf.Width <= 0 || conf.Height <= 0 {
		return snowWordGeometryPicture(id, data)
	}
	cx := int64(6300000)
	cy := cx * int64(conf.Height) / int64(conf.Width)
	if cy > 7200000 {
		cy = 7200000
		cx = cy * int64(conf.Width) / int64(conf.Height)
	}
	pic := tempWordImageInline(id, conf.Width, conf.Height)
	return snowWordExtent.ReplaceAllString(pic, fmt.Sprintf("cx=\"%d\" cy=\"%d\"", cx, cy))
}
func snowWordFormula(value string) string {
	return `<w:p><w:pPr><w:jc w:val="center"/><w:spacing w:before="120" w:after="120"/><w:keepLines/></w:pPr><w:r><w:rPr><w:rFonts w:ascii="Cambria Math" w:hAnsi="Cambria Math"/><w:sz w:val="26"/></w:rPr><w:t>` + tempXML(value) + `</w:t></w:r></w:p>`
}
func snowWordTable(title string, headers []string, rows [][]string, widths []int) string {
	var out strings.Builder
	if title != "" {
		out.WriteString(snowWordHeading(title))
	}
	out.WriteString(tempTableStart(widths))
	if len(headers) > 0 {
		out.WriteString(snowWordHeaderRow(headers, widths))
	}
	for _, r := range rows {
		out.WriteString(snowWordRow(r, widths))
	}
	out.WriteString(`</w:tbl>`)
	return out.String()
}
func snow68Table(title string, headers []string, rows [][]string, widths []int) string {
	var out strings.Builder
	if title != "" {
		if len(title) > 0 && title[0] >= '0' && title[0] <= '9' {
			out.WriteString(snowWordHeading(title))
			out.WriteString(snowWordHeading("Таблица SNOW68_TABLE. Исходные данные"))
		} else {
			out.WriteString(snowWordHeading("Таблица SNOW68_TABLE. " + title))
		}
	}
	if title == "" {
		out.WriteString(snowWordHeading("Таблица SNOW68_TABLE"))
	}
	out.WriteString(tempTableStart(widths))
	if len(headers) > 0 {
		out.WriteString(snowWordHeaderRow(headers, widths))
	}
	for _, r := range rows {
		out.WriteString(snowWordRow(r, widths))
	}
	out.WriteString(`</w:tbl>`)
	return out.String()
}
func snowWordAppend(s SnowCalc, imageCount *int, rel *strings.Builder, entries map[string]string, modes ...wordReportMode) (string, error) {
	body, err := snowWordAppendBody(s, imageCount, rel, entries, modes...)
	if err != nil {
		return "", err
	}
	return snow68NumberBody(snow693FigureLayout(snow695AngleText(snow692Text(body)))), nil
}
func snowWordAppendBody(s SnowCalc, imageCount *int, rel *strings.Builder, entries map[string]string, modes ...wordReportMode) (string, error) {
	mode := wordReportDetail(modes)
	if snowSpecialShape(s.Shape) {
		return snowSpecialWord(s, imageCount, rel, entries, mode)
	}
	if s.Shape == "parapet" {
		return snowParapetWordAppend(s, imageCount, rel, entries, mode)
	}
	brief := mode == wordReportBrief
	if len(s.Cases) == 0 {
		return "", fmt.Errorf("отсутствуют снеговые загружения")
	}
	var b strings.Builder
	title := snowShapeTitle(s.Shape)
	paired := s.RightRoof != nil && s.RightRoof.Shape != "none" && s.RoofAssembly == nil
	if paired {
		title = "Двухпролётное покрытие"
	}
	b.WriteString(snowWordHeading("1. Общие положения"))
	b.WriteString(snowWordParagraph(title))
	if snow694ZeroRoof(s) {
		table, scheme := "Б.1", "Б.1"
		if s.Shape == "cone" {
			table, scheme = "Б.3", "Б.12"
		}
		b.WriteString(snowWordParagraph(fmt.Sprintf("Согласно таблице %s схемы %s СП 20.13330.2016 при уклоне покрытия %s° коэффициент формы μ=0. Снеговая нагрузка на покрытие не учитывается.", table, scheme, decimalInput(math.Abs(s.Angle), 1))))
		return b.String(), nil
	}
	b.WriteString(snowWordParagraph(snow692Rounding))
	for _, warning := range s.BoundaryWarnings {
		b.WriteString(snowWordParagraph(warning))
	}
	if (s.Shape == "cone" || s.Shape == "dome") && snowAbove(s.Rise, s.RoofHeight) {
		return "", fmt.Errorf("Геометрия сохранённого расчёта несогласованна: H < f. Уточните высоту вершины и повторите расчёт.")
	}
	if warning := snowLongitudinalNotice(s); strings.Contains(warning, "не заданы") || strings.Contains(warning, "не формируем") {
		b.WriteString(snowWordParagraph("Неравномерное загружение 0,9/1,1 в продольном направлении не рассматривается."))
	} else if warning != "" {
		b.WriteString(snowWordParagraph(snow692Text(warning)))
	}
	if warning := snowPairWarning(s); warning != "" {
		b.WriteString(snowWordParagraph(snow692Text(warning)))
	}
	if notice := snowRidgeNotice(s); notice != "" {
		b.WriteString(snowWordParagraph(notice))
	}
	if warning := snowLargeRoofNotice(s); warning != "" {
		b.WriteString(snowWordParagraph(snow692Text(warning)))
	}
	b.WriteString(snowWordHeading("2. Исходные данные"))
	var figures strings.Builder
	roofFigures, err := snowWordInputGeometry(s)
	if err != nil {
		return "", err
	}
	for _, fig := range roofFigures {
		roof := fig.data
		if fig.title != "" {
			figures.WriteString(snow68FigureCaption(fig.title))
		}
		*imageCount++
		imgID := *imageCount
		entries[fmt.Sprintf("word/media/snow_%d.png", imgID)] = string(roof)
		fmt.Fprintf(rel, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/snow_%d.png"/>`, imgID, imgID)
		if fig.title == "" {
			figures.WriteString(snow68FigureCaption("Геометрия покрытия"))
		}
		figures.WriteString(snowWordGeometryPicture(imgID, roof))
	}
	// Plan of the longitudinal lantern zones is a separately approved resource.
	// The PNG preview is embedded in the DOCX; the editable original is shipped as SVG.
	if snowB7Applied(s) {
		plan, note, e := snow692B7Plan(s)
		if e != nil {
			return "", e
		}
		*imageCount++
		id := *imageCount
		entries[fmt.Sprintf("word/media/snow_%d.png", id)] = string(plan)
		fmt.Fprintf(rel, "<Relationship Id=\"rId%d\" Type=\"http://schemas.openxmlformats.org/officeDocument/2006/relationships/image\" Target=\"media/snow_%d.png\"/>", id, id)
		figures.WriteString(snow68FigureCaption("План зон A, B, C смежных пролётов (Б.7)"))
		figures.WriteString(snowWordGeometryPicture(id, plan))
		figures.WriteString(snowWordParagraph(note))
	} else if s.Shape == "skylight" || (s.RightRoof != nil && s.RightRoof.Shape == "skylight") {
		zoneFile := "snow_B3_lantern_zones_preview.png"
		if s.RightRoof != nil && s.RightRoof.Shape == "skylight" {
			zoneFile = "snow_B3_two_lantern_zones.png"
		}
		for _, p := range []string{filepath.Join(storageRoot(), "Resources", "SnowRoofs", zoneFile), filepath.Join("Resources", "SnowRoofs", zoneFile)} {
			if plan, e := os.ReadFile(p); e == nil {
				*imageCount++
				id := *imageCount
				entries[fmt.Sprintf("word/media/snow_%d.png", id)] = string(plan)
				fmt.Fprintf(rel, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/snow_%d.png"/>`, id, id)
				figures.WriteString(snow68FigureCaption("План зон A, B, C у продольных фонарей"))
				figures.WriteString(snowWordGeometryPicture(id, plan))
				break
			}
		}
	}
	if s.Shape == "dome" || s.Shape == "cone" || s.Shape == "sphere_cone" {
		fileName := map[string]string{"dome": "snow_B14_full.png", "cone": "snow_B15_full.png", "sphere_cone": "snow_B15a_full.png"}[s.Shape]
		for _, p := range []string{filepath.Join(storageRoot(), "Resources", "SnowRoofs", fileName), filepath.Join("Resources", "SnowRoofs", fileName)} {
			if data, e := os.ReadFile(p); e == nil {
				*imageCount++
				id := *imageCount
				entries[fmt.Sprintf("word/media/snow_%d.png", id)] = string(data)
				fmt.Fprintf(rel, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/snow_%d.png"/>`, id, id)
				figures.WriteString(snow68FigureCaption("СП 20.13330.2016, рисунок " + map[string]string{"dome": "Б.14", "cone": "Б.15", "sphere_cone": "Б.15а"}[s.Shape]))
				figures.WriteString(snow692NormPicture(id, data))
				break
			}
		}
	}
	geo := [][]string{{"Тип покрытия", snowShapeTitle(s.Shape)}, {snow06910HeightLabel(s.Shape, "H"), decimalInput(s.RoofHeight, 3)}, {"Пролёт L / диаметр D, м", decimalInput(s.Span, 3)}}
	if s.Shape == "cone" || s.Shape == "dome" || s.Shape == "sphere_cone" {
		geo[2][0] = "Диаметр D, м"
	} else if s.Shape == "shed" {
		geo[2][0] = "Шаг шеда l, м"
	} else if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		geo[2][0] = "Пролёт L1, м"
	} else {
		geo[2][0] = "Пролёт L, м"
	}
	if s.Shape != "sphere_cone" && s.Shape != "cone" && s.Shape != "dome" {
		geo = append(geo, []string{"Длина покрытия B, м", decimalInput(s.Width, 3)})
	}
	if s.Shape == "hanging" {
		geo = [][]string{{"Тип покрытия", snowShapeTitle(s.Shape)}, {"Пролёт l, м", decimalInput(s.Span, 3)}, {"Длина B, м", decimalInput(s.Width, 3)}, {"Ширина центральной зоны b, м", decimalInput(s.HangingWidth, 3)}, {"Снос и тепловой режим", "ce=1 и ct=1; отдельное снижение не применяется"}}
		if s.HangingWidth < s.Span {
			geo = append(geo, []string{"Частичные загружения", "По п. 10.4: половины и четверти плана; для варианта 3 только сторона 1,25μ₂. Исходные коэффициенты сохранены. Зеркальные положения не дублируются."})
		}
	}
	if s.Shape == "cone" || s.Shape == "dome" || s.Shape == "sphere_cone" {
		geo[1][0] = snow06910HeightLabel(s.Shape, "H")
		if s.Shape != "sphere_cone" {
			geo = append(geo, []string{"Высота стенки H−f, м", word68Number(s.RoofHeight-s.Rise, 3)})
		}
	}
	if s.Shape == "cone" {
		geo = append(geo, []string{"Уклон конуса α, °", snow695Angle(s.Angle)}, []string{"Подъём кровли f, м", decimalInput(s.Rise, 3)})
	}
	if s.Shape == "sphere_cone" {
		geo = append(geo, []string{"Подъём кровли f от стенки до конька, м", decimalInput(s.H, 3)}, []string{"Радиус конуса r, м", decimalInput(s.SkylightWidth, 3)}, []string{"Уклон конуса α, °", snow695Angle(s.Angle)}, []string{"Подъём конуса r·tan α, м", decimalInput(s.SkylightWidth*math.Tan(s.Angle*math.Pi/180), 3)}, []string{"Угол касательной α₁, °", decimalInput(sphereConeTangentAngle(s), 1)}, []string{"Условный подъём полной сферы fсферы = (D/2)·tg(α₁/2), м", decimalInput((s.Span/2)*math.Tan(sphereConeTangentAngle(s)*math.Pi/360), 3)}, []string{"Шаг β, °", snow695Angle(s.BetaStep)}, []string{"Отметка сопряжения со стенкой H−f, м", decimalInput(s.RoofHeight-s.H, 3)})
	}
	if s.Shape == "dome" {
		geo = append(geo, []string{"Подъём сферического купола f, м", decimalInput(s.Rise, 3)}, []string{"f/D", decimalInput(s.Rise/s.Span, 3)})
	}
	if s.Shape == "skylight" {
		geo = append(geo, []string{"Ширина фонаря lф, м", decimalInput(s.SkylightWidth, 3)}, []string{"Высота стенки фонаря hф, м", decimalInput(s.H, 3)}, []string{"Подъём покрытия фонаря fф, м", decimalInput(s.LanternRise, 3)}, []string{"Уклон основного покрытия α, °", snow695Angle(s.Angle)}, []string{"Подъём основного ската f, м", decimalInput(s.Rise, 3)})
	}
	if s.Shape == "flat" || s.Shape == "mono" || s.Shape == "gable" {
		geo = append(geo, []string{"Уклон покрытия α, °", snow695Angle(s.Angle)}, []string{"Подъём f, м", decimalInput(s.Rise, 3)})
	}
	if s.Shape == "vault" || s.Shape == "multi_vault" {
		geo = append(geo, []string{"Стрела подъёма f, м", decimalInput(s.Rise, 3)})
	}
	if s.Shape == "multi_gable" {
		geo = append(geo, []string{"Уклон α, °", snow695Angle(s.Angle)}, []string{"Высота ската h, м", decimalInput(s.Rise, 3)})
	}
	if s.Shape == "multi_gable" || s.Shape == "multi_vault" {
		geo = append(geo, []string{"Число пролётов n", fmt.Sprint(s.Count)}, []string{"Полная ширина n·L, м", decimalInput(float64(s.Count)*s.Span, 3)})
	}
	if s.Shape == "gable" {
		geo = append(geo, []string{"Устройства по коньку", yesSnow(s.RidgeEquipment)})
	}
	if s.Shape == "dome" {
		geo = append(geo, []string{"Шероховатость, препятствия на покрытии (условия варианта 3 по Б.11)", yesSnow(s.DomeObstacles)})
	}
	if s.Shape == "shed" {
		geo = append(geo, []string{"Число шедовых пролётов n", fmt.Sprint(s.Count)}, []string{"Шаг одного шеда l, м", decimalInput(s.Span, 3)}, []string{"Полная ширина n·l, м", decimalInput(float64(s.Count)*s.Span, 3)})
	}

	if s.Shape == "step" {
		upper, lower := s.stepRoofs()
		geo = append(geo, []string{"Верхний участок L1, м", decimalInput(upper.Span, 3)}, []string{"Профиль верхнего участка", snowShapeTitle(upper.Shape)}, []string{"Отметка кромки Z1, м", decimalInput(upper.EdgeLevel, 3)}, []string{"Нижний участок L2, м", decimalInput(lower.Span, 3)}, []string{"Профиль нижнего участка", snowShapeTitle(lower.Shape)}, []string{"Отметка кромки Z2, м", decimalInput(lower.EdgeLevel, 3)}, []string{"Разность отметок h, м", decimalInput(s.H, 3)})
	}
	geo = append(geo, snow692StepRow(s.LongitudinalSteps)...)
	var rightGeo [][]string
	if paired {
		for _, row := range geo {
			switch row[0] {
			case snow06910HeightLabel(s.Shape, "H"):
				row[0] = snow06910HeightLabel(s.Shape, "H₁")
			case "Длина покрытия B, м":
				row[0] = "Длина покрытия B1, м"
			case "Уклон покрытия α, °", "Уклон основного покрытия α, °":
				row[0] = "Уклон покрытия α1, °"
			case "Высота стенки фонаря hф, м":
				row[0] = "Высота стенки фонаря hф₁, м"
			case "Подъём покрытия фонаря fф, м":
				row[0] = "Подъём покрытия фонаря fф₁, м"
			case "Ширина фонаря lф, м":
				row[0] = "Ширина фонаря lф₁, м"
			}
		}
		p := *s.RightRoof
		rightGeo = [][]string{
			{"Тип покрытия", snowShapeTitle(p.Shape)},
			{snow06910HeightLabel(p.Shape, "H₂"), decimalInput(p.RoofHeight, 3)},
			{"Пролёт L2, м", decimalInput(p.Span, 3)},
			{"Длина покрытия B2, м", decimalInput(p.Width, 3)},
			{"Уклон покрытия α2, °", snow695Angle(p.resolvedAngle())},
			{"Подъём покрытия, м", decimalInput(p.Rise, 3)},
			{"Отметка кромки, м", decimalInput(p.EdgeLevel, 3)},
		}
		if p.Shape == "skylight" {
			rightGeo = append(rightGeo, []string{"Ширина фонаря lф₂, м", decimalInput(p.SkylightWidth, 3)}, []string{"Высота стенки фонаря hф₂, м", decimalInput(p.LanternHeight, 3)}, []string{"Подъём покрытия фонаря fф₂, м", decimalInput(p.LanternRise, 3)})
		}
		if p.Shape == "gable" {
			rightGeo = append(rightGeo, []string{"Устройства по коньку", yesSnow(p.RidgeEquipment)})
		}
		rightGeo = append(rightGeo, snow692StepRow(p.LongitudinalSteps)...)
		rightGeo = append(rightGeo, []string{"Тепловыделение (условия п. 10.10)", yesSnow(p.WarmRoof)})
	}

	if s.Shape == "double_step" && s.DoubleStep != nil {
		geo = snowDoubleStepInputRows(*s.DoubleStep)
	}
	commonGeo := [][]string{{"Открыто для прямого ветра (п. 10.6)", yesSnow(s.Exposed)}}
	if paired && snowHasStepGroups(s) && s.StepGap > 0 {
		commonGeo = append(commonGeo, []string{"Разрыв δ, м", decimalInput(s.StepGap, 3)})
	}
	geo = append(geo, []string{"Тепловыделение (условия п. 10.10)", yesSnow(s.WarmRoof)})
	if !paired {
		geo = append(geo, commonGeo...)
	}
	if s.RoofAssembly != nil {
		geo = snowAssemblyReportRows(*s.RoofAssembly)
		if len(s.Cases) > 0 && s.Cases[0].LanternGroup != "" {
			geo = append(geo, []string{"Продольная геометрия", "Одинаковая длина и совпадающие торцы фонарей."})
		}
	}
	climate := [][]string{{"Снеговой район", s.SiteLabel(), "СП 20.13330.2016, таблица 10.1"}, {"Вес снегового покрова Sg, кПа", snowWordLoad(s.Ground), "СП 20.13330.2016, таблица 10.1"}, {"Тип местности", s.Terrain, "СП 20.13330.2016, пункт 11.1.6"}, {"Средняя температура января, °C", snowTemperatureLabelCommon(s), snowClimateOrigin(s)}, {"Скорость ветра холодного периода, м/с", snowWindLabelCommon(s), snowClimateOrigin(s)}, {"Коэффициент сноса снега ce", decimalInput(s.CE, 3), "СП 20.13330.2016, пп. 10.6–10.9"}, {"Термический коэффициент ct", decimalInput(s.CT, 3), "СП 20.13330.2016, пункт 10.10"}, {"Коэффициент надёжности γf", decimalInput(s.Gamma, 3), "СП 20.13330.2016, пункт 10.12"}}
	if s.Shape == "cone" || s.Shape == "dome" {
		for i := range climate {
			if climate[i][0] == "Коэффициент сноса снега ce" {
				climate[i][1] = "По загружениям (см. ниже)"
			}
		}
	}
	if !s.ReducedApplicable() {
		climate = append(climate, []string{"Пониженная нормативная нагрузка", "Не вычисляется", snowJanuaryReductionReason(s)})
	}
	if s.CT == 1 {
		cause := "Не выполнены условия п. 10.10 СП 20.13330.2016: повышенное тепловыделение, уклон более 3% и отвод талой воды"
		if s.RightRoof != nil && s.RightRoof.Shape != "none" && (s.WarmRoof || s.RightRoof.WarmRoof) {
			cause = "У двух пролётов разные условия тепловыделения или уклона. Раздельное уменьшение не применяется: консервативно ct=1 для обоих пролётов."
		}
		climate = append(climate, []string{"Снижение по тепловыделению", "Не применяется", cause})
	} else {
		climate = append(climate, []string{"Снижение по тепловыделению", "Применяется, ct=0,8", "Пункт 10.10 СП 20.13330.2016"})
	}

	compact := [][]string{}
	for _, row := range climate {
		if row[0] == "Снижение по тепловыделению" {
			continue
		}
		compact = append(compact, row[:2])
	}
	compact = append(compact, snow692GroundRows(s)...)
	b.WriteString(snow68Table("2.1. Климатические данные и коэффициенты", []string{"Параметр", "Значение"}, compact, []int{5750, 3750}))
	b.WriteString(snowWordHeading("2.2. Геометрия покрытия"))

	b.WriteString(figures.String())
	if paired {
		geo = append(geo, []string{"Навес", yesSnow(s.LeftCanopy)})
		rightGeo = append(rightGeo, []string{"Навес", yesSnow(s.RightCanopy)})
		l, r := snowPairParts(s)
		drift := false
		for _, c := range s.Cases {
			drift = drift || c.StepDrift
		}
		b.WriteString(snow693GeometryTable("2.2.1. Левое покрытие", s.Shape, geo, drift, l.EdgeLevel > r.EdgeLevel))
		b.WriteString(snow693GeometryTable("2.2.2. Правое покрытие", s.RightRoof.Shape, rightGeo, drift, r.EdgeLevel > l.EdgeLevel))
		b.WriteString(snow693GeometryTable("2.2.3. Общие параметры", s.Shape, commonGeo, snowHasStepGroups(s)))
	} else {
		b.WriteString(snow693GeometryTable("", s.Shape, geo, snowHasStepGroups(s)))
	}

	b.WriteString(snowWordParagraph("Нагрузки отнесены к горизонтальной проекции."))
	if (s.RightRoof == nil || s.RightRoof.Shape == "none") && !snowHasStepGroups(s) {
		b.WriteString(snowWordParagraph("Загружения являются самостоятельными альтернативами и не суммируются."))
	}
	if !brief {
		b.WriteString(snowWordHeading("3. Методика расчёта"))
		b.WriteString(snowWordHeading("3.1. Расчётные формулы и коэффициенты"))
		if s.RoofAssembly == nil {
			b.WriteString(snow691Common(s))
		} else {
			b.WriteString(snow68Common(s))
		}
		seenMethod := map[string]bool{}
		sharedMethod := snow691ShapeCommon(s)
		if sharedMethod != "" {
			b.WriteString(sharedMethod)
		}
		for _, c := range s.Cases {
			if c.StepDrift || sharedMethod != "" {
				continue
			}
			local := snowCaseCalc(s, c)
			if snow68B1(local, c) {
				continue
			}
			method := snow68ShapeMethod(local)
			if method != "" && !seenMethod[method] {
				seenMethod[method] = true
				if c.LocalRoof != nil {
					b.WriteString(snowWordHeading(c.RoofGroup + " — общие зависимости"))
				}
				b.WriteString(method)
			}
		}
		if s.RoofAssembly != nil {
			for _, line := range snowAssemblyReportCoefficients(s) {
				b.WriteString(snowWordParagraph(snow692Text(line)))
			}
		}

	}
	resultSection := snowWordResultSection0673(mode)
	if brief {
		b.WriteString(snowWordHeading(resultSection + ". Результаты расчёта"))
	}
	views := snow693NumberViews(s, snowReportViews(s))

	vaultMirror := snow06911VaultMirror(s, views)
	views, compactMasks := snowCompactReport(s, views)
	if note := snowPairSameLevelNote(s); note != "" {
		b.WriteString(snowWordParagraph(note))
	}
	if snowB7Applied(s) {
		if snow06911HasB7b(s) {
			b.WriteString(snowWordParagraph("Местный занос Б.7б — самостоятельная схема."))
		}
	} else if note := snowStandardPairNote(s); note != "" {
		b.WriteString(snowWordParagraph(note))
	}
	if snow06911HasBoundary(s) {
		b.WriteString(snowWordParagraph("В пределах ±0,5° от нормативной границы дополнительно проверены не перекрытые исходными эпюрами загружения на точном граничном угле. Это принятое инженерное правило. Загружения самостоятельны; фактическая геометрия и исходные загружения сохранены. Для оценки работы конструкций рекомендуется проверить каждое из этих загружений."))
	}
	intro := ""
	if note := snow06912GapNote(s); note != "" {
		intro += " " + note
	}
	if s.Shape == "skylight" || (s.RightRoof != nil && s.RightRoof.Shape == "skylight") || s.RoofAssembly != nil && len(views) > 0 && len(views[0].Zones) > 0 {
		if !snowB7Applied(s) {
			intro += " Зоны A, B, C одного загружения действуют одновременно. Ширина зоны A — 1,5 м по длине здания."
		}
	}
	if vaultMirror != "" {
		intro += " " + vaultMirror
	}
	if snowHasStepGroups(s) && s.RightRoof != nil && s.RightRoof.Shape != "none" && s.RoofAssembly == nil {
		intro += " " + snowPairReportNote0664
	}
	if snowHasStepGroups(s) && (s.RightRoof == nil || s.RightRoof.Shape == "none" || s.RoofAssembly != nil) {
		intro += " " + strings.ReplaceAll(snowStepRule(s), " Местная эпюра снегового мешка является самостоятельным вариантом нижнего покрытия и не прибавляется к его обычным эпюрам.", "")
	}
	if strings.TrimSpace(intro) != "" {
		b.WriteString(snowWordParagraph(strings.TrimSpace(intro)))
	}
	if !brief {
		b.WriteString(snowWordHeading(resultSection + ". Результаты расчёта"))
	}
	if brief && (s.Shape == "cone" || s.Shape == "dome") {
		if note := snow06911RoundCEText(s); note != "" {
			b.WriteString(snowWordParagraph(note))
		}
	}
	coneBaseRef := ""
	seenTrace := map[string]bool{}
	methods := map[string]string{}

	sections, partialRoot := snow693Sections(s, views, resultSection)
	exampleShown := false
	singleOrdinate := snow06912SingleOrdinate(views)
	partialShown := false
	for _, section := range sections {
		if !partialShown && strings.HasPrefix(section.Number, partialRoot+".") {
			b.WriteString(snowWordHeading(partialRoot + ". Частичные загружения"))
			b.WriteString(snowWordParagraph("Частичные загружения учитываются при неблагоприятной работе конструкций согласно п. 10.4 СП 20.13330.2016."))
			partialShown = true
		}
		v := snow692ZoneViews(s, section.View)
		if section.GroupHeading != "" {
			b.WriteString(snowWordHeading(section.GroupHeading))
		}
		b.WriteString(snowWordHeading(section.Number + ". " + snow692Title(v.Title)))
		if snow693Purlin(v) {
			b.WriteString(snowWordParagraph(snow693PurlinNote))
		}
		if brief && len(v.Cases) > 0 && v.Cases[0].StepDrift {
			b.WriteString(snowWordParagraph(snow693DriftNote))
		}
		if brief {
			if note := snow68BriefApplication(s, v); note != "" {
				b.WriteString(snowWordParagraph(note))
			}
		}
		if v.Note != "" {
			note := snow06911Note(s, snow692Text(v.Note))
			if s.Shape == "vault" && (s.RightRoof == nil || s.RightRoof.Shape == "none") {
				note = strings.ReplaceAll(note, snow06911VaultMirrorPhrase, "")
			}
			if !brief && len(v.Cases) > 0 && snow68B1(snowCaseCalc(s, v.Cases[0]), v.Cases[0]) {
				for _, c := range v.Cases {
					note = strings.ReplaceAll(note, "Основание: "+snowNormReference(c.Source)+".", "")
				}
			}
			if strings.TrimSpace(note) != "" {
				b.WriteString(snowWordParagraph(strings.TrimSpace(note)))
			}
		}
		for j, c := range v.Cases {
			// Older saved cases may still refer to the disabled workbook export.
			c.Note = snow06911CaseNote(s, c)
			c.Note = snow06911Note(s, snow692Text(c.Note))
			c.Note = strings.ReplaceAll(c.Note, "Полное распределение приведено в отдельной полярной таблице Excel.", "Характерные значения приведены в полярной таблице.")
			c.Note = strings.ReplaceAll(c.Note, "полная таблица по полярным координатам в Excel.", "характерные значения по полярным координатам приведены в таблице.")
			c.Note = strings.ReplaceAll(c.Note, "таблицы Word и Excel содержат полярную сетку.", "в таблице приведены характерные точки расчётной полярной сетки.")
			zone := ""
			if title := v.zoneTitle(j); title != "" {
				if title == "Зона A и B" {
					title = "Зоны A и B"
				}
				zone = title + ". "
				b.WriteString(snowWordHeading(fmt.Sprintf("%s.%d. %s", section.Number, j+1, title)))
			}

			local := snowCaseCalc(s, c)
			if brief && c.CaseCE != nil && *c.CaseCE != s.CE && s.Shape != "cone" && s.Shape != "dome" {
				b.WriteString(snowWordParagraph("Коэффициент сноса для данного загружения ce=" + word68Number(local.CE, 3) + "."))
			}
			if len(c.Boundary) > 0 {
				b.WriteString(snow694BoundaryMethod(s, c, zone, brief))
			} else if !brief {
				if trace, ok := snow691FormMethod(s, c, zone); ok {
					if prior, seen := methods[trace]; seen && trace != "" {
						b.WriteString(snowWordParagraph("Общие зависимости приведены в подразделе " + prior + ". Распределение по данному загружению приведено на эпюре."))
					} else {
						methods[trace] = section.Number
						b.WriteString(trace)
					}
				} else if snow68B1(local, c) {
					b.WriteString(snow68B1Method(local, c, false))
				} else if s.Shape == "cone" {
					b.WriteString(snow68ConeMethod(s, c, coneBaseRef))
				} else {
					for _, line := range snowWordMuTrace(s, c, zone == "") {
						if strings.HasPrefix(line, "Дополнительные условия") || strings.HasPrefix(line, "Принятый вариант") {
							continue
						}
						if !strings.HasPrefix(line, "Нормативное основание") && line != c.Note {
							if seenTrace[line] {
								continue
							}
							seenTrace[line] = true
						}
						b.WriteString(snowWordParagraph(snow692Text(line)))
					}
				}
				if !c.StepDrift && !(strings.Contains(c.Source, "Б.8") && (strings.Contains(c.Source, "Б.3") || strings.Contains(c.Source, "Б.7"))) {
					b.WriteString(snow692VariablePoint(s, c))
				}
			} else if snow68B1(local, c) {
				b.WriteString(snow68B1Method(local, c, true))
			} else if c.Note != "" {
				// Preserve placement notes, even if they contain coefficients.
				b.WriteString(snowWordParagraph(snow692Text(c.Note)))
			}

			if !brief && !exampleShown {
				if mu, ok := snow06912FirstMu(s, c); ok {
					b.WriteString(snow06912LoadSubstitution(local, mu, singleOrdinate))
					exampleShown = true
				}
			}
			var values strings.Builder
			if polar, ok := snow692PolarMeridian(s, c); ok {
				values.WriteString(polar)
			} else if reuse, ok := snow68ConeReuse(s, c, coneBaseRef); ok {
				values.WriteString(reuse)
			} else if polar, ok := snow68ConeTables(s, c); ok {
				values.WriteString(polar)
				if _, _, partial := snowPartialSectorBounds(c); !partial {
					coneBaseRef = section.Number
				}
			} else if s.Shape == "sphere_cone" {
				values.WriteString(snow68Table("Характерные точки полярной сетки", []string{"β, °", "От края, м", "Зона", "μ", "Sн, кПа", "Sр, кПа", "Sпониж, кПа"}, snowWordReservoirRows(s, c), []int{850, 1450, 850, 850, 1700, 1700, 2150}))
			} else if s.Shape == "cone" || s.Shape == "dome" {
				if s.Shape == "dome" && len(c.Polar) == 0 && len(c.Intervals) > 1 {
					values.WriteString(snowWordParagraph("z отсчитываем от центра горизонтальной проекции. Интервалы в таблице соответствуют границам расчётной эпюры; стрелка обозначает линейное изменение между концами интервала."))
				}
				values.WriteString(snow68Table("Распределение нагрузки по радиусу и углу β", []string{"z, м", "β, °", "μ", "Sн, кПа", "Sр, кПа", "Sпониж, кПа"}, snow692RoundRows(s, c), []int{1450, 1350, 1250, 1870, 1870, 1910}))
			} else {

				rows, headers, widths := snowWordParapetRows(s, c)
				values.WriteString(snow68Table("Числовые значения по участкам покрытия", headers, rows, widths))
			}
			img, e := snowImage(s, c)
			imageHeight := 470
			if e == nil {
				img, imageHeight, e = snowWordContextImage(s, c, img)
			}
			if e != nil {
				return "", e
			}
			*imageCount++
			n := *imageCount
			entries[fmt.Sprintf("word/media/snow_%d.png", n)] = string(img)
			fmt.Fprintf(rel, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/snow_%d.png"/>`, n, n)
			caption := "Эпюра снеговой нагрузки для " + strings.Replace(snow693LoadNumber(v.Title), "Загружение", "загружения", 1)
			if len(c.PlanRegions) > 0 {
				caption = "План снеговой нагрузки для " + strings.Replace(snow693LoadNumber(v.Title), "Загружение", "загружения", 1)
				if !brief && strings.TrimSpace(c.Note) != "" {
					b.WriteString(snowWordParagraph(snow692Text(c.Note)))
				}
			}
			if len(c.Cross) > 0 {
				caption = "Продольная эпюра для " + strings.Replace(snow693LoadNumber(v.Title), "Загружение", "загружения", 1)
				if s.Shape == "sphere_cone" {
					caption = "Сечение по зонам 6–1 для " + strings.Replace(snow693LoadNumber(v.Title), "Загружение", "загружения", 1)
				}
			}
			caption = strings.ReplaceAll(caption, "для загружение", "для загружения")
			if zone != "" {
				caption += " (" + strings.TrimSuffix(zone, ". ") + ")"
			}
			b.WriteString(snow68FigureCaption(caption))
			b.WriteString(tempWordImageInline(n, 1400, imageHeight))
			if j == 0 && v.JointNote != "" {
				b.WriteString(snowWordParagraph(v.JointNote))
			}
			b.WriteString(values.String())
			if len(c.Cross) > 0 {
				cross := c
				cross.Intervals = c.Cross
				cross.Cross = nil
				cross.Title = "Поперечное сечение · " + v.Title
				if s.Shape == "sphere_cone" {
					cross.Title = "Сечение по зонам 2–4–4–2 · " + v.Title
				}
				img2, er := snowImage(s, cross)
				if er != nil {
					return "", er
				}
				*imageCount++
				n2 := *imageCount
				entries[fmt.Sprintf("word/media/snow_%d.png", n2)] = string(img2)
				fmt.Fprintf(rel, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/snow_%d.png"/>`, n2, n2)
				crossCaption := "Поперечная эпюра для " + strings.Replace(snow693LoadNumber(v.Title), "Загружение", "загружения", 1)
				if s.Shape == "sphere_cone" {
					crossCaption = "Сечение по зонам 2–4–4–2 для " + strings.Replace(snow693LoadNumber(v.Title), "Загружение", "загружения", 1)
				}
				b.WriteString(snow68FigureCaption(strings.ReplaceAll(crossCaption, "для загружение", "для загружения")))
				b.WriteString(tempWordImageInline(n2, 1400, 470))
				if s.Shape != "sphere_cone" {
					rows, headers, widths := snowWordParapetRows(s, cross)
					b.WriteString(snow68Table("Числовые значения поперечного сечения", headers, rows, widths))
				}
			}
		}
	}
	if compactMasks != "" {
		if !partialShown {
			b.WriteString(snowWordHeading(partialRoot + ". Частичные загружения"))
			b.WriteString(snowWordParagraph("Частичные загружения учитываются при неблагоприятной работе конструкций согласно п. 10.4 СП 20.13330.2016."))
		}
		b.WriteString(compactMasks)
	}
	return b.String(), nil
}

// snowExcelAppend writes only auditable numeric cells on the main worksheet.
// Graphics are placed on dedicated worksheets by snowExcelAddFigureSheets.
// snowExcelAppend is a formula-linked overview; no evaluated Go loads are embedded.
// The per-variant worksheets are the only source for derived μ and load cells.
func snowExcelAppend(s SnowCalc, add func(...string), row *int, imageCount *int, rels, drawing *strings.Builder, entries map[string]string, suffix string) error {
	input := "'Исходные данные" + suffix + "'!"
	coef := "'Коэффициенты" + suffix + "'!"
	add("СНЕГОВЫЕ НАГРУЗКИ · СП 20.13330.2016")
	add("Тип покрытия", s.ReportName(), "Снеговой район", s.Region)
	add("Sg, кПа", "="+input+"B3", "ce", "="+coef+"B19", "ct", "="+coef+"B21", "γf", "="+input+"B4")
	add("Геометрия", "="+input+"B11", "Радиус/ширина", "="+input+"B12", "Уклон, град", "="+input+"B13", "Высота, м", "="+input+"B10")
	add("Расчётное уравнение", "Sн=μ·ce·ct·Sg", "Sр=γf·Sн", "Каждое μ рассчитано на листе варианта")
	plan := snowExcelVariants(s)
	catalog := "'Перечень загружений" + suffix + "'!"
	add("Итоги загружений", "="+catalog+"B"+fmt.Sprint(len(plan)+4), "Отдельные варианты не суммируются")
	for i, item := range plan {
		c := item.Case
		add("")
		add(fmt.Sprintf("ВАРИАНТ %d: %s", i+1, c.Title), c.Source)
		catalogRow := fmt.Sprint(i + 3)
		add("Применяется", "="+catalog+"D"+catalogRow, "μmax", "="+catalog+"E"+catalogRow, "Sн,max, кПа", "="+catalog+"F"+catalogRow, "Sр,max, кПа", "="+catalog+"G"+catalogRow)
		// Numeric samples are on the live variant sheet. The overview must
		// not inherit the original Go interval count or fixed interval geometry.
	}
	return nil
}

func snowClimateOrigin(s SnowCalc) string {
	if s.ClimateOrigin == "sp131" {
		return "СП 131.13330.2025; " + s.ClimateReferenceRegion + "; " + s.ClimateReferencePlace
	}
	if s.ClimateOrigin == "manual" {
		return "Задано пользователем"
	}
	return "Значения введены пользователем"
}

func ExportSnowWord(s SnowCalc, path string) error {
	return ExportSnowWordMode(s, path, wordReportFull)
}

func ExportSnowWordMode(s SnowCalc, path string, mode wordReportMode) error {
	if len(s.Cases) == 0 {
		var e error
		s, e = SnowCompute(s)
		if e != nil {
			return e
		}
	}
	return exportTempWordMode(TempReport{Version: 1, Snow: &s}, path, mode)
}
func ExportSnowExcel(s SnowCalc, path string) error {
	if len(s.Cases) == 0 {
		var e error
		s, e = SnowCompute(s)
		if e != nil {
			return e
		}
	}
	return exportTempExcel(TempReport{Version: 1, Snow: &s}, path)
}

func snowTemperatureLabelCommon(s SnowCalc) string {
	if !s.JanuarySet {
		return "не задана"
	}
	return word68Number(s.JanuaryTemp, 1) + " °C"
}
func snowWindLabelCommon(s SnowCalc) string {
	if !s.WinterWindSet {
		return "не задана"
	}
	return decimalInput(s.WinterWind, 2) + " м/с"
}
func snowReducedLabelCommon(s SnowCalc) string {
	if !s.ReducedApplicable() {
		return snowJanuaryReductionReason(s)
	}
	return "0,5·μ·Sg; ce=1 и ct=1 (п. 10.11 СП 20.13330.2016)"
}
func snowReducedCell(s SnowCalc, mu float64) string {
	if !s.ReducedApplicable() {
		return "—"
	}
	return snowWordLoad(s.QReduced(mu))
}
func snowReducedFormula(s SnowCalc, row, groundRow int) string {
	if !s.ReducedApplicable() {
		return "—"
	}
	return fmt.Sprintf("=C%d*$B$%d*0.5", row, groundRow)
}
