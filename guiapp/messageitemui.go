package main

import (
	"log"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/envsh/fedind/backend"
	"github.com/kitech/gopp"

	"image/color"
)

type CustomObject struct {
	widget.BaseWidget
	Icon fyne.Resource

	r *customObjectRenderer
}

func NewCustomObject(icon fyne.Resource) *CustomObject {
	icon = theme.AccountIcon()
	obj := &CustomObject{
		Icon: icon,
	}
	obj.ExtendBaseWidget(obj)
	return obj
}

func (c *CustomObject) Set(hki *hookinfost) {
	c.r.Set(hki)
}
func (c *CustomObject) Get() *hookinfost {
	return c.r.hki
}

func (c *CustomObject) CreateRenderer() fyne.WidgetRenderer {
	if c.r != nil {
		// log.Println("r not nil", c.Text)
	}
	r := &customObjectRenderer{
		icon:   c.Icon,
		canvas: c,
	}
	r.CreateObjects()

	c.r = r
	return r
}

type customObjectRenderer struct {
	icon    fyne.Resource
	canvas  *CustomObject
	usrlb   *canvas.Text
	chanlb  *canvas.Text
	msgtmlb *canvas.Text
	textObj *canvas.Text
	evtidlb *canvas.Text
	iconObj fyne.CanvasObject

	hki    *hookinfost
	szhint fyne.Size
}

// 自己画太麻烦报，还要计算折行
func calcTextLines(txt string, cvtxt *canvas.Text, szhint fyne.Size) (lines []string) {
	log.Println("myfreesize", szhint)
	fontheight := cvtxt.TextSize
	log.Println("fonth", fontheight, "charperline", szhint.Width/fontheight, "linecnt", len(txt)/(int(szhint.Width)/int(fontheight)))

	lenperline := int(szhint.Width) / int(fontheight)
	linecnt := len(txt) / (int(szhint.Width) / int(fontheight))
	var tmplen = 0

	for i := 0; i < linecnt; i++ {
		s := backend.SubstrUTF(txt[tmplen:], lenperline)
		lines = append(lines, s)
		tmplen += len(s)
	}

	log.Println(lenperline, linecnt, lines)

	return
}

func (r *customObjectRenderer) Layout(size fyne.Size) {
	r.szhint = size

	r.textObj.Resize(r.textObj.MinSize())
	// r.iconObj.Resize(r.iconObj.MinSize()) // 这一行导致图标看不到了,1x1

	txtheight := r.usrlb.MinSize().Height

	// r.textObj.Move(fyne.NewPos(0+32, (size.Height-r.textObj.MinSize().Height)/2+32))
	r.textObj.Move(fyne.NewPos(0+48, txtheight+6))
	r.iconObj.Move(fyne.NewPos(0, 0))
	// r.iconObj.Move(fyne.NewPos(size.Width-r.iconObj.MinSize().Width, (size.Height-r.iconObj.MinSize().Height)/2))

	r.usrlb.Move(fyne.NewPos(48, 0))
	r.chanlb.Move(fyne.NewPos(286, 0))
	r.msgtmlb.Move(fyne.NewPos(366, 0)) // todo aglin right
	r.evtidlb.Move(fyne.NewPos(0+48, txtheight*2+12))

	// log.Println(r.iconObj.MinSize())
}

func (r *customObjectRenderer) MinSize() fyne.Size {
	if r.textObj == nil {
		return fyne.NewSize(3, 3)
	}
	textSize := r.textObj.MinSize()
	iconSize := r.iconObj.MinSize()

	return fyne.NewSize(textSize.Width+iconSize.Width, textSize.Height*3+18)
}

func (r *customObjectRenderer) Refresh() {
	canvas.Refresh(r.canvas)
}

func (r *customObjectRenderer) BackgroundColor() color.Color {
	return color.Transparent
}

func (r *customObjectRenderer) Destroy() {
}

func (r *customObjectRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.textObj, r.iconObj, r.usrlb, r.chanlb, r.msgtmlb, r.evtidlb}
}

func (r *customObjectRenderer) MinSizeHint() fyne.Size {
	return r.MinSize()
}

func (r *customObjectRenderer) CreateObjects() {
	// r.textObj = canvas.NewText(r.text, color.Black)
	// log.Println("hki=", r.hki != nil)
	if r.hki == nil {
		// return
	}
	r.textObj = canvas.NewText("", color.White)
	r.iconObj = canvas.NewImageFromResource(r.icon)
	r.iconObj.Resize(fyne.NewSize(48, 48))

	// log.Println(r.iconObj.MinSize(), theme.BrokenImageIcon().Name(), len(theme.BrokenImageIcon().Content()))

	r.usrlb = canvas.NewText("", color.White)
	r.chanlb = canvas.NewText("", color.White)
	r.msgtmlb = canvas.NewText("", color.White)
	r.evtidlb = canvas.NewText("", color.White)

	r.usrlb.TextSize -= 5

	r.chanlb.TextSize -= 5

	r.msgtmlb.TextSize -= 5
	r.msgtmlb.TextStyle.Bold = false
	r.msgtmlb.TextStyle.Italic = true

	r.evtidlb.TextSize -= 5
	r.evtidlb.TextStyle.Bold = false

}

func (r *customObjectRenderer) Set(hki *hookinfost) {
	r.hki = hki
	r.textObj.Text = hki.Content
	r.usrlb.Text = hki.Userident
	r.chanlb.Text = hki.Channame
	r.msgtmlb.Text = gopp.TimeToFmt1(time.UnixMilli(hki.Ctimems))[5:]
	r.evtidlb.Text = hki.Eventid
	// r.textObj = canvas.NewText(hki.content, color.White)
	// r.CreateObjects()

	calcTextLines(hki.Content, r.textObj, r.szhint)
	r.Refresh()
}

// func main11111() {
// 	myApp := app.New() //  fyne.NewApp()

// 	myWindow := myApp.NewWindow("Custom Object Example")
// 	myWindow.Resize(fyne.NewSize(400, 200))

// 	text := "Hello, Fyne!"
// 	icon := theme.InfoIcon()

// 	customObj := NewCustomObject(text, icon)
// 	customObj.Resize(fyne.NewSize(200, 50))

// 	myWindow.SetContent(container.NewVBox(
// 		customObj,
// 	))

// 	myWindow.ShowAndRun()
// }
