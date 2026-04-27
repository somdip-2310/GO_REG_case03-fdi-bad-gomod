package main

import (
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type statusbar struct {
	*containerui

	lb2 *widget.Label
	lb3 *widget.Label
	lb4 *widget.Label
	lb5 *widget.Label
	lb6 *widget.Label
	lb7 *widget.Label
	lb8 *widget.Label
	lb9 *widget.Label

	progress1 *widget.ProgressBar
}

func newstatusbar() *statusbar {
	me := &statusbar{}
	me.initui()
	return me
}

func (me *statusbar) initui() {

	me.lb2 = widget.NewLabel("222")
	me.lb3 = widget.NewLabel("333")

	hb1 := container.NewHBox(me.lb2, me.lb3)

	me.lb4 = widget.NewLabel("444")
	me.lb5 = widget.NewLabel("555")

	bh2 := container.NewHBox(me.lb4, me.lb5)

	me.lb8 = widget.NewLabel("888")
	me.lb9 = widget.NewLabel("999")

	hb3 := container.NewHBox(me.lb8, me.lb9)

	c := container.NewBorder(nil, nil, hb1, hb3, bh2)

	me.containerui = &containerui{c: c, name: "statusbar"}
}
