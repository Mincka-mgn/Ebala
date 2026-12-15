package main

func assemblyCheckPlan06519(n int) SnowCalc {
	s := defaultSnowCalc()
	s.Ground = 2
	s.RoofAssembly = &SnowRoofAssembly{}
	for i := 0; i < n; i++ {
		s.RoofAssembly.appendSpan(SnowAssemblySpan{Roof: SnowRoofPart{
			Shape: "skylight", Span: 18, Width: 40, RoofHeight: 8, SkylightWidth: 4,
			LanternHeight: 1.5, LanternRise: .4, WarmRoof: true,
			Angle: 10, SlopeMode: "angle",
		}}, SnowRoofJoin{})
	}
	return s
}
