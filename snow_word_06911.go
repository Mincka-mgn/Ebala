package main

import (
	"fmt"
	"strings"
)

const snow06911VaultMirrorPhrase = "Данная схема снегового загружения должна быть проверена также в зеркальном отображении."

var snow06911MirrorRules = []string{
	"Данное загружение следует также приложить зеркально относительно конька соответствующей кровли.",
	"Данное загружение следует также приложить зеркально относительно оси свода.",
	"Данное загружение следует также приложить зеркально относительно поперечной оси симметрии соответствующего покрытия.",
	snow06911VaultMirrorPhrase,
	"Предусмотреть также зеркальные положения нагруженной области относительно соответствующих осей покрытия.",
}

func snow06911HasB7b(s SnowCalc) bool {
	for _, c := range s.Cases {
		if strings.Contains(c.Source, "Б.7б") {
			return true
		}
	}
	return false
}
func snow06911HasBoundary(s SnowCalc) bool {
	for _, c := range s.Cases {
		if len(c.Boundary) > 0 {
			return true
		}
	}
	return false
}
func snow06911BoundaryText(changes []SnowBoundaryAngle) string {
	var p []string
	names := []string{"покрытия", "левого пролёта", "правого пролёта", "верхнего покрытия", "нижнего покрытия"}
	for _, a := range changes {
		if a.Side < 0 || a.Side >= len(names) {
			continue
		}
		x, y := snow695Angle(a.Actual), snow695Angle(a.Limit)
		p = append(p, fmt.Sprintf("фактический уклон %s %s°, граничный угол для определения коэффициентов %s°", names[a.Side], x, y))
	}
	if len(p) == 0 {
		return ""
	}
	return "Дополнительное загружение: рекомендуется проверить граничный уклон. " + strings.Join(p, "; ") + ". Фактический уклон находится в пределах ±0,5° от нормативной границы. Коэффициенты соответствуют граничному углу, размеры и эпюры — фактической геометрии сооружения. Проверка этого загружения не является обязательной по СП."
}
func snow06911Note(s SnowCalc, note string) string {
	note = strings.ReplaceAll(note, "без перенормирования", "с сохранением исходных коэффициентов")
	if s.Shape == "skylight" || (s.RightRoof != nil && s.RightRoof.Shape == "skylight") || snowB7Applied(s) {
		for _, p := range []string{"Продольные зоны A, B, C действуют одновременно.", "Зоны A, B и C действуют одновременно; зона A имеет ширину 1,5 м по длине здания.", "Зоны A, B, C действуют одновременно.", "Зона A имеет ширину 1,5 м по длине здания."} {
			note = strings.ReplaceAll(note, p, "")
		}
	}
	return strings.TrimSpace(note)
}
func snow06911CaseNote(s SnowCalc, c SnowCase) string {
	note := strings.ReplaceAll(c.Note, "без перенормирования", "с сохранением исходных коэффициентов")
	if len(c.Boundary) > 0 {
		note = strings.ReplaceAll(note, snow694AngleText(c.Boundary), "")
	}
	if s.Shape == "dome" && c.Sector != nil && c.Sector.Variant == 1 {
		note = strings.ReplaceAll(note, "Исходное распределение сохранено; sin β не перенормирован. Направление максимума β=90°. Сечение по диаметру через β=90°.", "Внутри сектора сохраняется радиальное распределение, ординаты не зависят от β. Сечение по диаметру через β=90°.")
	}
	return strings.TrimSpace(strings.ReplaceAll(note, "Исходное распределение сохранено; sin β не перенормирован.", "В пределах сектора коэффициенты формы сохраняем по исходной зависимости с sin β."))
}
func snow06911VaultMirror(s SnowCalc, views []SnowLoadView) string {
	if s.Shape != "vault" || (s.RightRoof != nil && s.RightRoof.Shape != "none") {
		return ""
	}
	// Include the compacted half-vault views as well.
	for _, v := range views {
		if strings.Contains(v.Note, snow06911VaultMirrorPhrase) {
			return "Несимметричное загружение свода и частичное загружение его половины следует проверить также в зеркальном отображении относительно оси свода, если такие загружения приведены в расчёте."
		}
	}
	return ""
}
func snow06911RoundCEText(s SnowCalc) string {
	if len(s.Cases) == 0 {
		return ""
	}
	allSame := true
	first := snowCaseCalc(s, s.Cases[0]).CE
	for _, c := range s.Cases {
		if !word68Close(snowCaseCalc(s, c).CE, first) {
			allSame = false
			break
		}
	}
	if allSame {
		return "Для всех загружений ce=" + word68Number(first, 3) + "."
	}
	// The full axisymmetric load and the asymmetric/partial loads use distinct coefficients.
	return "Для первого загружения ce=" + word68Number(first, 3) + "; для остальных загружений ce=1."
}
