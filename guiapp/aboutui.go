package main

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/kitech/gopp"
)

var _ fyne.CanvasObject = &aboutui{}
var _ fyne.WidgetRenderer = &aboutui{}

type aboutui struct {
	*containerui

	namelbl    *widget.Label
	versionlbl *widget.Label
	authorlbl  *widget.Label
	sitelbl    *widget.Label

	namevallbl *widget.Label
	vervallbl  *widget.Label
	authvallbl *widget.Label
	sitevallbl *widget.Label

	dia *dialog.ConfirmDialog
}

func newaboutui(parent fyne.Window) *aboutui {
	ui := &aboutui{}

	ui.versionlbl = widget.NewLabel("Version")
	ui.vervallbl = widget.NewLabel("1.0.0")

	table := widget.NewTextGrid()
	table.ShowLineNumbers = true
	table.ShowWhitespace = true

	gridtext := " \t关于APP\n \t \nOSARCH\t%s %s\nAppname\tfedyui\nVersion\tv1.0.0\nWebsite\thttps://\nAuthor\renvsher\nDate\r20800808\n"
	gridtext = fmt.Sprintf(gridtext, runtime.GOOS, runtime.GOARCH)

	fontname := theme.TextFont().Name()
	gridtext += "font\t" + fontname
	gridtext += "\nFYNE_FONT\t" + os.Getenv("FYNE_FONT")
	gridtext += "\nISMOBILE\t" + fmt.Sprintf("%v", fyne.CurrentDevice().IsMobile())
	gridtext += "\nDatdir\t"
	if qdev().IsMobile() {
		gridtext += qapp().Storage().RootURI().String()[7:]
	} else {
		gridtext += qapp().Storage().RootURI().String()[12:]
	}

	_, err := fyne.LoadResourceFromPath(os.Getenv("FYNE_FONT"))
	gopp.ErrPrint(err)
	gridtext += fmt.Sprintf("\n%v\terror", err)
	u := storage.NewFileURI("/storage/emulated/0")
	gridtext += fmt.Sprintf("\n%v\tsdcard", u.String())
	gridtext += fmt.Sprintf("\n%s\twkdir", gopp.Retn(os.Getwd()))

	table.SetText(gridtext)

	c := container.NewBorder(nil, nil, nil, nil, table)
	ui.containerui = &containerui{c: c, name: "aboutui"}

	ui.dia = dialog.NewCustomConfirm("About fedyui", "&OKey", "&Cancel", ui, func(b bool) {}, topWindow)

	return ui
}

// // //////////////
// // implment fyne.CanvasObject interface
// func (me *aboutui) Hide() {
// 	me.c.Hide()
// }
// func (me *aboutui) Show() {
// 	log.Println("shooooowwwww")
// 	me.c.Show()
// }

// // this method called very much
// func (me *aboutui) Visible() bool {
// 	// log.Println("Visible")
// 	return me.c.Visible()
// }
// func (me *aboutui) Refresh() {
// 	log.Println("refreshhhh")
// 	me.c.Refresh()
// }
// func (me *aboutui) Size() fyne.Size {
// 	// because me.c.MinSize() == (0,0)

// 	return me.c.Size()
// }
// func (me *aboutui) MinSize() fyne.Size {
// 	return me.c.MinSize()
// }
// func (me *aboutui) Resize(sz fyne.Size) {
// 	me.c.Resize(sz)
// }
// func (me *aboutui) Move(pos fyne.Position) {
// 	me.c.Move(pos)
// }
// func (me *aboutui) Position() fyne.Position {
// 	return me.c.Position()
// }

// // whatttt
// // will call
// func (l *aboutui) CreateRenderer() fyne.WidgetRenderer {
// 	log.Println("chatitem render???")
// 	return l
// 	// 	l.provider = NewRichTextWithText(l.Text)
// 	// 	l.ExtendBaseWidget(l)
// 	// 	l.syncSegments()

// 	// 	return l.provider.CreateRenderer()
// }

// // implment fyne.WidgetRenderer interface
// func (me *aboutui) Destroy() {
// 	// todo
// 	log.Println("todo chatitem.Layout")
// }

// // Layout is a hook that is called if the widget needs to be laid out.
// // This should never call Refresh.
// func (me *aboutui) Layout(sz fyne.Size) {
// 	// me.c.Layout.Layout()
// 	// 这个方法调用还比较多的，日志刷屏
// 	// log.Println("todo chatitem.Layout")
// }

// // MinSize returns the minimum size of the widget that is rendered by this renderer.
// func (me *aboutui) MinSizezzz() fyne.Size {
// 	return me.c.MinSize()
// }

// // Objects returns all objects that should be drawn.
// func (me *aboutui) Objects() []fyne.CanvasObject {
// 	return me.c.Objects
// }

// // Refresh is a hook that is called if the widget has updated and needs to be redrawn.
// // This might trigger a Layout.
// func (me *aboutui) Refreshzzz() {
// }

///////////////////

var _ fyne.CanvasObject = &applogui{}
var _ fyne.WidgetRenderer = &applogui{}

type applogui struct {
	*containerui
	c *fyne.Container

	namelbl    *widget.Label
	versionlbl *widget.Label
	authorlbl  *widget.Label
	sitelbl    *widget.Label

	namevallbl *widget.Label
	vervallbl  *widget.Label
	authvallbl *widget.Label
	sitevallbl *widget.Label

	// dia *dialog.ConfirmDialog
	lineview *widget.List
	lines    binding.StringList
}

func newapplogui( /*parent fyne.Window*/ ) *applogui {
	ui := &applogui{}

	ui.versionlbl = widget.NewLabel("Version")
	ui.vervallbl = widget.NewLabel("1.0.0")

	hb := container.NewHBox(ui.versionlbl, ui.vervallbl)

	ui.lines = binding.NewStringList()
	ui.lineview = widget.NewList(func() int {
		return ui.lines.Length()

	}, func() fyne.CanvasObject {
		lb := widget.NewLabel("holder")
		lb.Wrapping = fyne.TextWrapWord
		return lb
	}, func(lii widget.ListItemID, co fyne.CanvasObject) {
		di, err := ui.lines.GetItem(lii)
		gopp.ErrPrint(err, lii)
		strx := di.(binding.String)
		str, err := strx.Get()
		gopp.ErrPrint(err, strx)

		lb := co.(*widget.Label)
		lb.SetText(str)
		// todo SetItemHeight
	})
	ui.lines.AddListener(binding.NewDataListener(ui.lineview.Refresh))

	ui.c = container.NewBorder(hb, nil, nil, nil, container.NewScroll(ui.lineview))
	ui.containerui = &containerui{c: ui.c, name: "applogui"}

	// ui.dia = dialog.NewCustomConfirm("About fedyui", "&OKey", "&Cancel", ui, func(b bool) {}, mwin.w)

	return ui
}

func (me *applogui) addlog(str string) {
	str = gopp.TimeToFmt1Now()[11:] + " " + str
	me.lines.Append(str)
	log.Println(str, me.lines.Length())
}
