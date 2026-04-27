package main

import (
	"fmt"
	"log"
	mrand "math/rand"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/kitech/gopp"
)

// Depcreated: test code
func maintest1() {

	// see theme.initFonts
	// show utf8 chars
	os.Setenv("FYNE_FONT", ufont)

	a := app.NewWithID("io.fyne.demo2")
	log.Println("Using font", theme.TextFont().Name(), "in fyne", a.Metadata())
	a.SetIcon(theme.FyneLogo())

	acc := loadlastaccountenv()
	gopp.NilPrint(acc, "no active account")

	w := a.NewWindow("Fyne Demo2")
	topWindow = w

	w.SetMaster()

	uico := widget.NewLabel("UICO")
	uname := widget.NewLabel("UNAME")
	uonline := widget.NewLabel("在线")
	unameonlinevbox := container.NewVBox(uname, uonline)
	usebox := widget.NewEntry()
	usebox.SetText("看不到")
	usebtn := widget.NewButton("搜索", func() {
		log.Println("search...")
	})
	// uoptions := widget.NewLabel("UOPTS")
	uoptions := widget.NewButton("UOPTS", func() {
		log.Println("options...")
	})
	topbar := container.NewHBox(uico, unameonlinevbox, usebox, usebtn, uoptions)

	msgbtn := widget.NewButton("消息", func() {})
	msgbtn2 := widget.NewButton("消息2", func() {})
	msgbtn3 := widget.NewButton("消息3", func() {})
	btmbar := container.NewHBox(msgbtn, msgbtn2, msgbtn3)

	// content := container.NewMax()
	content := container.NewStack()

	datalist := binding.NewStringList()
	datalist.Append(fmt.Sprintf("vvvvvvvvvvv%d", mrand.Int()))
	datalist.Append(fmt.Sprintf("xxxxxxxxxxx%d", mrand.Int()))
	// 果然9999条都不卡
	// gendata 9999 1.814336538s
	// binding.StringList.Append()特别慢
	btime := time.Now()
	for i := 0; i < 999; i++ {
		datalist.Append(fmt.Sprintf("xxxxxxxxxxx%d", i))
		// fmt.Sprintf("xxxxxxxxxxx%d", i)
	}
	log.Println("gendata", 9999, time.Since(btime))

	uilist := widget.NewListWithData(datalist, func() fyne.CanvasObject {
		// log.Println("wtf...")
		ci := newchatitem()
		return ci.c
		// return widget.NewLabel("xoiejfaef") // works
		// lab := widget.NewLabel("jowieafewf")
		// return container.NewVBox(lab) // works
	}, func(di binding.DataItem, co fyne.CanvasObject) {
		messagex := di.(binding.String)
		message, err := messagex.Get()
		gopp.ErrPrint(err, messagex)
		// log.Println(message, reflect.TypeOf(di), reflect.ValueOf(di), co)

		ci := co.(*fyne.Container)
		_ = ci
		ci2 := chatitemby(ci)
		ci2.setbody(message)
	})
	content.Add(container.NewVScroll(uilist))

	tutorial := container.NewBorder(
		container.NewVBox(topbar, widget.NewSeparator()), btmbar, nil, nil, content)

	w.SetContent(tutorial)
	// w.SetContent(container.NewVScroll(tutorial))

	w.Resize(fyne.NewSize(640, 460))
	w.ShowAndRun()
}

// Depcreated: objtree changed
func chatitemby(c *fyne.Container) *chatitem {
	ci := &chatitem{}
	ci.c = c

	return ci
}

// Depcreated: objtree changed
// 越来越复杂了，不容易反解结构了
func messageitemby(c *fyne.Container) *messageitem {
	mi := &messageitem{}

	return mi
}
