package main

import (
	"fmt"
	"math"
)

// Geometry measured outward from the wall. Profiles are in that order.
// TransportObstacle is the nearest longitudinal lantern or step (fig. B.11).
type SnowTransportProfile struct {
	Length            float64 `json:"length_m"`
	Shape             string  `json:"shape"`
	Span              float64 `json:"span_m,omitempty"`
	Angle             float64 `json:"angle_degrees,omitempty"`
	Rise              float64 `json:"rise_m,omitempty"`
	TransverseLantern bool    `json:"transverse_lantern,omitempty"`
}
type SnowTransportGeometry struct {
	HasObstacle        bool                   `json:"has_longitudinal_obstacle,omitempty"`
	ObstacleDistance   float64                `json:"obstacle_distance_m,omitempty"` // l*
	ObstacleHeight     float64                `json:"obstacle_height_m,omitempty"`   // h1 or h2
	EndDistance        float64                `json:"end_distance_m,omitempty"`
	EndStrip           bool                   `json:"end_strip,omitempty"` // d1 or d2
	TransverseLantern  bool                   `json:"transverse_lantern,omitempty"`
	Parapet            bool                   `json:"parapet,omitempty"`
	SolidParapetHeight float64                `json:"solid_parapet_height_m,omitempty"`
	Beta               float64                `json:"beta_degrees,omitempty"`
	ReverseBeta        bool                   `json:"reverse_beta,omitempty"`
	Phi                float64                `json:"phi_degrees,omitempty"`
	Profiles           []SnowTransportProfile `json:"profiles,omitempty"`
}
type snowB8Result struct {
	h, h5, l1, l2, m1, m2, contrib1, contrib2, raw, peak, bg, b, capMu float64
	applicable                                                         bool
}

func snowTransportMu(p SnowTransportProfile) float64 {
	if p.TransverseLantern {
		return .3
	}
	if p.Shape == "vault" || p.Shape == "multi_vault" {
		if p.Span > 0 && p.Rise > p.Span/8 {
			return .3
		}
		return .4
	}
	if math.Abs(p.Angle) > 20 {
		return .3
	}
	return .4
}

func snowTransportDefault(p SnowRoofPart) SnowTransportGeometry {
	if p.Transport != nil {
		return *p.Transport
	}
	g := SnowTransportGeometry{}
	if p.Shape == "skylight" && p.SkylightWidth > 0 && p.SkylightWidth < p.Span {
		g.HasObstacle = true
		g.ObstacleDistance = (p.Span - p.SkylightWidth) / 2
		g.ObstacleHeight = p.LanternHeight
	}
	// Existing 2D roof profile is extruded along its width (phi=0).
	// A positive mono slope rises away from the wall (reverse slope).
	if p.Shape == "mono" {
		g.Beta = math.Abs(p.resolvedAngle())
		g.ReverseBeta = p.resolvedAngle() >= 0
	}
	return g
}
func snowTransportLength(p SnowRoofPart, g SnowTransportGeometry) float64 {
	l := p.Span
	if g.HasObstacle && !(g.EndDistance > 12 && g.EndStrip) {
		l = math.Min(l, math.Max(0, g.ObstacleDistance-2*g.ObstacleHeight))
	}
	return math.Max(0, l)
}

func snowTransportWeighted(p SnowRoofPart, g SnowTransportGeometry, l float64) (sum, m float64, mixed bool, err error) {
	span := p.Span
	if (p.Shape == "multi_vault" || p.Shape == "multi_gable") && p.Count > 1 {
		span /= float64(p.Count)
	}
	base := snowTransportMu(SnowTransportProfile{Shape: p.Shape, Span: span, Angle: p.resolvedAngle(), Rise: p.Rise, TransverseLantern: g.TransverseLantern})
	if len(g.Profiles) == 0 {
		return base * l, base, false, nil
	}
	if l == 0 {
		return 0, base, false, nil
	}
	remaining := l
	set := false
	for _, part := range g.Profiles {
		if !num(part.Length) || part.Length <= 0 || !num(part.Angle) || !num(part.Rise) || !num(part.Span) || (part.Shape == "vault" || part.Shape == "multi_vault") && part.Span <= 0 {
			return 0, 0, false, fmt.Errorf("Некорректная длина или геометрия участка снегопереноса")
		}
		length := math.Min(remaining, part.Length)
		if length <= 0 {
			break
		}
		if g.TransverseLantern {
			part.TransverseLantern = true
		}
		v := snowTransportMu(part)
		if !set {
			m = v
			set = true
		} else if v != m {
			mixed = true
		}
		sum += length * v
		remaining -= length
	}
	if remaining > 1e-8*math.Max(1, l) {
		return 0, 0, false, fmt.Errorf("Профили покрытия не охватывают длину снегопереноса")
	}
	return
}

func snowB8Numbers(h, sg, l1, l2, contrib1, contrib2, m1, m2 float64, parapet, canopy bool) snowB8Result {
	v := snowB8Result{h: h, h5: math.Min(h, 8), l1: l1, l2: l2, m1: m1, m2: m2, contrib1: contrib1, contrib2: contrib2}
	if h < sg/2 {
		return v
	}
	v.applicable = true
	ref := 2 * h / sg
	v.raw = 1 + (contrib1+contrib2)/v.h5
	if v.raw <= ref {
		v.b = math.Min(2*h, 16)
	} else {
		// With h >= S0/2 and positive m2 this denominator is strictly positive.
		den := ref - 1 + 2*m2
		v.b = math.Min(2*h*(v.raw-1+2*m2)/den, math.Min(5*h, 16))
	}
	v.capMu = 4 + 2*math.Min(1, math.Max(0, (math.Max(l1, l2)-48)/24))
	if canopy {
		v.capMu = 6
	}
	v.peak = math.Min(v.raw, math.Min(ref, v.capMu))
	switch {
	case v.b >= l2 || !parapet && v.raw <= ref:
		v.bg = 1 - 2*m2
	case parapet && v.raw <= ref:
		// SN-017: agreed physical lower bound only in this branch.
		if l2 == h {
			v.bg = math.NaN()
		} else {
			v.bg = 1 - m2*l2/(l2-h)
			if num(v.bg) {
				v.bg = math.Max(0, v.bg)
			}
		}
	default:
		v.bg = math.Max(.2, (l2-.5*v.peak*v.b)/(l2-.5*v.b))
	}
	return v
}

func snowB8Compute(s SnowCalc) (snowB8Result, error) {
	u, d := s.stepRoofs()
	if s.H < s.Ground/2 || s.StepGap > 1.5 {
		return snowB8Result{h: s.H, h5: math.Min(s.H, 8)}, nil
	}
	gu, gd := snowTransportDefault(u), snowTransportDefault(d)
	for _, g := range []SnowTransportGeometry{gu, gd} {
		for _, v := range []float64{g.ObstacleDistance, g.ObstacleHeight, g.EndDistance, g.SolidParapetHeight, g.Beta, g.Phi} {
			if !num(v) || v < 0 {
				return snowB8Result{}, fmt.Errorf("Некорректная геометрия снегопереноса Б.8")
			}
		}
	}
	a := d.Width
	if a <= 0 {
		a = s.Width
	}
	l1, l2 := snowTransportLength(u, gu), snowTransportLength(d, gd)
	if !gd.Parapet && gd.SolidParapetHeight == 0 {
		l2 = math.Min(l2, 3*a)
	}
	sum1, m1, _, err := snowTransportWeighted(u, gu, l1)
	if err != nil {
		return snowB8Result{}, err
	}
	sum2, m2, mixed, err := snowTransportWeighted(d, gd, l2)
	if err != nil {
		return snowB8Result{}, err
	}
	if s.Shape == "wall" || gu.SolidParapetHeight > math.Max(.5*s.Ground, 1.2) {
		sum1, m1 = 0, 0
		if s.Shape == "wall" {
			l1 = 0
		}
	}
	if a < 21 {
		k2 := 1 - gd.Beta/35
		if gd.ReverseBeta {
			k2 = 1
		}
		m2 = math.Max(.1, .5*math.Sqrt(a/21)*k2*math.Max(.3, 1-gd.Phi/30))
		sum2 = m2 * l2
	} else if mixed {
		return snowB8Result{}, fmt.Errorf("Для разнопрофильного нижнего покрытия требуется согласование скалярного m₂ в формулах Б.6 и е) (Н-06)")
	}
	v := snowB8Numbers(s.H, s.Ground, l1, l2, sum1, sum2, m1, m2, gd.Parapet || gd.SolidParapetHeight > 0, s.LowerCanopy)
	if !num(v.bg) {
		return v, fmt.Errorf("Неопределённый фон μ₁ по Б.8е (проверьте знаменатель l′₂−h)")
	}
	if !num(v.b) || v.b <= 0 || v.bg < 0 || !num(v.peak) || v.peak < 0 {
		return v, fmt.Errorf("Некорректный результат формул Б.8")
	}
	return v, nil
}

func snowB8DriftProfile(length, gap float64, v snowB8Result) []SnowInterval {
	if !v.applicable || gap > 1.5 || gap >= v.b {
		return nil
	}
	end := math.Min(length, v.b-gap)
	if end <= 0 {
		return nil
	}
	f := func(t float64) float64 { return v.peak + (v.bg-v.peak)*(gap+t)/v.b }
	parts := []SnowInterval{snowLinearInterval(0, end, f(0), f(end))}
	if end < length {
		parts = append(parts, snowMuInterval(end, length, v.bg))
	}
	return parts
}
