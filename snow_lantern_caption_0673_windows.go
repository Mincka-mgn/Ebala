//go:build windows

package main

import "unsafe"

// Update only the symbol labels; retain the rise/angle selection and value.
func snowLanternModeCaption0673(id int, suffix string) {
	if controls[id] == 0 {
		return
	}
	want := "fф" + suffix + ", м"
	if int32(send(id, CB_FINDSTRINGEXACT, ^uintptr(0), uintptr(unsafe.Pointer(ptr(want))))) >= 0 {
		return
	}
	old := snowSel(id)
	send(id, CB_RESETCONTENT, 0, 0)
	for _, t := range []string{want, "αф" + suffix + ", °"} {
		pSend.Call(controls[id], CB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(t))))
	}
	if old < 0 {
		old = 0
	}
	snowSetSel(id, old)
}
