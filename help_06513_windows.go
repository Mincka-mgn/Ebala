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
			return "Snow/index.html", "paired"
		}
		switch shape {
		case "flat", "mono":
			return "Snow/index.html", "flat"
		case "gable", "vault", "skylight", "cone", "dome", "parapet", "multi_gable", "multi_vault", "shed":
			return "Snow/index.html", strings.ReplaceAll(shape, "_", "-")
		}
		return "Snow/index.html", "snow"
	case "site", "seismic", "seismic_help":
		return "Modules/index.html", "site"
	case "wind":
		return "Modules/index.html", "wind"
	case "ice", "ice_extra":
		return "Modules/index.html", "ice"
	case "weight":
		return "Modules/index.html", "weight"
	case "temporary", "temp_sp20", "temp_sp35":
		return "Modules/index.html", "temporary"
	case "temp_cranes", "temp_crane_pick":
		return "Modules/index.html", "cranes"
	case "temp_crane_place":
		return "Modules/index.html", "placement"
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
		message("Что это\nТип местности показывает, насколько открыто здание ветру.\n\nКак выбрать\nА — открытые побережья, степи, поля и другие открытые пространства с редкими препятствиями.\nВ — обычная застройка, леса и территории с регулярными препятствиями выше 10 м. Для многих объектов это наиболее распространённый вариант.\nС — плотная городская застройка зданиями выше 25 м.\n\nКак влияет на расчёт\nДля ветра при прочих равных тип А обычно даёт наибольшее давление. Для снега в местности С не применяется снижение за счёт сноса, если оно могло бы применяться.\n\nЕсли сомневаетесь\nСравните обоснованно возможные типы местности и для предварительной проверки примите более неблагоприятный результат. Для снега можно не учитывать снижение от сноса. Уточните фактические препятствия и протяжённость местности с наветренной стороны.\n\nОснование: СП 20.13330.2016, п. 11.1.6, пп. 10.5–10.9. Для снегопереноса оцените каждое направление отдельно. Если местность А простирается менее чем на 300 м от объекта, а далее находятся препятствия, характерные для местности В (здания, сооружения, лес), данное направление относят к В (примечание 2 к табл. 10.2).", false)
	case helpSnowExposureID:
		message("Что это\nНа открытой кровле ветер может сдувать часть снега. Защищённая кровля не получает такого снижения.\n\nКак выбрать\nПоставьте галочку при защите от прямого ветра: соседним более высоким зданием на расстоянии менее 10Δh (Δh — разность высот); сплошными элементами, возвышающимися над покрытием с двух и более сторон; более высоким лесным массивом; либо при расположении покрытия ниже окружающей местности. Оцените каждое направление снегопереноса. Для местности С ce=1 независимо от флажка. Снимите галочку только при подтверждённой открытости.\n\nКак влияет на расчёт\nПри снятой галочке программа проверяет остальные условия, при которых СП разрешает уменьшить снеговую нагрузку за счёт сноса. Снижение не гарантировано.\n\nЕсли сомневаетесь\nПоставьте галочку: программа не будет уменьшать нагрузку за счёт сноса. Уточните окружение здания для окончательного расчёта.\n\nОснование: СП 20.13330.2016, пп. 10.5–10.9.", false)
	case helpIceDragID:
		message("Что это\nАэродинамический коэффициент cₓ учитывает сопротивление элемента ветру при гололёде. При прочих равных большее значение даёт большую нагрузку.\n\nКак выбрать\nДля проводов и тросов принимается 1,2. Для труб, стоек и других элементов уточните форму и условия обтекания; задайте соответствующее значение вручную.\n\nЕсли сомневаетесь\nНе переносите значение для провода на любую конструкцию. Сравните подходящие нормативные варианты и примите неблагоприятный либо уточните геометрию.\n\nОснование: СП 20.13330.2016, приложение В, п. В.1.12.", false)
	default:
		return false
	}
	return true
}
