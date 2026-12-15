//go:build windows

package main

import (
	"fmt"
	"math"
	"strings"
)

func snowLanternRiseValue(width, value, mode int) (float64, error) {
	v, e := snowNumber(value)
	if e != nil || v < 0 || !num(v) {
		return 0, fmt.Errorf("подъём/уклон фонаря должен быть неотрицательным")
	}
	if snowSel(mode) != 1 {
		return v, nil
	}
	w, e := snowNumber(width)
	if e != nil || w <= 0 || v >= 90 {
		return 0, fmt.Errorf("для угла фонаря требуется положительная ширина и 0 ≤ αф < 90°")
	}
	return (w / 2) * math.Tan(v*math.Pi/180), nil
}

func snowChangeLanternMode(id int) {
	width, value := snowSkylightA, snowLanternRise
	if id == snowRightLanternMode {
		width, value = snowRightA, snowRightLanternRise
	}
	newMode := snowSel(id)
	if strings.TrimSpace(get(value)) == "" {
		return
	}
	v, e := snowNumber(value)
	w, we := snowNumber(width)
	if e != nil || we != nil || w <= 0 || v < 0 || (newMode == 0 && v >= 90) {
		snowSetSel(id, 1-newMode)
		message("Для пересчёта уклона фонаря укажите положительную ширину и допустимый подъём или угол.", true)
		return
	}
	if newMode == 1 {
		v = math.Atan2(v, w/2) * 180 / math.Pi
	} else {
		v = (w / 2) * math.Tan(v*math.Pi/180)
	}
	set(value, decimalInput(v, 3))
	if controls[snowSketch] != 0 {
		invalidateSnow.Call(controls[snowSketch], 0, 1)
	}
}
