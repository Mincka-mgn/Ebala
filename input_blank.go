package main

// Separate new UI input from computational fixtures and saved project data.
func snowBlankDraft() SnowCalc {
	return SnowCalc{Shape: "gable", Terrain: "В", SlopeMode: "angle", CE: 1, CT: 1, Gamma: 1.4, BetaStep: 15, Exposed: true, Units: "kpa"}
}
func iceBlankDraft() IceLoadCalc {
	return IceLoadCalc{Shape: "round", HighZone: "ordinary", Wind: IceWindInput{Terrain: "A"}}
}
func windBlankDraft(region string) WindInput {
	s := windDefaultInput(region)
	s.Region = region
	s.Height = 0
	s.Depth = 0
	s.Z = 0
	s.Rho = 0
	s.Chi = 0
	s.RoofRise = 0
	s.W0KPa = 0
	return s
}

const (
	devSnowTest      = 15801
	devWindTest      = 15802
	devIceTest       = 15803
	devWeightTest    = 15804
	devTemp20Test    = 15805
	devTemp35Test    = 15806
	devCraneTest     = 15807
	devPlacementTest = 15808
)
