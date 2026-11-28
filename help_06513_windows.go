//go:build windows

package main

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unsafe"
)

const helpBookID = 15850
const helpMainID = 15851
const helpSnowTerrainID = 15852
const helpSnowExposureID = 15853
const helpIceTerrainID = 15854
const helpIceDragID = 15855

var helpBooks []uintptr

func helpNavigation() {
	switch buildingPage {
	case "site", "seismic", "seismic_help", "weight", "snow", "wind", "ice", "ice_extra", "temp_sp20", "temp_sp35", "temp_cranes", "temp_crane_place", "temp_crane_pick":
		// BS_OWNERDRAW, with an accessible window title; draw a small open book.
		h := create("BUTTON", "Справка (F1)", WS_CHILD|WS_VISIBLE|0x0000000B, 1060, 18, 48, 37, helpBookID)
		helpBooks = append(helpBooks, h)
	}
}
func helpResize() {
	var r tempRect
	tempGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if r.Right < 850 {
		return
	}
	for _, h := range helpBooks {
		tempMoveHandle(h, int(r.Right)-64, 18, 48, 37)
	}
}
func helpDraw(wp, lp uintptr) bool {
	if wp != helpBookID || lp == 0 {
		return false
	}
	d := (*drawItemStruct)(unsafe.Pointer(lp))
	r := d.ItemRect
	state := uintptr(0x10)
	if d.ItemState&0x1 != 0 {
		state |= 0x200
	}
	u32.NewProc("DrawFrameControl").Call(d.HDC, uintptr(unsafe.Pointer(&r)), 4, state)
	cx, cy := (r.Left+r.Right)/2, (r.Top+r.Bottom)/2
	if d.ItemState&1 != 0 {
		cx++
		cy++
	}
	color, _, _ := u32.NewProc("GetSysColor").Call(18)
	pen, _, _ := g32.NewProc("CreatePen").Call(0, 1, color)
	if pen != 0 {
		old, _, _ := g32.NewProc("SelectObject").Call(d.HDC, pen)
		line := func(p ...[2]int32) {
			g32.NewProc("MoveToEx").Call(d.HDC, uintptr(cx+p[0][0]), uintptr(cy+p[0][1]), 0)
			for _, v := range p[1:] {
				g32.NewProc("LineTo").Call(d.HDC, uintptr(cx+v[0]), uintptr(cy+v[1]))
			}
		}
		line([2]int32{0, -8}, [2]int32{-5, -11}, [2]int32{-13, -11}, [2]int32{-13, 8}, [2]int32{-5, 8}, [2]int32{0, 11}, [2]int32{5, 8}, [2]int32{13, 8}, [2]int32{13, -11}, [2]int32{5, -11}, [2]int32{0, -8}, [2]int32{0, 11})
		line([2]int32{-10, -5}, [2]int32{-5, -5}, [2]int32{-2, -3})
		line([2]int32{2, -3}, [2]int32{5, -5}, [2]int32{10, -5})
		line([2]int32{-10, 0}, [2]int32{-5, 0}, [2]int32{-2, 2})
		line([2]int32{2, 2}, [2]int32{5, 0}, [2]int32{10, 0})
		g32.NewProc("SelectObject").Call(d.HDC, old)
		g32.NewProc("DeleteObject").Call(pen)
	}
	if d.ItemState&0x10 != 0 {
		r.Left += 3
		r.Right -= 3
		r.Top += 3
		r.Bottom -= 3
		u32.NewProc("DrawFocusRect").Call(d.HDC, uintptr(unsafe.Pointer(&r)))
	}
	return true
}
func helpTarget(page, shape string, paired bool) (string, string) {
	switch page {
	case "snow":
		if paired {
			return "Tests/index.html", "paired"
		}
		switch shape {
		case "parapet":
			return "Tests/index.html", "parapet"
		case "vault":
			return "Tests/index.html", "vault"
		case "flat", "mono", "gable", "skylight", "cone", "dome", "multi_gable", "multi_vault", "shed":
			return "Tests/index.html", "labels-" + strings.ReplaceAll(shape, "_", "-")
		}
		return "Tests/index.html", "snow"
	case "wind":
		return "Tests/index.html", "wind"
	case "ice", "ice_extra":
		return "Tests/index.html", "ice"
	case "weight":
		return "Tests/index.html", "weight"
	case "temp_cranes", "temp_crane_pick":
		return "Tests/index.html", "cranes"
	case "temp_crane_place":
		return "Tests/index.html", "placement"
	}
	return "index.html", ""
}
func helpLocation(page string) (string, string) {
	shape := ""
	paired := false
	if page == "snow" {
		shape = snowDraft.Shape
		if i := snowSel(snowShape); i >= 0 && i < len(snowKindKeys) {
			shape = snowKindKeys[i]
		}
		if i := snowSel(snowRoofLShape); i > 0 && i < 6 {
			switch shape {
			case "flat", "mono", "gable", "vault", "skylight":
				paired = true
			}
		}
	}
	return helpTarget(page, shape, paired)
}
func helpOpen(page string) {
	rel, fragment := helpLocation(page)
	root := filepath.Join(storageRoot(), "Help")
	path := filepath.Join(root, filepath.FromSlash(rel))
	if _, err := os.Stat(path); err != nil {
		path = filepath.Join(root, "index.html")
		fragment = ""
		if _, err := os.Stat(path); err != nil {
			message("Не найдена локальная справка: "+path+". Проверьте комплект поставки.", true)
			return
		}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		message(err.Error(), true)
		return
	}
	// Use a file URI when a fragment is required, with percent-escaped path.
	if fragment == "" {
		aboutOpenURL(abs)
		return
	}
	p := filepath.ToSlash(abs)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	u := url.URL{Scheme: "file", Path: p, Fragment: fragment}
	aboutOpenURL(u.String())
}
func helpAction(id int) bool {
	switch id {
	case helpMainID:
		helpOpen("about")
	case helpBookID:
		helpOpen(activePage)
	case helpSnowTerrainID, helpIceTerrainID:
		message("Тип местности по п. 11.1.6 СП 20.13330.2016. A — открытые территории; B — города, леса и другие территории с препятствиями выше 10 м; C — плотная городская застройка зданиями выше 25 м. Тип местности выбирается для рассматриваемого направления ветра и условий объекта.", false)
	case helpSnowExposureID:
		message("Коэффициент сноса снега ce зависит от условий покрытия и сноса снега. Признак защиты от прямого ветра влияет на применимость снижения. Проверяйте условия п. 10.5–10.9 СП 20 и обоснование в полном отчёте. Коэффициент ct учитывает тепловой режим; применение снижения требует выполнения нормативных условий.", false)
	case helpIceDragID:
		message("Аэродинамический коэффициент cx задаётся для рассматриваемой формы элемента по приложению В СП 20. Для проводов и тросов п. В.1.12 устанавливает 1,2. Для остальных элементов значение по умолчанию не заменяет инженерное обоснование; при необходимости задайте его вручную.", false)
	default:
		return false
	}
	return true
}
