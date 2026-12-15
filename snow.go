package main

import (
	"fmt"
	"math"
	"strings"
)

// SnowCase is an independent load arrangement; different cases must not be summed.
// q values refer to horizontal roof projection, not inclined surface.
type SnowInterval struct {
	X1    float64  `json:"x1"`
	X2    float64  `json:"x2"`
	Mu    float64  `json:"mu"`
	MuEnd *float64 `json:"mu_end,omitempty"` // nil: constant legacy interval
}

// The JSON for this model is used in the ordinary project file as well as the reports.
type SnowPolarPoint struct {
	Radius float64 `json:"radius_m"`
	Beta   float64 `json:"beta_degrees"`
	Mu     float64 `json:"mu"`
	Zone   int     `json:"zone,omitempty"`
}
type SnowCase struct {
	Title         string              `json:"title"`
	Source        string              `json:"source"`
	Note          string              `json:"note,omitempty"`
	Intervals     []SnowInterval      `json:"intervals"`
	Polar         []SnowPolarPoint    `json:"polar,omitempty"`
	PeakMu        float64             `json:"peak_mu,omitempty"`
	Cross         []SnowInterval      `json:"cross_intervals,omitempty"`
	LanternGroup  string              `json:"lantern_group,omitempty"`
	LanternZone   string              `json:"lantern_zone,omitempty"`
	RoofGroup     string              `json:"roof_group,omitempty"`
	LocalRoof     *SnowRoofPart       `json:"local_roof,omitempty"`
	StepDrift     bool                `json:"step_drift,omitempty"`
	CaseCE        *float64            `json:"case_ce,omitempty"`
	CaseCT        *float64            `json:"case_ct,omitempty"`
	Boundary      []SnowBoundaryAngle `json:"boundary_angles,omitempty"`
	BoundaryRoof  *SnowRoofPart       `json:"boundary_roof,omitempty"`
	Sector        *SnowSector         `json:"sector,omitempty"`
	PlanMask      *SnowPlanMask       `json:"plan_mask,omitempty"`
	PlanRegions   []SnowPlanRegion    `json:"plan_regions,omitempty"`
	IntervalsRole string              `json:"intervals_role,omitempty"`
}
type SnowRoofPart struct {
	Shape             string                 `json:"shape,omitempty"`  // flat, mono, gable, vault
	Span              float64                `json:"span_m,omitempty"` // transverse length
	Angle             float64                `json:"angle_degrees,omitempty"`
	Rise              float64                `json:"rise_m,omitempty"`
	EdgeLevel         float64                `json:"edge_level_m,omitempty"` // roof elevation at abutment
	RoofHeight        float64                `json:"ridge_height_m,omitempty"`
	Width             float64                `json:"width_m,omitempty"`
	LongitudinalSteps []float64              `json:"longitudinal_steps_m,omitempty"`
	SkylightWidth     float64                `json:"skylight_width_m,omitempty"`
	LanternHeight     float64                `json:"lantern_height_m,omitempty"`
	LanternRise       float64                `json:"lantern_rise_m,omitempty"`
	RidgeEquipment    bool                   `json:"ridge_equipment,omitempty"`
	Transport         *SnowTransportGeometry `json:"transport_geometry,omitempty"`
	Count             int                    `json:"count,omitempty"`
	WarmRoof          bool                   `json:"warm_roof,omitempty"`
	SlopeMode         string                 `json:"slope_mode,omitempty"`
}

func (p SnowRoofPart) resolvedAngle() float64 {
	if p.SlopeMode == "height" && p.Span > 0 {
		run := p.Span
		if p.Shape == "gable" {
			run = p.Span / 2
		} else if p.Shape == "skylight" {
			run = p.Span / 2
		}
		return snowAngleFromRise(p.Rise, run)
	}
	return p.Angle
}
func (s SnowCalc) stepRoofs() (SnowRoofPart, SnowRoofPart) {
	u := s.UpperRoof
	l := s.LowerRoof
	if u.Span <= 0 {
		u.Span = s.Upper
		u.Shape = "flat"
	}
	if l.Span <= 0 {
		l.Span = s.Lower
		l.Shape = s.LowerShape
		l.Angle = s.Angle
		l.Rise = s.Rise
		l.SlopeMode = s.SlopeMode
	}
	if u.Shape == "" {
		u.Shape = "flat"
	}
	if l.Shape == "" {
		l.Shape = "flat"
	}
	return u, l
}

type SnowCalc struct {
	RoofAssembly           *SnowRoofAssembly      `json:"roof_assembly,omitempty"`
	Enabled                bool                   `json:"enabled"`
	Shape                  string                 `json:"shape"`
	Region                 string                 `json:"region,omitempty"`
	Ground                 float64                `json:"ground_kpa"`
	GroundLocal            bool                   `json:"ground_local,omitempty"`
	Terrain                string                 `json:"terrain"`
	LowerShape             string                 `json:"lower_shape,omitempty"`
	UpperRoof              SnowRoofPart           `json:"upper_roof,omitempty"`
	LowerRoof              SnowRoofPart           `json:"lower_roof,omitempty"`
	RightRoof              *SnowRoofPart          `json:"right_roof,omitempty"`
	LeftTransport          *SnowTransportGeometry `json:"left_transport,omitempty"`
	Units                  string                 `json:"units,omitempty"`
	DomeObstacles          bool                   `json:"dome_obstacles,omitempty"`
	SlopeMode              string                 `json:"slope_mode,omitempty"`
	BetaStep               float64                `json:"beta_step_degrees,omitempty"`
	SphereStrictFormula    bool                   `json:"sphere_strict_formula,omitempty"`
	CE                     float64                `json:"ce"`
	CT                     float64                `json:"ct"`
	Gamma                  float64                `json:"gamma"`
	Span                   float64                `json:"span_m"`
	Width                  float64                `json:"width_m"`
	LongitudinalSteps      []float64              `json:"longitudinal_steps_m,omitempty"`
	Angle                  float64                `json:"angle_degrees"`
	Rise                   float64                `json:"rise_m"`
	Count                  int                    `json:"count"`
	H                      float64                `json:"height_step_m"`
	StepGap                float64                `json:"step_gap_m,omitempty"`
	DoubleStep             *SnowDoubleStep        `json:"double_step,omitempty"`
	StepWallAtRight        bool                   `json:"step_wall_at_right,omitempty"`
	LowerCanopy            bool                   `json:"lower_canopy,omitempty"`
	LeftCanopy             bool                   `json:"left_canopy,omitempty"`
	RightCanopy            bool                   `json:"right_canopy,omitempty"`
	Upper                  float64                `json:"upper_catchment_m"`
	Lower                  float64                `json:"lower_width_m"`
	AdditionalLoads        *bool                  `json:"additional_loads,omitempty"`
	RoofSensitive          bool                   `json:"roof_sensitive,omitempty"`
	SkylightWidth          float64                `json:"skylight_width_m,omitempty"`
	LanternRise            float64                `json:"lantern_rise_m,omitempty"`
	HangingWidth           float64                `json:"hanging_width_m,omitempty"`
	B14                    *SnowB14Input          `json:"b14,omitempty"`
	B14Result              *SnowB14Local          `json:"b14_result,omitempty"`
	Slide                  *SnowSlideInput        `json:"slide,omitempty"`
	SlideResult            *SnowSlideResult       `json:"slide_result,omitempty"`
	RoofHeight             float64                `json:"roof_height_m,omitempty"`
	JanuaryTemp            float64                `json:"january_temp_c,omitempty"`
	JanuarySet             bool                   `json:"january_temp_set,omitempty"`
	WinterWind             float64                `json:"winter_wind_ms,omitempty"`
	WinterWindSet          bool                   `json:"winter_wind_set,omitempty"`
	ClimateOrigin          string                 `json:"climate_origin,omitempty"`
	ClimateReferencePlace  string                 `json:"climate_reference_place,omitempty"`
	ClimateReferenceRegion string                 `json:"climate_reference_region,omitempty"`
	Exposed                bool                   `json:"wind_exposed,omitempty"`
	WarmRoof               bool                   `json:"warm_roof_with_draining,omitempty"`
	RidgeEquipment         bool                   `json:"ridge_equipment,omitempty"`
	Cases                  []SnowCase             `json:"cases,omitempty"`
	BoundaryWarnings       []string               `json:"boundary_warnings,omitempty"`
}

const snowNormSource = "СП 20.13330.2016"

func defaultSnowCalc() SnowCalc {
	return SnowCalc{Region: "VIII", Ground: 4.0, Shape: "gable", Terrain: "В", LowerShape: "flat", SlopeMode: "angle", CE: 1, CT: 1, Gamma: 1.4, Span: 18, Width: 24, BetaStep: 15, RoofHeight: 8, SkylightWidth: 6, Angle: 10, Rise: 1.5, Count: 2, H: 2, Upper: 18, Lower: 18, Exposed: true}
}
func snowShapeTitle(t string) string {
	switch t {
	case "assembly":
		return "Многопролётное покрытие"
	case "flat":
		return "Плоское покрытие"
	case "mono":
		return "Односкатное покрытие"
	case "gable":
		return "Двускатное покрытие"
	case "vault":
		return "Сводчатое покрытие"
	case "multi_gable":
		return "Двух- и многопролётное (двускатное)"
	case "multi_vault":
		return "Двух- и многопролётное (сводчатое)"
	case "skylight":
		return "Покрытие с фонарём"
	case "shed":
		return "Шедовое покрытие"
	case "wall":
		return "Примыкание к высокой стене"
	case "step":
		return "Перепад высоты двух покрытий"
	case "double_step":
		return "Здания с двумя перепадами высот (Б.9)"
	case "hanging":
		return "Висячее цилиндрическое покрытие (Б.10)"
	case "superstructure":
		return "Надстройки и шахты (Б.14)"
	case "snow_slide":
		return "Сползание снега (п. 10.13)"
	case "parapet":
		return "Плоское покрытие с парапетом"
	case "cone":
		return "Резервуар с конической крышей"
	case "dome":
		return "Резервуар со сферической крышей"
	case "sphere_cone":
		return "Сфера с конусом"
	}
	return t
}
func snowRoofMu(alpha float64) float64 {
	alpha = math.Abs(alpha)
	if alpha <= 30 {
		return 1
	}
	if alpha >= 60 {
		return 0
	}
	return (60 - alpha) / 30
}
func snowMainRun(s SnowCalc) float64 {
	switch s.Shape {
	case "mono":
		return s.Span
	case "skylight":
		return s.Span / 2
	case "sphere_cone":
		return s.SkylightWidth
	case "wall", "step":
		if s.LowerShape == "gable" {
			return s.Lower / 2
		}
		return s.Lower
	default:
		return s.Span / 2
	}
}

// Snap only derived angles within floating-point noise of normative boundaries.
func snowAngleFromRise(rise, run float64) float64 {
	a := math.Atan2(rise, run) * 180 / math.Pi
	for _, boundary := range []float64{7, 10, 15, 20, 30, 40, 60} {
		if math.Abs(math.Abs(a)-boundary) <= 8*(math.Nextafter(boundary, math.Inf(1))-boundary) {
			return math.Copysign(boundary, a)
		}
	}
	return a
}

// A strict normative ratio boundary must not be crossed by machine rounding.
func snowAbove(a, boundary float64) bool {
	return a > boundary && a-boundary > 8*(math.Nextafter(boundary, math.Inf(1))-boundary)
}

// Resolve both roofs before computing actual abutment levels. Copy the
// right part so calculating a draft never mutates its input.
func snowResolveSlope(s *SnowCalc) {
	if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		p := *s.RightRoof
		if p.Shape == "flat" {
			p.Angle, p.Rise = 0, 0
		}
		if p.Shape == "mono" || p.Shape == "gable" || p.Shape == "skylight" {
			run := p.Span
			if p.Shape != "mono" {
				run /= 2
			}
			if run > 0 {
				if p.SlopeMode == "" {
					p.SlopeMode = "angle"
				}
				if p.SlopeMode == "height" {
					p.Angle = snowAngleFromRise(p.Rise, run)
				} else {
					p.Rise = run * math.Tan(p.Angle*math.Pi/180)
				}
			}
		}
		if p.RoofHeight > 0 {
			p.EdgeLevel = snowEdgeAtAbutment(p, false)
		}
		s.RightRoof = &p
	}
	if s.SlopeMode == "" {
		s.SlopeMode = "angle"
	}
	if s.Shape == "flat" || s.Shape == "shed" || s.Shape == "parapet" {
		s.Angle, s.Rise = 0, 0
		return
	}
	run := snowMainRun(*s)
	if run <= 0 {
		return
	}
	sloped := s.Shape == "mono" || s.Shape == "gable" || s.Shape == "multi_gable" || s.Shape == "skylight" || s.Shape == "cone" || s.Shape == "sphere_cone" || s.Shape == "wall" || s.Shape == "step"
	if !sloped {
		return
	}
	if s.SlopeMode == "height" {
		s.Angle = snowAngleFromRise(s.Rise, run)
	} else {
		s.Rise = run * math.Tan(s.Angle*math.Pi/180)
	}
}
func snowParamsValid(s SnowCalc) error {
	if e := snowValidateLongitudinalSteps(s.Shape, s.Width, s.LongitudinalSteps); e != nil {
		return e
	}
	if !num(s.Ground) || s.Ground <= 0 {
		return fmt.Errorf("Укажите снеговой район или положительный вес Sg")
	}
	for _, x := range []float64{s.CE, s.CT, s.Gamma, s.Span, s.Width, s.H, s.Upper, s.Lower, s.RoofHeight, s.WinterWind, s.SkylightWidth} {
		if !num(x) || x < 0 {
			return fmt.Errorf("Параметры покрытия должны быть неотрицательными (кроме направления уклона односкатной кровли)")
		}
	}
	signedSlope := s.Shape == "mono"
	if s.Shape == "step" || s.Shape == "wall" {
		_, lower := s.stepRoofs()
		signedSlope = lower.Shape == "mono"
	}
	if !num(s.Angle) || !num(s.Rise) || (!signedSlope && (s.Angle < 0 || s.Rise < 0)) {
		return fmt.Errorf("Отрицательный уклон допустим только для односкатной кровли")
	}
	if s.CE <= 0 || s.CT <= 0 || s.Gamma <= 0 || s.Span <= 0 || s.Width <= 0 {
		return fmt.Errorf("Укажите положительные размеры и коэффициенты")
	}
	if math.Abs(s.Angle) >= 90 {
		return fmt.Errorf("Уклон должен быть меньше 90°")
	}
	if math.Abs(s.Gamma-1.4) > 0.00001 {
		return fmt.Errorf("Для снеговой нагрузки γf=1,4 по п. 10.12 СП 20.13330.2016")
	}
	if s.CE < 1 && s.Terrain == "С" && s.Shape != "cone" && s.Shape != "dome" {
		return fmt.Errorf("Для типа местности С коэффициент сноса ce принимается равным 1,0 по п. 10.6")
	}
	if s.Shape == "vault" || s.Shape == "multi_vault" {
		if s.Rise <= 0 || s.Rise > s.Span/2 {
			return fmt.Errorf("Для кругового свода нужно 0 < f ≤ L/2")
		}
	}
	if s.Shape == "multi_gable" || s.Shape == "multi_vault" || s.Shape == "shed" {
		if s.Count < 2 || s.Count > 12 {
			return fmt.Errorf("Число пролётов: от 2 до 12")
		}
	}
	if s.Shape == "hanging" {
		if !num(s.HangingWidth) || s.HangingWidth <= 0 || s.HangingWidth > s.Span || s.Width <= 0 {
			return fmt.Errorf("Для Б.10 требуется 0 < b ≤ l и B > 0")
		}
		if s.RightRoof != nil && s.RightRoof.Shape != "none" {
			return fmt.Errorf("Для Б.10 смежное покрытие пока не поддерживается")
		}
	}
	if s.Shape == "parapet" && s.H <= 0 {
		return fmt.Errorf("Укажите положительную высоту парапета h")
	}
	if s.Shape == "skylight" {
		if s.H <= 0 || s.SkylightWidth <= 0 || s.Span <= s.SkylightWidth || !num(s.LanternRise) || s.LanternRise < 0 {
			return fmt.Errorf("Для продольного фонаря нужны L>a>0 и высота h1>0")
		}
	}
	if s.Shape == "wall" || s.Shape == "step" {
		if s.Shape == "step" && s.UpperRoof.Span > 0 && s.LowerRoof.Span > 0 && s.UpperRoof.EdgeLevel <= s.LowerRoof.EdgeLevel {
			return fmt.Errorf("Уровень кромки верхней кровли должен быть выше нижней")
		}
		if s.H <= 0 || s.Lower <= 0 {
			return fmt.Errorf("Введите положительный перепад h и ширину нижнего покрытия")
		}
	}
	if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		if s.Shape == "cone" || s.Shape == "dome" || s.Shape == "sphere_cone" || s.Shape == "multi_gable" || s.Shape == "multi_vault" {
			return fmt.Errorf("Для резервуаров и типовых многопролётных схем второй независимый пролёт не допускается")
		}
		if s.RightRoof.Span <= 0 {
			return fmt.Errorf("Для правого пролёта укажите L2 > 0")
		}
		if s.RightRoof.Shape != "flat" && s.RightRoof.Shape != "mono" && s.RightRoof.Shape != "gable" && s.RightRoof.Shape != "vault" && s.RightRoof.Shape != "skylight" {
			return fmt.Errorf("Тип правого пролёта не поддерживается")
		}
		if s.RightRoof.Shape == "skylight" && (s.RightRoof.LanternHeight <= 0 || s.RightRoof.SkylightWidth <= 0 || s.RightRoof.SkylightWidth >= s.RightRoof.Span || !num(s.RightRoof.LanternRise) || s.RightRoof.LanternRise < 0) {
			return fmt.Errorf("Для правой кровли с фонарём укажите 0 < a < L и hf > 0")
		}
		if s.RightRoof.Shape == "vault" && (s.RightRoof.Rise <= 0 || s.RightRoof.Rise > s.RightRoof.Span/2) {
			return fmt.Errorf("Для правого свода нужно 0 < f ≤ L/2")
		}
		if math.Abs(s.RightRoof.resolvedAngle()) >= 90 {
			return fmt.Errorf("Уклон правого пролёта должен быть меньше 90°")
		}
	}
	if s.Shape == "sphere_cone" {
		if _, err := makeSphereConeGeometry(s); err != nil {
			return err
		}
	}
	if (s.Shape == "cone" || s.Shape == "dome") && snowAbove(s.Rise, s.RoofHeight) {
		return fmt.Errorf("Высота вершины H должна быть не меньше подъёма кровли f (H ≥ f)")
	}
	if s.Shape == "dome" {
		if s.Rise <= 0 || s.Rise >= s.Span {
			return fmt.Errorf("Для сферического купола требуется 0 < f < D")
		}
		// For local surface inclinations α >= 60°, B.11 / table B.2
		// yields μ=0. Do not reject the WHOLE dome because only its steep
		// peripheral portion sheds the snow. The existing spherical-cap
		// parameterisation includes the overhanging annulus when rise > D/2.
	}

	return nil
}
func snowMuInterval(x1, x2, mu float64) SnowInterval {
	return SnowInterval{X1: x1, X2: x2, Mu: math.Max(0, mu)}
}
func snowCase(title, source, note string, parts ...SnowInterval) SnowCase {
	return SnowCase{Title: title, Source: source, Note: note, Intervals: parts}
}

// A linear local drift has a mandatory boundary at its actual end.
// Keep the conservative left-endpoint ordinates and one constant tail.
const snowDriftSamples = 16

func snowLinearDriftIntervals(span, width, peak, background float64) []SnowInterval {
	cut := math.Min(span, width)
	if cut <= 0 {
		return []SnowInterval{snowMuInterval(0, span, background)}
	}
	out := make([]SnowInterval, 0, snowDriftSamples+1)
	for i := 0; i < snowDriftSamples; i++ {
		a := cut * float64(i) / snowDriftSamples
		z := cut * float64(i+1) / snowDriftSamples
		if i == snowDriftSamples-1 {
			z = cut
		}
		out = append(out, snowMuInterval(a, z, peak+(background-peak)*a/width))
	}
	if cut < span {
		out = append(out, snowMuInterval(cut, span, background))
	}
	return out
}
func snowResample(s SnowCalc, mu func(x float64) float64, n int) []SnowInterval {
	out := make([]SnowInterval, 0, n)
	L := s.Span
	for i := 0; i < n; i++ {
		a := L * float64(i) / float64(n)
		b := L * float64(i+1) / float64(n)
		out = append(out, snowMuInterval(a, b, mu((a+b)/2)))
	}
	return out
}
func snowVaultAngle(L, f, x float64) float64 {
	r := L*L/(8*f) + f/2
	dx := math.Abs(x - L/2)
	q := math.Sqrt(math.Max(1e-10, r*r-dx*dx))
	return math.Atan2(dx, q) * 180 / math.Pi
}

// The need for an additional uneven arrangement depends on the supporting
// structure, which is not modelled here. Always show it as a review option.
// For roofs over 100 m in BOTH directions, B.1 note 2 mandates it.
func snowUnevenSource(s SnowCalc) (string, string, string) {
	if s.Shape != "gable" && s.Span > 100 && s.Width > 100 {
		return "Обязательная неравномерная 0,9/1,1", "Б.1, примечание 2", "Обязательная дополнительная схема: оба размера покрытия более 100 м"
	}
	return "Проверочная неравномерная 0,9/1,1", "Б.1, примечание 1", "Дополнительная проверочная схема: необходимость зависит от чувствительности несущей конструкции"
}
func snowCases(s SnowCalc) ([]SnowCase, error) {
	snowResolveSlope(&s)
	if e := snowParamsValid(s); e != nil {
		return nil, e
	}
	if s.RightRoof != nil && s.RightRoof.Shape != "none" && (s.Shape == "flat" || s.Shape == "mono" || s.Shape == "gable" || s.Shape == "vault" || s.Shape == "skylight") {
		if m, ok := snowStandardPair(s); ok {
			return snowCases(m)
		}
		if v, ok, e := snowGeneralPair(s); ok || e != nil {
			return v, e
		}
		return snowPairedCases(s)
	}
	var cases []SnowCase
	add := func(title, clause, note string, parts ...SnowInterval) {
		cases = append(cases, snowCase(title, snowNormSource+", "+clause, note, parts...))
	}
	L, mu := s.Span, snowRoofMu(s.Angle)
	switch s.Shape {
	case "hanging":
		return snowHangingCases(s)
	case "flat", "mono":
		add("1. Равномерная", "рисунок Б.1, вариант 1", "μ по таблице Б.1", snowMuInterval(0, L, mu))
		cases = append(cases, snowLongitudinalCases(s)...)
	case "gable":
		add("1. Равномерная", "рисунок Б.1, вариант 1", "μ по таблице Б.1", snowMuInterval(0, L, mu))
		if s.Angle >= 15 && s.Angle <= 40 || s.Span > 100 && s.Width > 100 {
			title := "2. Неравномерная"
			if s.Span > 100 && s.Width > 100 {
				title = "2. Обязательная неравномерная (вариант 2 Б.1)"
			}
			add(title, "рисунок Б.1, вариант 2", "0,75μ на половине, 1,25μ на второй половине", snowMuInterval(0, L/2, .75*mu), snowMuInterval(L/2, L, 1.25*mu))
			add("3. Неравномерная (зеркальная)", "рисунок Б.1, вариант 2", "Обратное направление", snowMuInterval(0, L/2, 1.25*mu), snowMuInterval(L/2, L, .75*mu))
		}
		if math.Abs(s.Angle) > 20 {
			add("Частичное загружение левого ската", "п. 10.4; Б.1", "Дополнительный вариант неблагоприятной работы несущих элементов", snowMuInterval(0, L/2, mu), snowMuInterval(L/2, L, 0))
			add("Частичное загружение правого ската", "п. 10.4; Б.1", "Дополнительный зеркальный вариант", snowMuInterval(0, L/2, 0), snowMuInterval(L/2, L, mu))
		}
		if s.Angle >= 10 && s.Angle <= 30 && s.RidgeEquipment {
			p := []SnowInterval{snowMuInterval(0, L/2, .6), snowMuInterval(L/2, 3*L/4, 1.4), snowMuInterval(3*L/4, L, .6)}
			add("Вариант 3 Б.1. Накопление у конька", "рисунок Б.1, вариант 3", "Применяется при ходовых мостиках/светоаэрационных устройствах у конька", p...)
			add("Вариант 3 Б.1. Накопление у конька (зеркальная)", "рисунок Б.1, вариант 3", "Обратное направление снегопереноса", snowMirrorIntervals(p, L)...)
		}
		{
			title, source, note := snowUnevenSource(s)
			add(title, source, note, snowMuInterval(0, L/2, .9), snowMuInterval(L/2, L, 1.1))
			add(title+" (зеркальная)", source, note, snowMuInterval(0, L/2, 1.1), snowMuInterval(L/2, L, .9))
		}
	case "vault":
		f := s.Rise
		v1 := snowVaultSymmetricExactNodes(L, f)
		add("1. Симметричная на своде", "рисунок Б.2, вариант 1; формула Б.1", "μ₁=cos(1,5α), при α≥60° μ₁=0. Узлы вычислены по формуле, линейная интерполяция с абсолютной погрешностью μ не более 0,005.", v1...)
		if snowVaultPartialRequired(L, f) {
			left := snowVaultHalf(v1, L)
			add("Частичное загружение половины свода", "п. 10.4; Б.2", "Загружена левая половина по μ₁; правая не загружена. Проверка при чувствительности конструкций к частичному загружению.", left...)
			add("Частичное загружение (зеркальное)", "п. 10.4; Б.2", "Загружена правая половина по μ₁; левая не загружена.", snowMirrorIntervals(left, L)...)
		}
		v2 := snowVaultUnevenExact(L, f)
		add("2. Несимметричная на своде", "рисунок Б.2, вариант 2; формула Б.1", "Линейная интерполяция между контрольными сечениями кругового свода", v2...)
		add("3. Несимметричная (зеркальная)", "рисунок Б.2, вариант 2", "Зеркальное направление снегопереноса", snowMirrorIntervals(v2, L)...)
	case "shed":
		// СП 20.13330.2016, Б.4, рисунок Б.7. Два варианта загружения:
		// 1) μ=1 по всей горизонтальной проекции;
		// 2) 1,4 и 0,6 на последовательных половинах каждого шага l.
		// H - высота конька над землёй, не амплитуда «зуба» и не фактор μ.
		// Для обычного шедового покрытия ce=1 по п. 10.6.
		L *= float64(s.Count)
		add("1. Равномерное загружение", "Б.4, рисунок Б.7, вариант 1", "μ=1,0 по всей горизонтальной проекции шедового покрытия", snowMuInterval(0, L, 1))
		arr := make([]SnowInterval, 0, 2*s.Count)
		for j := 0; j < s.Count; j++ {
			x := float64(j) * s.Span
			arr = append(arr, snowMuInterval(x, x+s.Span/2, 1.4), snowMuInterval(x+s.Span/2, x+s.Span, .6))
		}
		add("2. Неравномерное загружение шедов", "Б.4, рисунок Б.7, вариант 2", "На каждой паре полупролётов μ=1,4 и μ=0,6 одновременно", arr...)
	case "multi_gable":
		n := s.Count
		L *= float64(n)
		add("1. Равномерная по пролётам", "рисунок Б.8, вариант 1", "μ=1; ширина одного пролёта указана в исходных данных", snowMuInterval(0, L, 1))
		if s.Angle >= 15 {
			arr := make([]SnowInterval, 0, 4*n)
			for j := 0; j < 4*n; j++ {
				a := float64(j) * s.Span / 4
				b := a + s.Span/4
				v := .6
				if n == 2 {
					if (a+b)/2 > .5*s.Span && (a+b)/2 < 1.5*s.Span {
						v = 1.4
					}
				}
				if n >= 3 {
					u := math.Mod((a+b)/2, s.Span) / s.Span
					if u < .25 || u > .75 {
						v = 1.4
					}
				}
				arr = append(arr, snowMuInterval(a, b, v))
			}
			variant := 2
			if n >= 3 {
				variant = 3
			}
			add(fmt.Sprintf("2. Неравномерная (вариант %d)", variant), "рисунок Б.8", "Б.5: распределение 0,6/1,4 в пролётах", arr...)
		}
		if s.Angle >= 30 {
			arr := snowValleyTriangles(s.Span, n)
			add("3. Вариант по рисунку Б.9", "Б.5, отсылка к рисунку Б.9, вариант 2", "Треугольная эпюра: максимум μ=2 у ендов, нуль в середине пролёта", arr...)
		}
		if math.Abs(s.Angle) > 20 {
			fullCount := len(cases)
			// П. 10.4: one slope in EVERY bay, including the reversed
			// and alternating directions. These are independent load cases.
			for scheme := 0; scheme < 4; scheme++ {
				arr := make([]SnowInterval, 0, 2*n)
				for bay := 0; bay < n; bay++ {
					loaded := 0
					switch scheme {
					case 1:
						loaded = 1
					case 2:
						loaded = bay % 2
					case 3:
						loaded = 1 - bay%2
					}
					for side := 0; side < 2; side++ {
						start := (float64(bay) + float64(side)/2) * s.Span
						value := 0.0
						if side == loaded {
							value = 1
						}
						arr = append(arr, snowMuInterval(start, start+s.Span/2, value))
					}
				}
				add(fmt.Sprintf("Частичная нагрузка: один скат в каждом пролёте, схема %d", scheme+1), "п. 10.4; Б.5", "Один нагруженный скат каждого пролёта; чередование и зеркальные направления", arr...)
			}
			// A second normative arrangement consists of TWO adjacent slopes
			// at the valley between bays, repeated after skipping a bay.
			for offset := 0; offset < 2 && offset < n-1; offset++ {
				arr := make([]SnowInterval, 0, 2*n)
				for j := 0; j < n; j++ {
					for k := 0; k < 2; k++ {
						start := (float64(j) + float64(k)/2) * s.Span
						value := 0.0
						for seam := offset; seam < n-1; seam += 2 {
							if j == seam && k == 1 || j == seam+1 && k == 0 {
								value = 1
							}
						}
						arr = append(arr, snowMuInterval(start, start+s.Span/2, value))
					}
				}
				add(fmt.Sprintf("Частичная нагрузка: два смежных ската через пролёт, схема %d", offset+1), "п. 10.4; Б.5", "Пары соседних скатов у ендов с чередованием пролётов", arr...)
			}
			// Additional local one-slope-per-selected-bay checks.
			for bay := 0; bay < n; bay++ {
				for side := 0; side < 2; side++ {
					arr := make([]SnowInterval, 0, 2*n)
					for j := 0; j < n; j++ {
						for k := 0; k < 2; k++ {
							x1 := float64(j)*s.Span + float64(k)*s.Span/2
							val := 0.0
							if j == bay && k == side {
								val = 1
							}
							arr = append(arr, snowMuInterval(x1, x1+s.Span/2, val))
						}
					}
					add(fmt.Sprintf("Частичная нагрузка: пролёт %d, скат %d", bay+1, side+1), "Б.5, дополнительная проверка", "Отдельная локальная проверка одного ската; не заменяет схемы п. 10.4", arr...)
				}
			}
			masks := append([]SnowCase(nil), cases[fullCount:]...)
			partial := snowNormMaskedCases(cases[:fullCount], masks)
			cases = append(cases[:fullCount], partial...)
		}
		if s.Angle < 15 && L > 100 && s.Width > 100 {
			arr := make([]SnowInterval, 0, n)
			other := make([]SnowInterval, 0, n)
			for i := 0; i < n; i++ {
				v := .9
				if i%2 == 1 {
					v = 1.1
				}
				arr = append(arr, snowMuInterval(float64(i)*s.Span, float64(i+1)*s.Span, v))
				other = append(other, snowMuInterval(float64(i)*s.Span, float64(i+1)*s.Span, 2-v))
			}
			add("Неравномерная 0,9/1,1 по пролётам", "Б.5", "Оба габарита более 100 м, α<15°; μ=0,9 и 1,1 в смежных пролётах", arr...)
			add("Неравномерная 1,1/0,9 по пролётам", "Б.5", "Обратная последовательность коэффициентов 0,9 и 1,1", other...)
		}
	case "multi_vault":
		n := s.Count
		L *= float64(n)
		add("1. Равномерная по сводам", "рисунок Б.9, вариант 1", "μ=1", snowMuInterval(0, L, 1))
		if s.Rise > s.Span*.1 {
			arr := snowValleyTriangles(s.Span, n)
			add("2. Снег в ендовах", "рисунок Б.9, вариант 2", "Треугольная эпюра, μ=2 у ендов", arr...)
		}
		if snowVaultPartialRequired(s.Span, s.Rise) {
			fullCount := len(cases)
			for offset := 0; offset < 2 && offset < n-1; offset++ {
				add(fmt.Sprintf("Частичная нагрузка: смежные своды через пролёт, схема %d", offset+1), "п. 10.4; Б.6", "Нагружены соседние половины сводов у каждой второй ендовы; исходное распределение сохранено", snowAdjacentHalfPairs(s.Span, n, offset)...)
			}
			masks := append([]SnowCase(nil), cases[fullCount:]...)
			cases = append(cases[:fullCount], snowNormMaskedCases(cases[:fullCount], masks)...)
		}
	case "skylight":
		// B.3 closed centred longitudinal lantern. Four cross sections form two
		// simultaneous A/C/B arrangements. μ3 alone has the limits after (Б.2).
		p := snowLanternFactors(s)
		a, b, b1, mu1, mu2, mu3 := p.a, p.b, p.b1, p.mu1, p.mu2, p.mu3
		a1 := []SnowInterval{snowMuInterval(0, L, 1)}
		c1 := []SnowInterval{snowMuInterval(0, b, mu2), snowMuInterval(b, b+a, mu1), snowMuInterval(b+a, L, mu2)}
		a2 := snowLanternClean([]SnowInterval{snowMuInterval(0, b-b1, 1), snowMuInterval(b-b1, b+a+b1, mu3), snowMuInterval(b+a+b1, L, 1)})
		c2 := snowLanternClean([]SnowInterval{snowMuInterval(0, b-b1, 1), snowMuInterval(b-b1, b, mu3), snowMuInterval(b, b+a, 0), snowMuInterval(b+a, b+a+b1, mu3), snowMuInterval(b+a+b1, L, 1)})
		add("1A. Равномерная (зона A)", "Б.3, рисунок Б.5, вариант 1", "В зоне A μ=1", a1...)
		add("1C. По бокам фонаря (зона C)", "Б.3, рисунок Б.5, вариант 1", fmt.Sprintf("a=%.3f; b=%.3f; μ1=%.4f; μ2=%.4f", a, b, mu1, mu2), c1...)
		add("2A. Накопление в центре (зона A)", "Б.3, рисунок Б.5, вариант 2", fmt.Sprintf("b1=%.3f; μ3=%.4f", b1, mu3), a2...)
		add("2C. У боковых стенок (зона C)", "Б.3, рисунок Б.5, вариант 2", "Две зоны переноса у боковых стен фонаря; в середине μ=0", c2...)
		// Примечание 3 к Б.3: у фонарей на широких плоских скатах
		// требуется проверка дополнительного местного заноса как у перепада Б.8.
		// Не суммируем независимые варианты; оба направления рассматриваем отдельно.
		if b > 24 && math.Abs(s.Angle) < 15 {
			w := s
			w.Shape = "wall"
			w.RightRoof = nil
			w.H = s.H
			w.Span = b
			w.Upper = 0
			w.Lower = b
			w.LowerShape = "flat"
			w.UpperRoof = SnowRoofPart{Shape: "flat", Span: 0}
			w.LowerRoof = SnowRoofPart{Shape: "flat", Span: b, Width: s.Width, RoofHeight: s.RoofHeight}
			w.CE = 1 // п. 10.9(б): местный занос не снижается коэффициентом сноса
			other, err := snowCases(w)
			if err != nil {
				return nil, fmt.Errorf("Дополнительный расчёт по Б.3 и Б.8: %w", err)
			}
			for _, c := range other {
				if !strings.Contains(c.Title, "У высокой стены") {
					continue
				}
				left := append(snowMirrorIntervals(c.Intervals, b), snowMuInterval(b, L, 1))
				right := []SnowInterval{snowMuInterval(0, b+a, 1)}
				for _, v := range c.Intervals {
					v.X1 += b + a
					v.X2 += b + a
					right = append(right, v)
				}
				add("Дополнительное местное загружение у левого ската фонаря", "Б.3, примечание 3; Б.8, рисунок Б.11", "Плоский широкий скат b>24 м; отдельная схема переноса снега по действующей модели Б.8", left...)
				add("Дополнительное местное загружение у правого ската фонаря", "Б.3, примечание 3; Б.8, рисунок Б.11", "Плоский широкий скат b>24 м; отдельная схема переноса снега по действующей модели Б.8", right...)
			}
		}
		// Н-01.2: retain the literal variant AND a distinct no-increase alternative.
		if mu3 < 1 {
			aAlt := snowLanternClean([]SnowInterval{snowMuInterval(0, b-b1, 1), snowMuInterval(b-b1, b+a+b1, 1), snowMuInterval(b+a+b1, L, 1)})
			cAlt := snowLanternClean([]SnowInterval{snowMuInterval(0, b-b1, 1), snowMuInterval(b-b1, b, 1), snowMuInterval(b, b+a, 0), snowMuInterval(b+a, b+a+b1, 1), snowMuInterval(b+a+b1, L, 1)})
			note := fmt.Sprintf("Вариант 2. Реализация Б: по формуле СП μ₃=%.4f<1; отсутствие повышенного накопления — μ₃=1. Незагруженное покрытие фонаря в зоне C сохранено.", mu3)
			add("7A. Вариант 2. Реализация Б, зона A", "Б.3; согласованное решение Н-01.2", note, aAlt...)
			add("7C. Вариант 2. Реализация Б, зона C", "Б.3; согласованное решение Н-01.2", note, cAlt...)
			for j, strip := range [][2]float64{{0, b}, {b + a, L}} {
				n := 8 + j
				desc := note + " Частичное загружение: " + []string{"левый", "правый"}[j] + " участок шириной b."
				add(fmt.Sprintf("%dA. %s", n, desc), "п. 10.4; Б.3; Н-01.2", desc, snowLanternStrip(aAlt, L, strip[0], strip[1])...)
				add(fmt.Sprintf("%dC. %s", n, desc), "п. 10.4; Б.3; Н-01.2", desc, snowLanternStrip(cAlt, L, strip[0], strip[1])...)
			}
		}
		for i, base := range []struct{ a, c []SnowInterval }{{a1, c1}, {a2, c2}} {
			for j, strip := range [][2]float64{{0, b}, {b + a, L}} {
				n := 3 + 2*i + j
				side := []string{"левый", "правый"}[j]
				desc := fmt.Sprintf("Частичное загружение, вариант %d, %s участок шириной b", i+1, side)
				add(fmt.Sprintf("%dA. %s", n, desc), "п. 10.4; Б.3", desc, snowLanternStrip(base.a, L, strip[0], strip[1])...)
				add(fmt.Sprintf("%dC. %s", n, desc), "п. 10.4; Б.3", desc, snowLanternStrip(base.c, L, strip[0], strip[1])...)
			}
		}
	case "parapet":
		cases = append(cases, snowParapetCases(s)...)
	case "double_step":
		return snowDoubleStepCompute(s)
	case "wall", "step":
		if !num(s.StepGap) || s.StepGap < 0 {
			return nil, fmt.Errorf("Разрыв между покрытиями должен быть неотрицательным")
		}
		return snowStepGroups(s)
	case "cone":
		// B.12, figure B.15 and equations B.12–B.13. Variant 2 is spatial:
		// μ₂ = C_r2 * (z/r) * sin β, 0≤β≤180°; the meridional epure shown
		// in reports is ONLY the section at β=90°, not a blanket 2D load.
		uniform := snowRoofMu(s.Angle)
		add("1. Равномерная на конусе", "рисунок Б.15, вариант 1; таблица Б.3", "Коэффициент μ₁ по таблице Б.3; равномерно по круговой кровле", snowMuInterval(0, L, uniform))
		// At alpha >=60 the normative coefficient is zero on the whole
		// cone. Do not extrapolate the B.13 drift expression beyond 60°.
		if s.Angle >= 60 {
			return cases, nil
		}
		if s.Angle > 7 {
			c := snowConeDriftCoefficient(s.Angle)
			radius := L / 2
			arr := []SnowInterval{snowMuInterval(0, radius, 0), snowLinearInterval(radius, L, 0, c)}
			add("2. Пространственный занос: β=90°", "рисунок Б.15, вариант 2; формулы (Б.12), (Б.13)", fmt.Sprintf("Показан только меридиональный разрез при β=90°; пространственный закон μ₂(z,β)=C·(z/r)·sinβ; C=%s. Полное распределение задано полярными координатами; расчётное сечение линейно.", decimalInput(c, 3)), arr...)
			p := &cases[len(cases)-1]
			for i := 0; i <= 12; i++ {
				r := radius * float64(i) / 12
				for j := 0; j <= 24; j++ {
					beta := 360 * float64(j) / 24
					mu := c * r / radius * snowLoadedSine(beta)
					p.Polar = append(p.Polar, SnowPolarPoint{Radius: r, Beta: beta, Mu: mu})
				}
			}
		}
	case "sphere_cone":
		return snowSphereConeCases(s)
	case "dome":
		d := s.Span
		f := s.Rise
		uniform := func(alpha float64) float64 { return snowRoofMu(alpha) }
		R := d*d/(8*f) + f/2
		r := d / 2
		aEnd := 2 * math.Atan2(2*f, d) * 180 / math.Pi
		// At f>D/2 the spherical cap has an overhang; its largest
		// horizontal projection is 2R, not the diameter between supports.
		// The steep outer annulus (including local slopes above 90°)
		// receives μ=0 under B.11. Preserve its zero region in the epure.
		projection := d
		if f > d/2 {
			projection = 2 * R
			r = projection / 2
		}
		pointAngle := func(z float64) float64 {
			a := math.Asin(math.Min(1, math.Abs(z)/R)) * 180 / math.Pi
			for _, critical := range []float64{30, 45, 60} {
				if math.Abs(a-critical) < 1e-10 {
					return critical
				}
			}
			return a
		}
		mu1 := func(z float64) float64 { return uniform(pointAngle(z)) }
		v1 := snowDomeProfile(R, r, true, mu1)
		add("1. Симметричная на сферической крыше", "Б.11, рисунок Б.14, вариант 1; таблица Б.2", fmt.Sprintf("Коэффициент μ1 определяется по местному уклону α; R=%s м, угол у опоры=%s° (при α≥60° μ=0).", decimalInput(R, 3), decimalInput(aEnd, 2)), v1...)
		if snowAbove(f/d, .05) {
			cr := 2.55 - math.Exp(.8-14*f/d)
			r1 := R * math.Sin(math.Pi/6)
			mu2 := func(z, beta float64) float64 {
				if snowLoadedSine(beta) <= 0 {
					return 0
				}
				a := pointAngle(z)
				v := 0.
				if z <= r1 {
					v = cr * math.Pow(z/r1, 2)
				} else if a <= 45 {
					v = cr + (a-30)/15*(1.5-cr)
				} else if a < 60 {
					v = 1.5 * (60 - a) / 15
				}
				return math.Max(0, v) * snowLoadedSine(beta)
			}
			arr := snowDomeProfile(R, r, false, func(z float64) float64 { return mu2(z, 90) })
			add("2. Пространственный занос на сферической крыше", "Б.11, рисунок Б.14, вариант 2; формула (Б.10)", fmt.Sprintf("μ2(z,β) = Cr1×(z/r1)²×sinβ в пределах z≤r1; Cr1=%s, r1=%s м; за r1 — линейная интерполяция по углу α (30°–60°). Эпюра — сечение β=90°, полное распределение задано полярными координатами.", decimalInput(cr, 4), decimalInput(r1, 3)), arr...)
			p := &cases[len(cases)-1]
			for _, z := range snowRoundTableRadii(r, R, 20) {
				for j := 0; j <= 24; j++ {
					beta := 360 * float64(j) / 24
					p.Polar = append(p.Polar, SnowPolarPoint{Radius: z, Beta: beta, Mu: mu2(z, beta)})
				}
			}
			if s.DomeObstacles || !s.Exposed {
				mu3 := func(z, beta float64) float64 { return snowDomeVariant3(f, d, pointAngle(z), beta) }
				arr3 := snowDomeProfile(R, r, false, func(z float64) float64 { return mu3(z, 90) })
				add("3. Занос при препятствиях или шероховатости", "Б.11, рисунок Б.14, вариант 3; формула (Б.11)", "Вариант для шероховатых покрытий, фонарей, снегозадерживающих преград или защищённости от ветра; μ2=3√(2f/d)·sin(3α)·sinβ. Эпюра — только меридиональное сечение β=90°.", arr3...)
				p3 := &cases[len(cases)-1]
				for _, z := range snowRoundTableRadii(r, R, 20) {
					for j := 0; j <= 24; j++ {
						beta := 360 * float64(j) / 24
						p3.Polar = append(p3.Polar, SnowPolarPoint{Radius: z, Beta: beta, Mu: mu3(z, beta)})
					}
				}
			}
		}

	default:
		return nil, fmt.Errorf("Неизвестный тип покрытия")
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("Для выбранного покрытия нет расчётных схем")
	}
	return cases, nil
}

// snowEdgeAtAbutment returns the actual roof elevation at the common wall.
// The sign of an one-pitch roof means the direction of inclination when
// walking from left to right. H for a mono roof denotes its upper edge.
func snowEdgeAtAbutment(p SnowRoofPart, rightEnd bool) float64 {
	if p.Shape == "flat" {
		return p.RoofHeight
	}
	if p.Shape == "mono" {
		positive := p.resolvedAngle() >= 0
		if positive == rightEnd {
			return p.RoofHeight
		}
		return p.RoofHeight - math.Abs(p.Rise)
	}
	return p.RoofHeight - math.Abs(p.Rise)
}

func snowLowerCanopyForPair(left, right SnowRoofPart, leftCanopy, rightCanopy bool) bool {
	a, b := snowEdgeAtAbutment(left, true), snowEdgeAtAbutment(right, false)
	if a < b-1e-6 {
		return leftCanopy
	}
	if b < a-1e-6 {
		return rightCanopy
	}
	return false
}

// snowPairedCases forms one horizontal axis for two independent neighbouring roof
// profiles. The same-level and step cases remain alternatives, never added.
func snowPairedCases(s SnowCalc) ([]SnowCase, error) {
	right := *s.RightRoof
	left := SnowRoofPart{Shape: s.Shape, Span: s.Span, Angle: s.Angle, Rise: s.Rise, SlopeMode: s.SlopeMode, RoofHeight: s.RoofHeight, Width: s.Width, SkylightWidth: s.SkylightWidth, LanternHeight: s.H, LanternRise: s.LanternRise, WarmRoof: s.WarmRoof, RidgeEquipment: s.RidgeEquipment, Transport: s.LeftTransport, LongitudinalSteps: s.LongitudinalSteps}
	if right.Width <= 0 {
		right.Width = left.Width
	}
	// The abutment is at the RIGHT end of the left roof and LEFT end of the right roof.
	left.EdgeLevel = snowEdgeAtAbutment(left, true)
	if right.RoofHeight > 0 {
		right.EdgeLevel = snowEdgeAtAbutment(right, false)
	}
	if right.RoofHeight == 0 && right.EdgeLevel == 0 {
		right.EdgeLevel = left.EdgeLevel
	}
	individual := func(p SnowRoofPart) ([]SnowCase, error) {
		x := s
		x.RightRoof = nil
		x.RidgeEquipment = p.RidgeEquipment && !snowRidgeSharedJoint(s)
		x.Shape = p.Shape
		x.LongitudinalSteps = p.LongitudinalSteps
		x.Span = p.Span
		x.Angle = p.resolvedAngle()
		x.Rise = p.Rise
		x.SlopeMode = "angle"
		x.Count = 2
		x.SkylightWidth = p.SkylightWidth
		x.H = p.LanternHeight
		x.LanternRise = p.LanternRise
		x.WarmRoof = p.WarmRoof
		x.RoofHeight = p.RoofHeight
		if p.Width > 0 {
			x.Width = p.Width
		}
		return snowCases(x)
	}
	lc, err := individual(left)
	if err != nil {
		return nil, err
	}
	rc, err := individual(right)
	if err != nil {
		return nil, err
	}
	if s.StepGap > 0 && snowPairEffectiveStep(left, right) < s.Ground/2 {
		return snowPairLocalCases(s, left, right, lc, rc, true), nil
	}
	if grouped, ok, e := snowB7PitchedPair(s, left, right, lc, rc); ok || e != nil {
		return grouped, e
	}
	if snowPairEffectiveStep(left, right) < s.Ground/2 && (left.Shape == "skylight" || right.Shape == "skylight") {
		return snowPairLocalCases(s, left, right, lc, rc, false), nil
	}
	move := func(parts []SnowInterval, delta float64) []SnowInterval {
		out := make([]SnowInterval, 0, len(parts))
		for _, v := range parts {
			v.X1 += delta
			v.X2 += delta
			out = append(out, v)
		}
		return out
	}
	combine := func(title, source, note string, l, r SnowCase) SnowCase {
		// Preserve the normative μ of each roof: reduced load must not carry
		// the thermal factor. A common ct is applied outside these intervals.
		p := append(move(l.Intervals, 0), move(r.Intervals, left.Span)...)
		c := snowCase(title, source, note, p...)
		if len(l.PlanRegions) > 0 || len(r.PlanRegions) > 0 {
			c.PlanRegions = append(snowPlanRegionsForRoof(l, left, 0, "left"), snowPlanRegionsForRoof(r, right, left.Span, "right")...)
			c.IntervalsRole = "transverse_envelope_only"
			c.Note += " Плановые области заданы по каждому покрытию; координата y отсчитывается от его собственного торца. При неизвестном смещении торцов фактическое сопряжение устанавливает инженер."
		}
		return c
	}
	out := []SnowCase{combine("1. Основное загружение обоих пролётов", "приложение Б, нормативные схемы каждого покрытия", "Загрузка каждого пролёта по его собственной форме; совместно показаны основные варианты", lc[0], rc[0])}
	for i := 1; i < len(lc); i++ {
		out = append(out, combine(fmt.Sprintf("Левый пролёт: %s", lc[i].Title), lc[i].Source, lc[i].Note, lc[i], rc[0]))
	}
	for i := 1; i < len(rc); i++ {
		out = append(out, combine(fmt.Sprintf("Правый пролёт: %s", rc[i].Title), rc[i].Source, rc[i].Note, lc[0], rc[i]))
	}
	// Offset lantern ends are outside the automatic combined-zone model (Н-02.3).
	if math.Abs(left.EdgeLevel-right.EdgeLevel) > 1e-6 || snowPairEffectiveStep(left, right) >= s.Ground/2 || s.StepGap > 0 {
		step := s
		step.RightRoof = nil
		step.Shape = "step"
		step.CE = 1
		isLeftHigh := left.EdgeLevel > right.EdgeLevel
		step.StepWallAtRight = !isLeftHigh
		if isLeftHigh {
			step.UpperRoof = left
			step.LowerRoof = right
		} else {
			step.UpperRoof = right
			step.LowerRoof = left
		}
		step.H = step.UpperRoof.EdgeLevel - step.LowerRoof.EdgeLevel
		if g := step.UpperRoof.Transport; g != nil {
			step.H += g.SolidParapetHeight
		}
		step.Upper = step.UpperRoof.Span
		step.Lower = step.LowerRoof.Span
		step.LowerShape = step.LowerRoof.Shape
		if !isLeftHigh && step.LowerRoof.Shape == "mono" && step.LowerRoof.Transport == nil {
			g := snowTransportDefault(step.LowerRoof)
			g.ReverseBeta = !g.ReverseBeta
			step.LowerRoof.Transport = &g
		}
		if step.LowerRoof.Width > 0 {
			step.Width = step.LowerRoof.Width
		}
		step.Angle = step.LowerRoof.resolvedAngle()
		step.Rise = step.LowerRoof.Rise
		step.SlopeMode = "angle"
		step.Span = left.Span + right.Span
		stepCases, err := snowCases(step)
		if err != nil {
			return nil, fmt.Errorf("перепад между пролётами: %w", err)
		}
		return stepCases, nil
	}
	return out, nil
}

// SnowEnvironment computes the normative exposure/thermal coefficients from
// user-understandable conditions. Missing winter climate data MUST NOT imply
// a reduction. SP 20.13330.2016 clauses 10.5-10.11, 11.1.6.
func SnowEnvironment(s SnowCalc) SnowCalc {
	if m, ok := snowStandardPair(s); ok {
		m = SnowEnvironment(m)
		s.CE, s.CT = m.CE, m.CT
		return s
	}
	s.CE, s.CT = 1, 1
	if s.Shape == "hanging" {
		return s
	}
	// A single thermal coefficient cannot describe two different roofs.
	// Reduction is allowed only when BOTH roof segments satisfy 10.10;
	// for unlike constructions ct=1 is intentionally conservative.
	if s.RightRoof != nil && s.RightRoof.Shape != "none" && s.WarmRoof && s.RightRoof.WarmRoof && snowAbove(snowRoofGradient(s), .03) && snowAbove(snowRoofGradient(snowPartCalc(s, *s.RightRoof)), .03) {
		s.CT = .8
	}
	if (s.RightRoof == nil || s.RightRoof.Shape == "none") && s.WarmRoof && snowAbove(snowRoofGradient(s), .03) {
		// The UI checkbox explicitly confirms uninsulated, high heat output and drainage.
		s.CT = .8
	}
	// 10.9: reduction unavailable if T January > -5, or if temperature not known.
	if !s.Exposed || snowTerrainC(s) || !s.JanuarySet || s.JanuaryTemp > -5 {
		return s
	}
	if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		return s
	}
	// 10.8: only for uniform load arrangements on spherical/conical roof in plan.
	if s.Shape == "cone" || s.Shape == "dome" || s.Shape == "sphere_cone" {
		if s.Shape == "sphere_cone" {
			return s
		}
		// Clause 10.8 is expressly restricted to UNIFORM load arrangements.
		// For nonuniform dome/cone designs retain ce=1 conservatively so a
		// single project-wide coefficient cannot understate the drift load.
		if (s.Shape == "cone" && s.Angle > 7) || (s.Shape == "dome" && snowAbove(s.Rise/s.Span, .05)) {
			return s
		}
		d := s.Span
		switch {
		case d <= 60:
			s.CE = .85
		case d >= 100:
			s.CE = 1
		default:
			s.CE = .85 + .00375*(d-60)
		}
		return s
	}
	// 10.9(b): 10.7 wind reduction not applicable at walls and roof steps.
	if !s.WinterWindSet || s.WinterWind <= 3 || s.RoofHeight <= 0 || s.Terrain == "С" {
		return s
	}
	if s.Shape == "wall" || s.Shape == "step" || s.Shape == "skylight" {
		return s
	}
	if !(s.Shape == "flat" || s.Shape == "mono" || s.Shape == "gable" || s.Shape == "vault" || s.Shape == "multi_gable" || s.Shape == "multi_vault") {
		return s
	}
	if s.Shape == "mono" || s.Shape == "gable" || s.Shape == "multi_gable" {
		if math.Abs(s.Angle) > 10 {
			return s
		}
	} else if (s.Shape == "vault" || s.Shape == "multi_vault") && snowAbove(s.Rise/s.Span, .05) {
		return s
	}
	length := s.Span
	if s.Shape == "multi_gable" || s.Shape == "multi_vault" {
		length *= float64(s.Count)
	}
	if length <= 0 || s.Width <= 0 {
		return s
	}
	b := math.Min(length, s.Width)
	lmax := math.Max(length, s.Width)
	lc := math.Min(100, 2*b-b*b/lmax)
	h := s.RoofHeight
	if h > 300 {
		return s // No tabulated k above 300 m; retain ce=1.
	}
	heights := []float64{5, 10, 20, 40, 60, 80, 100, 150, 200, 250, 300}
	kA := []float64{.75, 1, 1.25, 1.5, 1.7, 1.85, 2, 2.25, 2.45, 2.65, 2.75}
	kB := []float64{.5, .65, .85, 1.1, 1.3, 1.45, 1.6, 1.9, 2.1, 2.3, 2.5}
	vals := kB
	if s.Terrain == "А" {
		vals = kA
	}
	k := vals[0]
	if h == 300 {
		k = vals[len(vals)-1]
	} else if h > 5 {
		for i := 1; i < len(heights); i++ {
			if h <= heights[i] {
				q := (h - heights[i-1]) / (heights[i] - heights[i-1])
				k = vals[i-1] + q*(vals[i]-vals[i-1])
				break
			}
		}
	}
	// Table 10.2: January ranges [-15,-5],[-25,-15],(<-25);
	// winter wind ranges (3,4], (4,6], (>6).
	windCol := 0
	if s.WinterWind > 6 {
		windCol = 2
	} else if s.WinterWind > 4 {
		windCol = 1
	}
	tempRow := 0
	if s.JanuaryTemp < -25 {
		tempRow = 2
	} else if s.JanuaryTemp < -15 {
		tempRow = 1
	}
	kvA := [][]float64{{1.4, 1.3, 1.3}, {1.4, 1.3, 1.2}, {1.3, 1.2, 1.2}}
	kvB := [][]float64{{1.4, 1.4, 1.3}, {1.4, 1.4, 1.3}, {1.4, 1.3, 1.2}}
	kv := kvB[tempRow][windCol]
	if s.Terrain == "А" {
		kv = kvA[tempRow][windCol]
	}
	ce := (kv - .4*math.Sqrt(k)) * (.8 + .002*lc)
	s.CE = math.Min(1, math.Max(.5, ce))
	return s
}
func snowRoofGradient(s SnowCalc) float64 {
	switch s.Shape {
	case "flat", "wall", "shed", "parapet":
		return 0
	case "vault", "multi_vault", "dome":
		if s.Span > 0 {
			return 2 * s.Rise / s.Span
		}
		return 0
	default:
		return math.Abs(math.Tan(s.Angle * math.Pi / 180))
	}
}
func (s SnowCalc) ReducedApplicable() bool { return s.JanuarySet && s.JanuaryTemp <= -5 }
func SnowCompute(s SnowCalc) (SnowCalc, error) {
	z, e := snowComputeBase(s)
	if e != nil {
		return z, e
	}
	cases, warnings := snow694BoundaryCases(z)
	z.Cases = cases
	z.BoundaryWarnings = warnings
	return z, nil
}
func snowComputeBase(s SnowCalc) (SnowCalc, error) {
	if s.RoofAssembly != nil {
		return snowAssemblyCompute(s)
	}
	if snowSpecialShape(s.Shape) {
		return snowSpecialCompute(s)
	}
	if e := snowDeriveLongitudinalWidths(&s); e != nil {
		return s, e
	}
	s.B14 = nil
	s.Slide = nil
	s.B14Result = nil
	s.SlideResult = nil
	if s.Shape == "hanging" {
		s.Angle, s.Rise = 0, 0
		s.WarmRoof = false
	}
	if s.Shape == "double_step" {
		g, e := snowDoubleStepParts(s)
		if e != nil {
			return s, e
		}
		s.Span = g.Left.Span + g.Middle.Span + g.Right.Span
		s.Width = g.Middle.Width
		s.RoofHeight = math.Max(g.Left.RoofHeight, g.Right.RoofHeight)
		s.RightRoof = nil
		s.Angle = 0
		s.Rise = 0
		s.H = 0
	}
	if s.Shape == "sphere_cone" {
		if s.BetaStep == 0 {
			s.BetaStep = 15
		}
		if s.SlopeMode == "height" && s.SkylightWidth > 0 {
			s.Angle = math.Atan2(s.Rise, s.SkylightWidth) * 180 / math.Pi
		}
		sphereConeExpandDiameter(&s)
		s.Width = s.Span // круглое в плане покрытие, отдельной длины B нет
	}
	snowResolveSlope(&s)
	s = SnowEnvironment(s)
	cases, err := snowCases(s)
	if err != nil {
		return s, err
	}
	if s.Shape == "skylight" && (s.RightRoof == nil || s.RightRoof.Shape == "none") {
		cases = snowLanternComplete(s, cases)
	}
	cases = snowAddSectorPartialCases(s, cases)
	snowRoundCasesCE(s, cases)
	s.Cases = snowFilterAdditional(s, cases)
	return s, nil
}
func (s SnowCalc) Q(mu float64) float64        { return s.Ground * s.CE * s.CT * mu }
func (s SnowCalc) QDesign(mu float64) float64  { return s.Q(mu) * s.Gamma }
func (s SnowCalc) QReduced(mu float64) float64 { return .5 * s.Ground * mu }
func (s SnowCalc) MaxMu(c SnowCase) float64 {
	max := c.PeakMu
	for _, in := range c.Intervals {
		max = math.Max(max, in.maxMu())
	}
	return max
}
func (s SnowCalc) ReportName() string {
	return "Снеговая нагрузка: " + snowShapeTitle(s.Shape)
}
func (s SnowCalc) FormulaLines() []string {
	if snowSpecialShape(s.Shape) {
		return snowSpecialNotes(s)
	}
	lines := []string{fmt.Sprintf("Sн = μ·ce·ct·Sg = μ × %s × %s × %s кПа (п. 10.1 СП 20.13330.2016)", decimalInput(s.CE, 3), decimalInput(s.CT, 3), decimalInput(s.Ground, 3)), fmt.Sprintf("Sр = γf·Sн; γf = %s (п. 10.12 СП 20.13330.2016)", decimalInput(s.Gamma, 3)), fmt.Sprintf("Высота до конька H = %s м; ce = %s; ct = %s; тепловыделение: %s", decimalInput(s.RoofHeight, 2), decimalInput(s.CE, 3), decimalInput(s.CT, 3), yesSnow(s.WarmRoof)), "Нагрузки относятся к горизонтальной проекции покрытия (п. 10.1 СП 20.13330.2016)."}
	if s.ReducedApplicable() {
		lines = append(lines, "Пониженная нормативная: 0,5·μ·Sg; ce=ct=1 (п. 10.11 СП 20.13330.2016)")
	} else {
		lines = append(lines, snowJanuaryReductionReason(s))
	}
	if s.ClimateOrigin == "sp131" && s.ClimateReferencePlace != "" {
		ref := "Приняты климатические параметры по СП 131.13330.2025, таблицам 5.1 и 7.1: " + s.ClimateReferencePlace
		if s.ClimateReferenceRegion != "" {
			ref += " (" + s.ClimateReferenceRegion + ")"
		}
		lines = append(lines, ref)
	} else if s.ClimateOrigin == "manual" {
		lines = append(lines, "Климатические параметры заданы пользователем")
	}
	if n := snowPairSameLevelNote(s); n != "" {
		lines = append(lines, n)
	}
	if n := snowStandardPairNote(s); n != "" {
		lines = append(lines, n)
	}
	for _, w := range []string{snowPairWarning(s), snowRidgeNotice(s), snowLongitudinalNotice(s)} {
		if w != "" {
			lines = append(lines, w)
		}
	}
	lines = append(lines, s.BoundaryWarnings...)
	return lines
}
func yesSnow(ok bool) string {
	if ok {
		return "да"
	}
	return "нет"
}
func (s SnowCalc) SiteLabel() string {
	if strings.TrimSpace(s.Region) == "" {
		return "Sg введено пользователем"
	}
	return "Снеговой район " + s.Region
}

// CurrentSnowForReport refreshes inherited regional snow data when the site
// has changed after saving the roof setup. The project stores only explicit
// user choices; the reports always use the current climatic input.
func (p Project) CurrentSnowForReport() *SnowCalc {
	if p.SnowCalc == nil || !p.SnowCalc.Enabled {
		return nil
	}
	s := *p.SnowCalc
	if s.ClimateOrigin == "sp131" && (p.Site.ClimateJanuarySet || p.Site.ClimateWindSet) {
		s.InheritClimate(p.Site)
		if recalculated, e := SnowCompute(s); e == nil {
			s = recalculated
		}
	}
	if !s.GroundLocal {
		region, sg, _ := p.SnowInputs()
		if sg > 0 {
			s.Region, s.Ground = region, sg
			if calc, e := SnowCompute(s); e == nil {
				s = calc
			}
		}
	}
	return &s
}
