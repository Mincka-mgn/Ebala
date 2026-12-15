package main

import (
	"fmt"
	"math"
	"testing"
)

func TestThreeMomentAuditVsBeamSolver023(t *testing.T) {
	for _, spans := range [][]float64{{12000}, {10000, 10000}, {7000, 12000, 9000}, {4500, 6500, 11500, 8000}, {6000, 7000, 9000, 12000, 4000, 5000}} {
		nodes := []float64{0}
		for _, L := range spans {
			nodes = append(nodes, nodes[len(nodes)-1]+L)
		}
		cases := []CranePlacementCase{}
		for i := 0; i < len(spans); i++ {
			cases = append(cases, CranePlacementCase{Name: fmt.Sprintf("М+ в середине пролёта %d", i+1), SectionMM: (nodes[i] + nodes[i+1]) / 2, Units: "кН·м"})
		}
		for i := 1; i <= len(nodes); i++ {
			if i > 1 {
				cases = append(cases, CranePlacementCase{Name: fmt.Sprintf("Q слева от опоры %d (+)", i), SectionMM: nodes[i-1], Units: "кН"})
			}
			if i <= len(spans) {
				cases = append(cases, CranePlacementCase{Name: fmt.Sprintf("Q справа от опоры %d (+)", i), SectionMM: nodes[i-1], Units: "кН"})
			}
		}
		xs := []float64{-1000, 0, 1, 1900, 3500, nodes[len(nodes)-1] / 3, nodes[len(nodes)-1] / 2, nodes[len(nodes)-1] - 10, nodes[len(nodes)-1], nodes[len(nodes)-1] + 1000}
		for _, x := range nodes {
			xs = append(xs, x)
		}
		for _, c := range cases {
			for _, x := range xs {
				aa, err := craneInfluenceUnitAudit(spans, c, x)
				if err != nil {
					t.Fatal(err)
				}
				eta, err := craneCaseInfluence(spans, c, x)
				if err != nil {
					t.Fatal(err)
				}
				if math.Abs(aa.Eta-eta) > 1e-7*math.Max(1, math.Abs(eta)) {
					t.Fatalf("spans %v case %s x %.2f audit %.10f core %.10f", spans, c.Name, x, aa.Eta, eta)
				}
			}
		}
	}
}
