//go:build windows && !ebala_dev

package main

const devTestEnabled = false

func devTestButton(id, x, y, w, h int)   {}
func devTestRefreshAll()                 {}
func devTestRefreshLabel(id int)         {}
func devTestMove(id, x, y, w, h int)     {}
func devTestNotify(id, code int) bool    { return false }
func devTestMeasure(wp, lp uintptr) bool { return false }
func devTestDraw(wp, lp uintptr) bool    { return false }
func devTestAction(id int) bool          { return false }
