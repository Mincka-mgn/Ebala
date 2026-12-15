//go:build ebala_dev

package main

import (
	"fmt"
	"math"
	"math/rand"
)

func devSnowExample(shape, right string, n int, r *rand.Rand) (SnowCalc, int) {
	s := defaultSnowCalc()
	s.Shape = shape
	s.Region = "II"
	s.Ground = 1
	s.GroundLocal = true
	s.ClimateOrigin = "manual"
	s.JanuarySet = true
	s.JanuaryTemp = -10
	s.WinterWindSet = true
	s.WinterWind = 5
	s.RoofHeight = 12
	s.Span = 24
	s.Width = 30
	s.Angle = 20
	s.Rise = 4
	s.H = 2
	s.SkylightWidth = 6
	s.Count = 3
	s.RidgeEquipment = true
	s.DomeObstacles = true
	shape, right = devSnowTypes(shape, right)
	count := devSnowTestCount(shape)
	switch shape {
	case "parapet":
		count = 20
		s.Span = 48
		s.Width = 30
		s.H = 2
		s.Angle = 0
		s.Rise = 0
		switch n {
		case 2:
			s.H = .49
		case 3:
			s.H = .5
		case 4:
			s.H = .51
		case 5:
			s.Span = 24
			s.H = 1.19
		case 6:
			s.Span = 24.01
			s.H = 1.19
		case 7:
			s.Span = 24
			s.H = 1.2
		case 8:
			s.Span = 24
			s.H = 1.21
		case 9:
			s.Span = 3
			s.Width = 6
			s.H = 1.6
		case 10:
			s.Span = 10
			s.H = 2
			s.Ground = 1.5
			s.Region = "III"
		case 11:
			s.Span = 90
			s.Width = 3
			s.Ground = 1.5
			s.Region = "III"
		case 12:
			s.Span = 72
			s.H = 2
		case 13:
			s.Ground = 1.5
			s.Region = "III"
			s.H = .49
		case 14:
			s.Ground = 1.5
			s.Region = "III"
			s.H = .5
		case 15:
			s.Ground = 1.5
			s.Region = "III"
			s.H = .51
		case 16:
			s.H = .99
			s.Ground = 3
			s.Region = "VI"
		case 17:
			s.H = 1
			s.Ground = 3
			s.Region = "VI"
		case 18:
			s.H = 1.01
			s.Ground = 3
			s.Region = "VI"
		case 19:
			s.Width = 3
			s.H = .34
		case 20:
			s.Width = 3
			s.H = .4
		}
	case "flat":
		s.Angle = 0
		s.Rise = 0
		if n == 2 {
			s.Span = 100
		}
		if n == 3 {
			s.Span = 101
		}
	case "mono", "gable":
		s.Angle = []float64{20, 30, 60}[minIntDev(n-1, 2)]
	case "multi_gable":
		s.Angle = []float64{20, 30, 60}[minIntDev(n-1, 2)]
		switch n {
		case 4:
			s.Count = 2
			s.Angle = 15
		case 5:
			s.Count = 5
			s.Span = 24
			s.Width = 110
			s.Angle = 10
		case 6:
			s.Count = 4
			s.Span = 25
			s.Width = 110
			s.Angle = 10
		}
	case "vault":
		s.SlopeMode = "height"
		// Multi-case reference first, then shallow f/L=.05, edge angles
		// above 20, 30 and 60 degrees, and a semicircle.
		s.Rise = []float64{4, 1.2, 2.2, 3.3, 7, 12}[minIntDev(n-1, 5)]
		if n == 6 {
			s.RoofHeight = 16
		}
	case "dome":
		s.SlopeMode = "height"
		s.Rise = []float64{4, 2.4, 7}[minIntDev(n-1, 2)]
	case "multi_vault":
		s.SlopeMode = "height"
		s.Rise = []float64{4, 2.4, 7}[minIntDev(n-1, 2)]
		if n == 4 {
			s.Rise = 2.115 // just below 20 degrees; UI rounds to 0.001 m
			s.Count = 4
		}
		if n == 5 {
			s.Rise = 3
			s.Count = 5
		}
	case "cone":
		s.Angle = []float64{25, 7, 45}[minIntDev(n-1, 2)]
	case "skylight":
		s.Angle = 5
		if n == 2 {
			s.Span = 60
		}
		if n == 3 {
			s.H = .6
			s.LanternRise = 1.5
		}
		if n == 4 {
			s.Span = 12
			s.SkylightWidth = 8
			s.H = 3
		}
		if n == 5 {
			s.H = .5
			s.Region = "VIII"
			s.Ground = 4
		}
	case "shed":
		s.Angle = 0
		s.Rise = 0
		s.Count = []int{3, 2, 5}[minIntDev(n-1, 2)]
	}
	if n > count {
		zones := []string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII"}
		s.Region = zones[r.Intn(len(zones))]
		s.Ground, _ = snowForZone(s.Region)
		s.Span = float64(12 + r.Intn(61))
		s.Width = float64(18 + r.Intn(43))
		s.RoofHeight = float64(12 + r.Intn(25))
		s.Angle = float64(r.Intn(46))
		s.Rise = math.Round(s.Span*(.08+.12*r.Float64())*100) / 100
		s.H = float64(5+r.Intn(26)) / 10
		s.SkylightWidth = math.Round(s.Span*.25*100) / 100
		s.Count = 2 + r.Intn(11)
		s.JanuaryTemp = float64(-25 + r.Intn(31))
		s.WinterWind = float64(2 + r.Intn(7))
		switch shape {
		case "flat", "parapet", "shed":
			s.Angle = 0
			s.Rise = 0
		case "skylight":
			s.Angle = float64(r.Intn(31))
			s.LanternRise = float64(r.Intn(41)) / 10
			s.SkylightWidth = math.Round(s.Span*(.1+.7*r.Float64())*100) / 100
			s.RoofHeight = math.Max(s.RoofHeight, s.Span/2*math.Tan(s.Angle*math.Pi/180)+3)
		case "multi_gable":
			s.Angle = float64(r.Intn(76))
			s.Width = float64(18 + r.Intn(133))
			s.RoofHeight = math.Max(s.RoofHeight, s.Span/2*math.Tan(s.Angle*math.Pi/180)+3)
		case "vault", "multi_vault", "dome":
			s.SlopeMode = "height"
			if shape == "dome" {
				s.Rise = math.Round(s.Span*(.01+.89*r.Float64())*100) / 100
			} else {
				s.Rise = math.Round(s.Span*(.01+.49*r.Float64())*100) / 100
			}
			s.RoofHeight = math.Max(s.RoofHeight, s.Rise+3)
		}
	}
	if shape == "cone" {
		s.RoofHeight = math.Max(s.RoofHeight, s.Span/2*math.Tan(s.Angle*math.Pi/180)+3)
	}
	if shape == "superstructure" {
		g := SnowB14Input{A: 3, B: 4, H: 2, S0: 2, Beta: 35}
		s.Ground = 2
		s.Region = "IV"
		if n == 2 {
			g.A = .9
			g.B = 1.2
			g.H = .4
			g.Beta = 90
		}
		if n == 3 {
			g.A = 6
			g.B = 8
			g.H = 2.5
			g.H1 = 1
			g.AdjacentParapet = true
		}
		if n > count {
			g.A = 1 + r.Float64()*8
			g.B = 1 + r.Float64()*8
			g.H = .2 + r.Float64()*5
			g.Beta = r.Float64() * 180
			g.S0 = .5 + r.Float64()*3
			g.AdjacentParapet = r.Intn(2) == 0
		}
		s.B14 = &g
		s.Span = g.A
		s.Width = g.B
	}
	if shape == "snow_slide" {
		g := SnowSlideInput{S0: 2.4, Alpha: 8, Length: 6, Material: 0}
		if n == 2 {
			g.Alpha = 30
			g.Material = 3
		}
		if n == 3 {
			g.Alpha = 45
			g.Material = 9
		}
		if n > count {
			g.S0 = .5 + r.Float64()*4
			g.Alpha = r.Float64() * 80
			g.Length = 1 + r.Float64()*15
			g.Material = r.Intn(len(snowSlideMaterials))
		}
		s.Slide = &g
		s.Span = g.Length
	}
	if shape == "hanging" {
		s.HangingWidth = s.Span
		if n == 2 {
			s.HangingWidth = s.Span * .75
		}
		if n == 3 {
			s.HangingWidth = s.Span * .4
		}
		if n > count {
			s.HangingWidth = math.Round(s.Span*(.1+.9*r.Float64())*100) / 100
		}
		s.Angle, s.Rise = 0, 0
		s.WarmRoof = false
		s.SlopeMode = "angle"
	}
	if shape == "double_step" {
		p := func(l, z float64) SnowRoofPart {
			return SnowRoofPart{Shape: "flat", Span: l, Width: 30, EdgeLevel: z, RoofHeight: z, SlopeMode: "angle"}
		}
		l, h1, h2 := 40., 3., 4.
		s.Ground = 2
		s.Region = "IV"
		if n == 2 {
			l = 18
		}
		if n == 3 {
			l = 3
			h1, h2 = 6, 6
		}
		if n > count {
			l = float64(3 + r.Intn(58))
			h1 = float64(5+r.Intn(96)) / 10
			h2 = float64(5+r.Intn(96)) / 10
		}
		s.DoubleStep = &SnowDoubleStep{Left: p(24, 8+h1), Middle: p(l, 8), Right: p(30, 8+h2)}
		if n > count {
			for _, p := range []*SnowRoofPart{&s.DoubleStep.Left, &s.DoubleStep.Middle, &s.DoubleStep.Right} {
				p.Width = float64(12 + r.Intn(49))
				if r.Intn(2) == 0 {
					p.Shape = "gable"
					p.Angle = float64(r.Intn(41))
					p.Rise = p.Span / 2 * math.Tan(p.Angle*math.Pi/180)
					p.RoofHeight = p.EdgeLevel + p.Rise
				}
			}
		}
		s.Span = 24 + l + 30
		s.Width = s.DoubleStep.Middle.Width
		s.RoofHeight = math.Max(s.DoubleStep.Left.RoofHeight, s.DoubleStep.Right.RoofHeight)
		s.Angle = 0
		s.Rise = 0
		s.H = 0
	}
	if shape == "multi_gable" {
		s.RoofHeight = math.Max(s.RoofHeight, s.Span/2*math.Tan(s.Angle*math.Pi/180)+3)
	}
	if right != "" && right != "none" && (shape == "flat" || shape == "mono" || shape == "gable" || shape == "vault" || shape == "skylight") {
		p := SnowRoofPart{Shape: right, Span: 20, Width: s.Width, RoofHeight: 12, Angle: 10, Rise: 2, SlopeMode: "angle", SkylightWidth: 5, LanternHeight: 2}
		if right == "vault" {
			p.SlopeMode = "height"
			p.Rise = 3
		}
		if right == "flat" {
			p.Angle = 0
			p.Rise = 0
		}
		if n > count {
			p.Span = float64(12 + r.Intn(21))
			p.RoofHeight = float64(10 + r.Intn(15))
			if right == "skylight" {
				p.LanternRise = float64(r.Intn(31)) / 10
			}
		}
		if n <= count {
			// Standard paired examples: unequal spans and longitudinal lengths,
			// alternate which side is higher, and include a lower canopy.
			p.Span = 18
			p.Width = 36
			if p.Shape == "skylight" {
				p.SkylightWidth = 5
				p.LanternHeight = 2
				p.LanternRise = .5
			}
			snowResolveSlope(&s)
			if p.SlopeMode != "height" {
				run := p.Span
				if p.Shape == "gable" {
					run /= 2
				}
				if p.Shape == "skylight" {
					run = p.Span / 2
				}
				p.Rise = run * math.Tan(p.Angle*math.Pi/180)
			}
			ref := math.Max(12, math.Max(math.Abs(s.Rise), math.Abs(p.Rise))+5)
			lz, rz := ref+4, ref
			if n%2 == 0 {
				lz, rz = ref, ref+4
			}
			s.RoofHeight = lz
			if s.Shape != "flat" && s.Shape != "mono" {
				s.RoofHeight += math.Abs(s.Rise)
			}
			if s.Shape == "mono" && s.Angle < 0 {
				s.RoofHeight += math.Abs(s.Rise)
			}
			p.RoofHeight = rz
			if p.Shape != "flat" {
				p.RoofHeight += math.Abs(p.Rise)
			}
			s.LeftCanopy = n == 2
			s.RightCanopy = n == 3
			left := SnowRoofPart{Shape: s.Shape, Span: s.Span, RoofHeight: s.RoofHeight, Angle: s.Angle, Rise: s.Rise, SlopeMode: s.SlopeMode}
			s.LowerCanopy = snowLowerCanopyForPair(left, p, s.LeftCanopy, s.RightCanopy)
		}
		s.RightRoof = &p
	}
	return s, count
}
func minIntDev(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func devWindExample(geometry string, n int, r *rand.Rand) (WindInput, int) {
	zones := []string{"Ia", "I", "II", "III", "IV", "V", "VI", "VII"}
	s := windDefaultInput("II")
	s.Geometry = geometry
	s.Height = 20
	s.Depth = 30
	s.Rho = 18
	s.RoofRise = 3
	s.ProfileStep = 2.5
	switch n {
	case 2:
		s.Height = 5
		s.RoofRise = 0
	case 3:
		s.Height = 40
		s.RoofRise = 0
		s.PulseMode = "nonresonant"
	default:
		if n > 3 {
			s.Region = zones[r.Intn(len(zones))]
			s.Terrain = []string{"A", "B", "C"}[r.Intn(3)]
			s.Height = float64(5 + r.Intn(76))
			s.Depth = float64(12 + r.Intn(49))
			s.Rho = float64(8 + r.Intn(35))
			s.RoofRise = float64(r.Intn(5))
			s.ProfileStep = []float64{1, 2.5, 5, 10}[r.Intn(4)]
			s.PulseMode = []string{"mean", "nonresonant"}[r.Intn(2)]
			s.StructuralType = []string{"rc", "mixed", "steel"}[r.Intn(3)]
			s.Delta = windStructureDamping(s.StructuralType)
			if r.Intn(5) == 0 {
				s.ManualW0 = true
				s.W0KPa = float64(10+r.Intn(91)) / 100
			}
		}
	}
	if geometry == "free_wall" {
		s.Depth = 0
		s.RoofRise = 0
	}
	s.Z = s.Height
	s.Chi = s.Height
	return s, 3
}
func devIceExample(shape string, n int, r *rand.Rand) (IceLoadCalc, int) {
	s := defaultIceLoad()
	s.Shape = shape
	s.Region = "III"
	s.BaseMM = 10
	s.DiameterMM = 10
	s.HeightStart = 5
	s.HeightEnd = 30
	s.HeightStep = 5
	switch n {
	case 2:
		s.HeightStart = 10
		s.HeightEnd = 30
		s.DiameterMM = 20
	case 3:
		s.HeightStart = 5
		s.HeightEnd = 200
		s.HeightStep = 10
	default:
		if n > 3 {
			s.Region = []string{"I", "II", "III", "IV", "V"}[r.Intn(5)]
			s.BaseMM, _ = iceForZone(s.Region)
			if s.Region == "I" || s.Region == "V" {
				minimum, _ := iceMinZone(s.Region)
				s.BaseMM = minimum + float64(r.Intn(11))/2
				s.BaseFromStudy = true
				s.StudyReference = "Тест"
			}
			s.DiameterMM = float64(5 + r.Intn(66))
			s.HeightStart = float64(5 + 5*r.Intn(5))
			s.HeightEnd = s.HeightStart + float64(5+5*r.Intn(int((100-s.HeightStart)/5)))
			s.HeightStep = []float64{2.5, 5, 10}[r.Intn(3)]
		}
	}
	if n == 2 || n > 3 && r.Intn(2) == 0 {
		s.Wind.Enabled = true
		s.Wind.Zone = "III"
		s.Wind.Terrain = "B"
		s.Wind.Drag = 1.2
		s.Wind.DragSource = "Контрольный пример"
		if n > 3 {
			s.Wind.Zone = []string{"IA", "I", "II", "III", "IV", "V", "VI", "VII"}[r.Intn(8)]
			s.Wind.Terrain = []string{"A", "B", "C"}[r.Intn(3)]
		}
	}
	if n > 3 {
		if r.Intn(3) == 0 {
			maxHeight := 400
			if s.Wind.Enabled {
				maxHeight = 300
			}
			s.HeightEnd = float64(105 + 5*r.Intn((maxHeight-105)/5+1))
			if s.Region == "I" && r.Intn(2) == 0 {
				s.HighZone = "asian_I"
			}
			if s.Region == "V" || r.Intn(3) == 0 {
				s.HighZone = "special"
				b := math.Max(s.BaseMM*2, 20) + float64(r.Intn(21))
				s.HighValuesMM = []float64{b, b + 5 + float64(r.Intn(11)), b + 20 + float64(r.Intn(16))}
				s.StudyReference = "Тест"
			}
		}
		if r.Intn(4) == 0 {
			s.DensityKgM3 = float64(800 + 10*r.Intn(21))
			s.StudyReference = "Тест"
		}
		if s.Wind.Enabled {
			if shape != "round_wire" {
				s.Wind.Drag = float64(5+r.Intn(16)) / 10
				s.Wind.DragSource = "Задано пользователем"
			}
			if r.Intn(3) == 0 {
				s.Wind.DragIced = float64(8+r.Intn(13)) / 10
			}
			if r.Intn(3) == 0 {
				s.Wind.PulseVerified = true
				s.Wind.PulseRatio = float64(r.Intn(16)) / 10
				s.Wind.PulseSource = "Тест"
			}
		}
	}
	if shape == "surface_study" {
		s.Mu2 = .6
		if n > 3 {
			s.Mu2 = float64(1+r.Intn(10)) / 10
		}
	}
	if shape == "round_wire" {
		s.Horizontal = true
	}
	return s, 3
}
func devWeightExample(n int, r *rand.Rand) WeightCalc {
	w := WeightCalc{Name: "Тестовая конструкция", Rows: []WeightRow{{Name: "Железобетон", Kind: "layer", Thickness: 200, Density: 2500, Gamma: 1.1}}}
	if n >= 2 {
		w.Rows = append(w.Rows, WeightRow{Name: "Стяжка", Kind: "layer", Thickness: 50, Density: 2000, Gamma: 1.3})
	}
	if n >= 3 {
		w.Rows = append(w.Rows, WeightRow{Name: "Готовая нагрузка", Kind: "direct", GNorm: 30, Gamma: 1.2})
	}
	if n > 3 {
		w.Rows[0].Thickness = float64(100 + 10*r.Intn(31))
		w.Rows[1].Thickness = float64(20 + 5*r.Intn(17))
		w.Rows[2].GNorm = float64(10 + r.Intn(91))
		nrows := 1 + r.Intn(8)
		for len(w.Rows) < nrows {
			w.Rows = append(w.Rows, WeightRow{Name: fmt.Sprintf("Слой %d", len(w.Rows)+1), Kind: "layer", Thickness: float64(10 + 10*r.Intn(40)), Density: float64(50 + 50*r.Intn(60)), Gamma: []float64{1.05, 1.1, 1.2, 1.3}[r.Intn(4)]})
		}
		w.Rows = w.Rows[:nrows]
		for i := range w.Rows {
			if r.Intn(3) == 0 {
				w.Rows[i] = SwitchWeightKind(w.Rows[i], "direct")
			}
		}
	}
	return w
}
func devTempAreaExample(n, class int, r *rand.Rand) (TempAreaMode, float64, int) {
	base := 9.
	if class == 2 {
		base = 36
	}
	switch n {
	case 1:
		return TempFull, base, 1
	case 2:
		return TempOneFloor, base, 1
	case 3:
		return TempSeveralFloors, base * 4, 3
	}
	return TempAreaMode(r.Intn(3)), float64(1 + r.Intn(400)), 2 + r.Intn(11)
}
func devCraneExample(n int, r *rand.Rand) []TempSelection {
	number, wheels := 1, 2
	switch n {
	case 2:
		wheels = 4
	case 3:
		number = 2
	default:
		if n > 3 {
			number = 1 + r.Intn(2)
			wheels = 2 + 2*r.Intn(2)
		}
	}
	out := []TempSelection{}
	for i := 0; i < number; i++ {
		s := TempSelection{Group: "Краны · ручной ввод", Title: fmt.Sprintf("Тестовый кран %d", i+1), Source: "Контрольный пример (не каталог)", Params: map[string]interface{}{"wheel_count": wheels, "crane_kind": "Опорный", "overall_length_mm": float64((wheels-1)*1500 + 1000)}}
		for j := 0; j < wheels; j++ {
			p := 100.
			if n > 3 {
				p = float64(50 + 5*r.Intn(41))
			}
			s.Wheels = append(s.Wheels, TempWheel{XMM: float64(j * 1500), PKN: p, XKnown: true})
		}
		out = append(out, s)
	}
	return out
}
func devPlacementExample(n int, r *rand.Rand) string {
	switch n {
	case 1:
		return "6"
	case 2:
		return "6; 6"
	case 3:
		return "6; 9; 6"
	}
	return fmt.Sprintf("%d; %d", 6+r.Intn(7), 6+r.Intn(7))
}
func devTestLabel(n, count int) string {
	if n > count {
		return "Тест —"
	}
	return fmt.Sprintf("Тест %d", n)
}
