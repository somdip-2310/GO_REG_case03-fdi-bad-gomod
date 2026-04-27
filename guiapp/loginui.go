package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

var _ fyne.CanvasObject = &loginui{}
var _ fyne.WidgetRenderer = &loginui{}

type loginui struct {
	*containerui

	acclst *widget.RadioGroup

	icolbl   *widget.Label
	nothlbl0 *widget.Label

	nothlbl  *widget.Label
	nothlbl2 *widget.Label

	hostlbl *widget.Label
	hostlst *widget.SelectEntry

	userlbl  *widget.Label
	passlbl  *widget.Label
	useript  *widget.Entry
	passipt  *widget.Entry
	acctklbl *widget.Label
	acctkipt *widget.Entry

	cancelbtn *widget.Button
	loginbtn  *widget.Button

	watermarklbl *widget.Label

	logincbfn func(acc *FediAccount)
}

var mtxhosts = []string{"matrix.org", "bolha.chat", "nope.chat", "mozilla.chat", "comm.cx"}

func newloginui() *loginui {
	me := &loginui{}

	me.nothlbl = widget.NewLabel(" ")
	me.nothlbl2 = widget.NewLabel(" Input account info ")
	me.hostlbl = widget.NewLabel("Host")
	me.hostlst = widget.NewSelectEntry(mtxhosts)
	me.userlbl = widget.NewLabel("User")
	me.passlbl = widget.NewLabel("Passwd")
	me.useript = widget.NewEntry()
	me.passipt = widget.NewEntry()
	me.acctklbl = widget.NewLabel("ACCTKN")
	me.acctkipt = widget.NewEntry()

	me.cancelbtn = widget.NewButton("&Cancel", func() {

	})
	me.loginbtn = widget.NewButton("&Login", func() {
		acc := &FediAccount{}
		acc.fedisite = me.hostlst.Text
		acc.username = me.useript.Text
		acc.password = me.passipt.Text
		acc.accesstoken = me.acctkipt.Text
		if me.logincbfn != nil {
			me.logincbfn(acc)
		}
	})

	me.acclst = widget.NewRadioGroup(mtxhosts, func(s string) {

	})

	me.icolbl = widget.NewLabel("ICOx")
	me.nothlbl0 = widget.NewLabel(" ")
	vbox := container.NewCenter(container.NewVBox(me.icolbl, me.nothlbl0, widget.NewLabel("Saved accounts:"), me.acclst))

	me.watermarklbl = widget.NewLabel("wmmmmmmm")
	btmbox := container.NewCenter(container.NewVBox(widget.NewLabel(" "), me.watermarklbl, widget.NewLabel(" ")))

	// todo table widget, which we have not yet created.
	// widget.NewTable(), seems little complex
	grid := container.New(layout.NewGridLayout(2), me.nothlbl, me.nothlbl2, me.hostlbl, me.hostlst, me.userlbl, me.useript, me.passlbl, me.passipt, me.acctklbl, me.acctkipt, me.cancelbtn, me.loginbtn)
	centerbox := container.NewVBox(vbox, grid, btmbox)
	cntobj := container.NewCenter(centerbox)

	// container.NewGridWithRows()
	// bdr := container.NewBorder(vbox, btmbox, nil, nil, cnt)
	c := cntobj
	me.containerui = &containerui{c: c, name: "loginui"}

	return me
}

type accountinfo struct {
	host   string
	user   string
	passwd string
	acctk  string
}

func newaccountinfo(host, user, passwd, acctk string) *accountinfo {
	me := &accountinfo{}
	me.host = host
	me.user = user
	me.passwd = passwd
	me.acctk = acctk
	return me
}
func newaccountinfo2(accline string) *accountinfo {
	me := &accountinfo{}
	fields := strings.Split(accline, ",")
	me.host = fields[0]
	me.user = fields[1]
	me.passwd = fields[2]
	me.acctk = fields[3]
	return me
}
func (me *accountinfo) getuid() string {
	return fmt.Sprintf("@%s:%s", me.user, me.host)
}

func (me *loginui) setsavedaccounts(accs []string, actived string) {
	for _, acc := range accs {
		me.acclst.Append(acc)
		if acc == actived {
			me.acclst.SetSelected(acc)
		}

	}
}

// // //////////////
// // implment fyne.CanvasObject interface
// func (me *loginui) Hide() {
// 	me.c.Hide()
// }
// func (me *loginui) Show() {
// 	log.Println("shooooowwwww")
// 	me.c.Show()
// }

// // this method called very much
// func (me *loginui) Visible() bool {
// 	// log.Println("Visible")
// 	return me.c.Visible()
// }
// func (me *loginui) Refresh() {
// 	log.Println("refreshhhh")
// 	me.c.Refresh()
// }
// func (me *loginui) Size() fyne.Size {
// 	// because me.c.MinSize() == (0,0)

// 	return me.c.Size()
// }
// func (me *loginui) MinSize() fyne.Size {
// 	return me.c.MinSize()
// }
// func (me *loginui) Resize(sz fyne.Size) {
// 	me.c.Resize(sz)
// }
// func (me *loginui) Move(pos fyne.Position) {
// 	me.c.Move(pos)
// }
// func (me *loginui) Position() fyne.Position {
// 	return me.c.Position()
// }

// // whatttt
// // will call
// func (l *loginui) CreateRenderer() fyne.WidgetRenderer {
// 	log.Println("chatitem render???")
// 	return l
// 	// 	l.provider = NewRichTextWithText(l.Text)
// 	// 	l.ExtendBaseWidget(l)
// 	// 	l.syncSegments()

// 	// 	return l.provider.CreateRenderer()
// }

// // implment fyne.WidgetRenderer interface
// func (me *loginui) Destroy() {
// 	// todo
// 	log.Println("todo chatitem.Layout")
// }

// // Layout is a hook that is called if the widget needs to be laid out.
// // This should never call Refresh.
// func (me *loginui) Layout(sz fyne.Size) {
// 	// me.c.Layout.Layout()
// 	// 这个方法调用还比较多的，日志刷屏
// 	// log.Println("todo chatitem.Layout")
// }

// // MinSize returns the minimum size of the widget that is rendered by this renderer.
// func (me *loginui) MinSizezzz() fyne.Size {
// 	return me.c.MinSize()
// }

// // Objects returns all objects that should be drawn.
// func (me *loginui) Objects() []fyne.CanvasObject {
// 	return me.c.Objects
// }

// // Refresh is a hook that is called if the widget has updated and needs to be redrawn.
// // This might trigger a Layout.
// func (me *loginui) Refreshzzz() {
// }
