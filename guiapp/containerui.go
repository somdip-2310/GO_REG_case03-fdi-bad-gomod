package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

type exampleuibasedoncontainerui struct {
	*containerui // = .c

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

var _ fyne.CanvasObject = &containerui{}
var _ fyne.WidgetRenderer = &containerui{}

type containerui struct {
	c    *fyne.Container
	name string
}

// //////////////
// implment fyne.CanvasObject interface
func (me *containerui) Hide() {
	me.c.Hide()
}
func (me *containerui) Show() {
	log.Println(me.name, "containerui shooooowwwww")
	me.c.Show()
}

// this method called very much
func (me *containerui) Visible() bool {
	// log.Println(me.name, "Visible")
	return me.c.Visible()
}
func (me *containerui) Refresh() {
	log.Println(me.name, "containerui refreshhhh")
	me.c.Refresh()
}
func (me *containerui) Size() fyne.Size {
	// because me.c.MinSize() == (0,0)

	return me.c.Size()
}
func (me *containerui) MinSize() fyne.Size {
	return me.c.MinSize()
}
func (me *containerui) Resize(sz fyne.Size) {
	me.c.Resize(sz)
}
func (me *containerui) Move(pos fyne.Position) {
	me.c.Move(pos)
}
func (me *containerui) Position() fyne.Position {
	return me.c.Position()
}

// whatttt
// will call
func (l *containerui) CreateRenderer() fyne.WidgetRenderer {
	log.Println(l.name, "containerui render???")
	return l
	// 	l.provider = NewRichTextWithText(l.Text)
	// 	l.ExtendBaseWidget(l)
	// 	l.syncSegments()

	// 	return l.provider.CreateRenderer()
}

// implment fyne.WidgetRenderer interface
func (me *containerui) Destroy() {
	// todo
	log.Println(me.name, "todo containerui.Layout")
}

// Layout is a hook that is called if the widget needs to be laid out.
// This should never call Refresh.
func (me *containerui) Layout(sz fyne.Size) {
	// me.c.Layout.Layout()
	// 这个方法调用还比较多的，日志刷屏
	// log.Println("todo chatitem.Layout")
}

// MinSize returns the minimum size of the widget that is rendered by this renderer.
func (me *containerui) MinSizezzz() fyne.Size {
	return me.c.MinSize()
}

// Objects returns all objects that should be drawn.
func (me *containerui) Objects() []fyne.CanvasObject {
	return me.c.Objects
}

// Refresh is a hook that is called if the widget has updated and needs to be redrawn.
// This might trigger a Layout.
func (me *containerui) Refreshzzz() {
}
