//go:build windows && ebala_dev

package main

import (
	"syscall"
	"unsafe"
)

const devTestComboOffset = 10
const devTestFieldWidth = 150

var devTestListKey = map[int]string{}
var devTestListTitles = map[int][]string{}

func devTestComboID(id int) int       { return id + devTestComboOffset }
func devTestButtonID(id int) bool     { return id >= devSnowTest && id <= devPlacementTest }
func devTestComboControl(id int) bool { return devTestButtonID(id - devTestComboOffset) }
func devTestCreate(id, x, y, w, h int) {
	if id == devTemp20Test || id == devTemp35Test {
		return
	}
	if id == devPlacementTest {
		button(id, "Вставить тест", x, y+8, devTestFieldWidth, 36)
		return
	}
	button(id, "Вставить тест", x, y, devTestFieldWidth, 24)
	cid := devTestComboID(id)
	if id == devCraneTest {
		combo(cid, []string{"1 кран", "2 крана", "3 крана"}, x, y+26, devTestFieldWidth)
		send(cid, 0x14E, 0, 0)
		return
	}
	create("COMBOBOX", "", WS_CHILD|WS_VISIBLE|WS_VSCROLL|0x00010000|CBS_DROPDOWNLIST|0x10|0x200, x, y+26, devTestFieldWidth, 320, cid)
	send(cid, 0x153, ^uintptr(0), 22) // CB_SETITEMHEIGHT, selection field
	send(cid, 0x153, 0, 25)           // list item
	send(cid, 0x160, 680, 0)          // CB_SETDROPPEDWIDTH
	send(cid, 0x143, 0, uintptr(unsafe.Pointer(ptr("Тест 1"))))
	send(cid, 0x14E, 0, 0)
}
func devTestMove(id, x, y, w, h int) {
	if id == devPlacementTest {
		tempMoveHandle(controls[id], x, y+8, devTestFieldWidth, 36)
		return
	}
	tempMoveHandle(controls[id], x, y, devTestFieldWidth, 24)
	tempMoveHandle(controls[devTestComboID(id)], x, y+26, devTestFieldWidth, 320)
}
func devTestRefreshCombo(id int) {
	if id == devCraneTest || id == devPlacementTest || id == devTemp20Test || id == devTemp35Test {
		return
	}
	cid := devTestComboID(id)
	if controls[cid] == 0 {
		return
	}
	key, count := devTestKey(id)
	if key == "" {
		return
	}
	if send(cid, 0x157, 0, 0) != 0 {
		return
	} // open list must not be rebuilt
	if devTestListKey[id] != key {
		devTestListKey[id] = key
		titles := devTestTitles(key, count)
		devTestListTitles[id] = titles
		send(cid, 0x14B, 0, 0)
		for _, title := range titles {
			send(cid, 0x143, 0, uintptr(unsafe.Pointer(ptr(title))))
		}
	}
	send(cid, 0x14E, uintptr(devSequence.nextChoice(key, count)-1), 0)
	u32.NewProc("InvalidateRect").Call(controls[cid], 0, 1)
}
func devTestNotify(id, code int) bool {
	if !devTestComboControl(id) {
		return false
	}
	bid := id - devTestComboOffset
	if bid == devCraneTest {
		return true
	}
	key, count := devTestKey(bid)
	if key != "" && (code == 1 || code == 9 || code == 8) {
		if devTestListKey[bid] == key {
			idx := int32(send(id, 0x147, 0, 0))
			if idx >= 0 {
				devSequence.choose(key, int(idx)+1, count)
			}
		}
	}
	return true
}
func devTestMeasure(wp, lp uintptr) bool {
	if !devTestComboControl(int(wp)) || lp == 0 {
		return false
	}
	m := (*measureItemStruct)(unsafe.Pointer(lp))
	m.ItemHeight = 25
	return true
}
func devTestDraw(wp, lp uintptr) bool {
	if !devTestComboControl(int(wp)) || lp == 0 {
		return false
	}
	d := (*drawItemStruct)(unsafe.Pointer(lp))
	bid := int(wp) - devTestComboOffset
	titles := devTestListTitles[bid]
	idx := int(d.ItemID)
	caption := ""
	if idx >= 0 && idx < len(titles) {
		caption = titles[idx]
		if d.ItemState&0x1000 != 0 {
			caption = devTestShort(idx+1, len(titles)-1)
		}
	} else if len(titles) == 0 && idx == 0 {
		caption = "Тест 1"
	}
	bg, fg := uintptr(5), uintptr(8)
	if d.ItemState&1 != 0 {
		bg, fg = 13, 14
	}
	brush, _, _ := u32.NewProc("GetSysColorBrush").Call(bg)
	u32.NewProc("FillRect").Call(d.HDC, uintptr(unsafe.Pointer(&d.ItemRect)), brush)
	col, _, _ := u32.NewProc("GetSysColor").Call(fg)
	pSetTextColor.Call(d.HDC, col)
	g32.NewProc("SetBkMode").Call(d.HDC, 1)
	r := d.ItemRect
	r.Left += 4
	r.Right -= 3
	u := syscall.StringToUTF16(caption)
	u32.NewProc("DrawTextW").Call(d.HDC, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&r)), 0x8824)
	if d.ItemState&0x10 != 0 {
		u32.NewProc("DrawFocusRect").Call(d.HDC, uintptr(unsafe.Pointer(&d.ItemRect)))
	}
	return true
}
