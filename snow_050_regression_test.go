package main

func snow050Sample() SnowCalc {
	s := sample049()
	s.Ground = 4
	s.Gamma = 1.4
	s.H = 6
	s.Angle = 18
	return s
}
