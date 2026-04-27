package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

var _ fyne.CanvasObject = &settingsui{}
var _ fyne.WidgetRenderer = &settingsui{}

type settingsui struct {
	*containerui

	c *fyne.Container

	hostlbl *widget.Label
	hostlst *widget.SelectEntry

	userlbl  *widget.Label
	passlbl  *widget.Label
	useript  *widget.Entry
	passipt  *widget.Entry
	acctklbl *widget.Label
	acctkipt *widget.Entry

	loginbtn *widget.Button
}

func newsettingsui() *settingsui {
	ui := &settingsui{}

	ui.userlbl = widget.NewLabel("user")

	ui.c = container.NewVBox(ui.userlbl)
	ui.containerui = &containerui{c: ui.c, name: "settingsui"}

	return ui
}

// // //////////////
// // implment fyne.CanvasObject interface
// func (me *settingsui) Hide() {
// 	me.c.Hide()
// }
// func (me *settingsui) Show() {
// 	log.Println("shooooowwwww")
// 	me.c.Show()
// }

// // this method called very much
// func (me *settingsui) Visible() bool {
// 	// log.Println("Visible")
// 	return me.c.Visible()
// }
// func (me *settingsui) Refresh() {
// 	log.Println("refreshhhh")
// 	me.c.Refresh()
// }
// func (me *settingsui) Size() fyne.Size {
// 	// because me.c.MinSize() == (0,0)

// 	return me.c.Size()
// }
// func (me *settingsui) MinSize() fyne.Size {
// 	return me.c.MinSize()
// }
// func (me *settingsui) Resize(sz fyne.Size) {
// 	me.c.Resize(sz)
// }
// func (me *settingsui) Move(pos fyne.Position) {
// 	me.c.Move(pos)
// }
// func (me *settingsui) Position() fyne.Position {
// 	return me.c.Position()
// }

// // whatttt
// // will call
// func (l *settingsui) CreateRenderer() fyne.WidgetRenderer {
// 	log.Println("chatitem render???")
// 	return l
// 	// 	l.provider = NewRichTextWithText(l.Text)
// 	// 	l.ExtendBaseWidget(l)
// 	// 	l.syncSegments()

// 	// 	return l.provider.CreateRenderer()
// }

// // implment fyne.WidgetRenderer interface
// func (me *settingsui) Destroy() {
// 	// todo
// 	log.Println("todo chatitem.Layout")
// }

// // Layout is a hook that is called if the widget needs to be laid out.
// // This should never call Refresh.
// func (me *settingsui) Layout(sz fyne.Size) {
// 	// me.c.Layout.Layout()
// 	// 这个方法调用还比较多的，日志刷屏
// 	// log.Println("todo chatitem.Layout")
// }

// // MinSize returns the minimum size of the widget that is rendered by this renderer.
// func (me *settingsui) MinSizezzz() fyne.Size {
// 	return me.c.MinSize()
// }

// // Objects returns all objects that should be drawn.
// func (me *settingsui) Objects() []fyne.CanvasObject {
// 	return me.c.Objects
// }

// // Refresh is a hook that is called if the widget has updated and needs to be redrawn.
// // This might trigger a Layout.
// func (me *settingsui) Refreshzzz() {
// }
