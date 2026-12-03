//go:build windows

package main

import (
	"strconv"
	"strings"
)

var snowLongitudinalRefreshing bool

func snowRefreshLongitudinalFields() {
	if snowLongitudinalRefreshing {
		return
	}
	snowLongitudinalRefreshing = true
	defer func() { snowLongitudinalRefreshing = false }()
	shape := ""
	if i := snowSel(snowShape); i >= 0 && i < len(snowKindKeys) {
		shape = snowKindKeys[i]
	}
	update := func(step, width int, active bool) {
		if controls[step] == 0 || controls[width] == 0 {
			return
		}
		raw := get(step)
		locked := active && strings.TrimSpace(raw) != ""
		var v uintptr
		if locked {
			v = 1
		}
		send(width, 0x00CF, v, 0) // EM_SETREADONLY
		if !locked {
			return
		}
		steps, e := snowParseLongitudinalSteps(raw)
		value := ""
		if e == nil {
			if b, e := snowLongitudinalWidth(steps); e == nil {
				value = strings.ReplaceAll(strconv.FormatFloat(b, 'f', -1, 64), ".", ",")
			}
		}
		if get(width) != value {
			set(width, value)
		}
	}
	update(snowLongitudinal, snowWidth, snowUsesLongitudinalSteps(shape) || shape == "step")
	r := snowSel(snowRoofLShape)
	update(snowRightLongitudinal, snowUpper, (shape == "step" || shape == "flat" || shape == "mono" || shape == "gable" || shape == "vault" || shape == "skylight") && (r == 1 || r == 2))
	for i := 0; i < 3; i++ {
		j := snowSel(snowB9ID(i, 1))
		update(snowB9ID(i, 6), snowB9ID(i, 3), shape == "double_step" && (j == 0 || j == 3))
	}
}
