package main

import "fmt"

func snowHighRoofWarning(s SnowCalc) string {
	if s.RoofHeight > 300 {
		switch s.Shape {
		case "flat", "mono", "gable", "vault", "multi_gable", "multi_vault":
			return "При высоте более 300 м коэффициент k по таблице 11.2 не определён; снижение по п. 10.7 не применяется (ce=1). Для снижения нужны специальные рекомендации."
		}
	}
	return ""
}

func snowJanuaryReductionReason(s SnowCalc) string {
	source := "п. 10.11 СП 20.13330.2016"
	if !s.JanuarySet {
		return "Средняя температура января не задана; пониженная нормативная нагрузка не рассчитывается (" + source + ")."
	}
	if s.JanuaryTemp > -5 {
		return fmt.Sprintf("Средняя температура января %s °C выше −5 °C; пониженная нормативная нагрузка не рассчитывается (%s).", decimalInput(s.JanuaryTemp, 2), source)
	}
	return "Пониженная нормативная нагрузка рассчитывается (" + source + ")."
}
