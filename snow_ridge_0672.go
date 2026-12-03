package main

import (
	"math"
)

// A touching pair with equal abutment elevations and both surfaces rising
// away from the joint has a common valley. Do not invent a B.1/B.5 overlay.
// Use the same elevation tolerance as snowPairedCases.
func snowRidgeSharedJoint(s SnowCalc) bool {
	if s.RightRoof == nil || s.RightRoof.Shape == "none" || s.StepGap > 0 {
		return false
	}
	snowResolveSlope(&s)
	l := SnowRoofPart{Shape: s.Shape, Span: s.Span, Angle: s.Angle, Rise: s.Rise, SlopeMode: s.SlopeMode, RoofHeight: s.RoofHeight}
	r := *s.RightRoof
	le := snowEdgeAtAbutment(l, true)
	re := r.EdgeLevel
	if r.RoofHeight > 0 {
		re = snowEdgeAtAbutment(r, false)
	}
	if r.RoofHeight == 0 && r.EdgeLevel == 0 {
		re = le
	}
	if math.Abs(le-re) > 1e-6 {
		_, _, ok := snowCommonPairGeometry(s)
		if !ok || l.Shape != "gable" || r.Shape != "gable" {
			return false
		}
	}
	rises := func(p SnowRoofPart, rightEnd bool) bool {
		switch p.Shape {
		case "gable", "skylight", "vault":
			return math.Abs(p.Rise) > 1e-9 || math.Abs(p.resolvedAngle()) > 1e-9
		case "mono":
			a := p.resolvedAngle()
			return (rightEnd && a < 0) || (!rightEnd && a > 0)
		}
		return false
	}
	return rises(l, true) && rises(r, false)
}

func snowRidgeNotice(s SnowCalc) string {
	if s.RightRoof == nil || s.RightRoof.Shape == "none" || s.RoofAssembly != nil {
		return ""
	}
	snowResolveSlope(&s)
	l := s.Shape == "gable" && s.RidgeEquipment && s.Angle >= 10 && s.Angle <= 30
	r := s.RightRoof.Shape == "gable" && s.RightRoof.RidgeEquipment && s.RightRoof.resolvedAngle() >= 10 && s.RightRoof.resolvedAngle() <= 30
	if !l && !r {
		return ""
	}
	if snowRidgeSharedJoint(s) {
		return "ВНИМАНИЕ: коньковые устройства заданы, но для общей ендовы совместный учёт варианта 3 Б.1 и Б.5 не установлен СП. Автоматический расчёт этого воздействия неполон; отдельное обоснование обязательно. Наложение эпюр не выполняется."
	}
	if s.StepGap > 1.5 {
		return "Вариант 3 Б.1 учтён для применимых самостоятельных покрытий. При разрыве более 1,5 м взаимное влияние требует отдельной оценки по п. 10.4 СП; отсутствие взаимного влияния не предполагается автоматически."
	}
	return "Вариант 3 Б.1 учтён только на оборудованном двускатном покрытии при допустимом уклоне; местная эпюра Б.8 и обычная эпюра нижнего покрытия альтернативны. Совместность загружений разных покрытий устанавливается инженером; СП не задаёт универсальной матрицы направлений."
}
