// Package main provides various examples of Fyne API capabilities.
package main

import (
	"fmt"
	"log"
	mrand "math/rand"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/cmd/fyne_demo/tutorials"
	"fyne.io/fyne/v2/cmd/fyne_settings/settings"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/envsh/fedind/backend"
	cmap "github.com/orcaman/concurrent-map/v2"

	// spjson "github.com/bitly/go-simplejson"

	"github.com/kitech/gopp"
	// "maunium.net/go/mautrix"
	// "maunium.net/go/mautrix/event"
	// "maunium.net/go/mautrix/id"
)

// const ufontmac = "/Library/Fonts/Arial Unicode.ttf"
var ufontmac = os.Getenv("HOME") + "/aprog/gouifonts/heittf2m/hei.ttf"

// const ufontmac = os.Getenv("HOME") + "/aprog/gouifonts/alipuhui2m/Alibaba-PuHuiTi-Heavy.ttf"

// const ufontandroid = "/system/fonts/NotoSansCJK-Regular.ttc"
// const ufontandroid = "/system/fonts/DroidSans.ttf"
// const ufontandroid = "/system/fonts/MiuiEx-Regular.ttf"
const ufontandroid = "/storage/emulated/0/GoNotoCJKCore.ttf"

var ufont string = getfont()

func getfont() string {
	if gopp.FileExist2(ufontandroid) {
		return ufontandroid
	}
	ismob := fyne.CurrentDevice().IsMobile()
	if ismob {
		return ufontandroid
	}
	return ufontmac
}
func qdev() fyne.Device { return fyne.CurrentDevice() }
func qapp() fyne.App    { return fyne.CurrentApp() }
func qwin() *mainwindow { return mwin }

func main() {
	if len(os.Args) > 1 && os.Args[1] == "dbui" {
		// maindbui()
	} else {
		mainfedi()
	}
}

type builtinTheme struct {
	variant fyne.ThemeVariant

	regular, bold, italic, boldItalic, monospace, symbol fyne.Resource
}

func mainfedi() {
	// see theme.initFonts
	// show utf8 chars

	myinitfont()

	w := app.NewWithID("yti.fedyui").NewWindow("Fyne Demo2")
	topWindow = w
	a := qapp()
	// a.Settings().SetTheme(&myTheme{})
	log.Println("Using font", theme.TextFont().Name(), "in fyne", a.Metadata())
	a.SetIcon(theme.FyneLogo())

	acc := loadlastaccountenv()
	gopp.NilPrint(acc, "no active account")

	// uiiiiii
	mwin = newmainwindow()
	w.SetContent(mwin)

	w.SetMaster()
	w.Resize(fyne.NewSize(960, 630))

	sto := fyne.CurrentApp().Storage()
	mwin.aplui.addlog(sto.RootURI().String())
	_, err := fyne.LoadResourceFromPath(getfont())
	if err != nil {
		mwin.aplui.addlog(err.Error())
	}

	w.Show()
	firstshow()
	// w.ShowAndRun()
	a.Run()

}

var gv = &globalvars{}
var mwin *mainwindow

type globalvars struct{}

// /////
func firstshow() {
	newlocalstore()
	mtxevtcbfn = onmatrixevent
	curacc = loadlastaccountenv()
	if curacc == nil {
		curacc = loadlastaccountdb()
	}
	mwin.updateuiaccount()
	if curacc != nil {
		go nonhttpthinmtxproc(curacc.fedisite, curacc.username, curacc.accesstoken)
	}

	go loadstoreroomsproc()
	if false {
		qapp().SendNotification(fyne.NewNotification("hhh", "jioaefewff顺地"))
	}
}

// ////////////
type mainwindow struct {
	*containerui

	romlstwin *roomlistwindow
	msglstwin *messagelistwindow

	topbarwin *topbarwindow
	btmbarwin *bottombarwindow
	stsbar    *statusbar

	centerctn   *container.Scroll
	lftrgtsplit *container.Split
	entirepage  *fyne.Container // for pc, only split, for mob NewStack
	leftpage    *fyne.Container //
	rightpage   *fyne.Container

	// rightstack *fyne.Container // 0
	abtui *aboutui
	aplui *applogui
	stnui *settingsui
	lgnui *loginui

	// 测试时操作stack的切换按钮
	loginbtn    *widget.Button
	chatlstbtn  *widget.Button
	msglstbtn   *widget.Button
	settingsbtn *widget.Button
	loglstbtn   *widget.Button
	abtuibtn    *widget.Button
	stkopbtnbox *fyne.Container // hbox
}

func newmainwindow() *mainwindow {
	me := &mainwindow{}
	me.initui()
	return me
}
func (me *mainwindow) initui() {

	///
	me.romlstwin = newroomlistwindow()
	me.topbarwin = &topbarwindow{}
	me.topbarwin.initui()
	me.btmbarwin = &bottombarwindow{}
	me.btmbarwin.initui()
	me.stsbar = newstatusbar()
	me.msglstwin = &messagelistwindow{}
	me.msglstwin.initui()

	me.centerctn = container.NewVScroll(me.romlstwin)
	me.leftpage = container.NewBorder(
		me.topbarwin, me.btmbarwin, nil, nil, me.centerctn)
	me.aplui = newapplogui()

	var c *fyne.Container
	if qdev().IsMobile() {
		me.initmob_test_bottom_buttons()
		me.entirepage = container.NewStack(me.leftpage, me.msglstwin, me.aplui)

		c = container.NewBorder(nil, me.stkopbtnbox, nil, nil, me.entirepage)

	} else {
		me.rightpage = container.NewStack(me.aplui, me.msglstwin)
		me.switchright(me.msglstwin)

		me.lftrgtsplit = container.NewHSplit(me.leftpage, me.rightpage)
		me.lftrgtsplit.SetOffset(0.35) // left width fill 35% full width

		c = container.NewBorder(nil, me.stsbar, nil, nil, me.lftrgtsplit)
	}
	me.containerui = &containerui{c: c, name: "mainwindow"}
}

func (me *mainwindow) updateuiaccount() {
	/////extra set
	if curacc != nil {
		me.topbarwin.setusername(curacc.username)
	}
}

func (me *mainwindow) onlogin(acc *FediAccount) {
	log.Println("Login to", acc)
	curacc = acc

	locsto.addcfg(acc.getuid(), acc.getline(), "accountline")
	locsto.addsetcfg("", acc.getline(), "lastaccountline")

	go nonhttpthinmtxproc(curacc.fedisite, curacc.username, curacc.accesstoken)
}
func (me *mainwindow) initmob_test_bottom_buttons() {
	me.loginbtn = widget.NewButton("LOGIN", func() {
		if mwin.lgnui == nil {
			mwin.lgnui = newloginui()
			mwin.lgnui.logincbfn = me.onlogin
		}
		mwin.switchright(mwin.lgnui)
	})
	me.chatlstbtn = widget.NewButton("ROMLST", func() {
		mwin.switchright(mwin.leftpage)
	})
	me.msglstbtn = widget.NewButton("MSGLST", func() {
		mwin.switchright(mwin.msglstwin)
	})
	me.settingsbtn = widget.NewButton("STNGS", func() {
		// mwin.switchright(me.msglstwin)
		if mwin.stnui == nil {
			mwin.stnui = newsettingsui()
		}
		mwin.switchright(mwin.stnui)
	})
	me.loglstbtn = widget.NewButton("LOGLST", func() {
		mwin.switchright(mwin.aplui)
	})
	me.abtuibtn = widget.NewButton("ABTUI", func() {
		if mwin.abtui == nil {
			mwin.abtui = newaboutui(topWindow)
		}
		mwin.switchright(mwin.abtui)
	})
	me.stkopbtnbox = container.NewHBox(me.loginbtn, me.chatlstbtn, me.msglstbtn, me.settingsbtn, me.loglstbtn, me.abtuibtn)
}

func logui(args ...any) {
	if mwin == nil {
		log.Println(args...)
	}
	mwin.aplui.addlog(backend.PackArgs(args...))
}

func (me *mainwindow) switchright(cvobj fyne.CanvasObject) {
	var stkobj *fyne.Container
	if qdev().IsMobile() {
		stkobj = me.entirepage
	} else {
		stkobj = me.rightpage
	}
	gopp.NilPrint(stkobj, "wtf", stkobj)
	// objs := me.rightpage.Objects
	objs := stkobj.Objects
	found := false
	for _, obj := range objs {
		if obj == cvobj {
			found = true
		}
	}
	if !found {
		gopp.NilPrint(cvobj, "cvobj nil")
		// log.Println(cvobj, me.abtui.name, me.abtui)
		// me.rightpage.Add(cvobj)
		stkobj.Add(cvobj)
	}
	// objs = me.rightpage.Objects
	objs = stkobj.Objects
	for _, obj := range objs {
		if obj == cvobj {
			found = true
		}
	}
	gopp.FalsePrint(found, "wtf not posssible", cvobj, objs)
	for _, obj := range objs {
		if obj == cvobj {
			obj.Show()
		} else {
			obj.Hide()
		}
	}
}

type topbarwindow struct {
	*containerui

	icoimg     *canvas.Image
	accnamelab *widget.Label
	olntobj    *canvas.Text
	// acconllab  *widget.Label

	// accnameonlvbox *fyne.Container

	seinput     *widget.Entry
	sebtn       *widget.Button
	optbtn      *widget.Button
	synchintlab *widget.Label // todo
}

func (me *topbarwindow) initui() {

	me.icoimg = canvas.NewImageFromResource(theme.AccountIcon())
	me.icoimg.SetMinSize(fyne.NewSize(45, 45))
	me.accnamelab = widget.NewLabel("UNAME")
	me.olntobj = canvas.NewText("mtxoline", theme.ForegroundColor())
	me.olntobj.TextSize -= 6
	me.olntobj.Alignment = fyne.TextAlignCenter

	// me.accnameonlvbox = container.NewVBox(me.accnamelab, me.acconllab)

	me.seinput = widget.NewEntry()
	me.seinput.SetText("看不到")
	me.sebtn = widget.NewButton("搜索", func() {
		log.Println("search...")
	})
	// uoptions := widget.NewLabel("UOPTS")
	me.optbtn = widget.NewButton("UOPTS", func() {
		log.Println("options...")
	})

	// me.c = container.NewHBox(me.icolab, me.accnamelab, me.seinput, me.sebtn, me.optbtn)
	c := container.NewBorder(nil, nil,
		container.NewHBox(me.icoimg, container.NewVBox(me.accnamelab, me.olntobj)), container.NewHBox(me.sebtn, me.optbtn), me.seinput)

	me.containerui = &containerui{c: c, name: "topbarwindow"}
}
func (me *topbarwindow) setusername(username string) {
	me.accnamelab.SetText(username)
}

type bottombarwindow struct {
	*containerui

	lgnuibtn       *widget.Button
	msgpagebtn     *widget.Button
	settingpagebtn *widget.Button
	aboutpagebtn   *widget.Button
	logpagebtn     *widget.Button
}

func (me *bottombarwindow) initui() {
	me.lgnuibtn = widget.NewButton("登陆", func() {
		if mwin.lgnui == nil {
			mwin.lgnui = newloginui()
			mwin.lgnui.logincbfn = mwin.onlogin
		}
		mwin.switchright(mwin.lgnui)
	})
	me.msgpagebtn = widget.NewButton("消息", func() {
		mwin.switchright(mwin.msglstwin)
	})
	me.settingpagebtn = widget.NewButton("设置", func() {
		if mwin.stnui == nil {
			mwin.stnui = newsettingsui()
		}
		mwin.switchright(mwin.stnui)
	})
	me.aboutpagebtn = widget.NewButton("关于APP", func() {
		if mwin.abtui == nil {
			mwin.abtui = newaboutui(topWindow)
		}
		mwin.switchright(mwin.abtui)
		if false {
			ui := newaboutui(topWindow)
			ui.dia.Show()
		}
		if false {
			dia := dialog.NewInformation("titleeee", "msgggginnn", topWindow)
			dia.Show()
		}
		// container.NewAppTabs().CurrentTab().
	})

	me.logpagebtn = widget.NewButton("日志", func() {
		mwin.switchright(mwin.aplui)
	})

	c := container.NewHBox(me.lgnuibtn, me.msgpagebtn, me.settingpagebtn, me.aboutpagebtn, me.logpagebtn)
	me.containerui = &containerui{c: c, name: "bottombarwindow"}
}

// todo room list order
type roomlistwindow struct {
	*containerui

	rldata binding.StringList
	rlview *widget.List
	// rlmap  map[string]any
	rlcmap cmap.ConcurrentMap[string, any]

	rlchanmap map[string]string

	lastmsgevtid string
}

func newroomlistwindow() *roomlistwindow {
	me := &roomlistwindow{}
	me.rlchanmap = mtxchanmap

	// me.rlmap = map[string]any{}
	me.rlcmap = cmap.New[any]()
	me.rldata = binding.NewStringList()
	me.rlview = widget.NewListWithData(me.rldata, func() fyne.CanvasObject {
		// log.Println("so early call")
		ci := newchatitem()
		return ci
		// return nil // never return nil
	}, func(di binding.DataItem, co fyne.CanvasObject) {
		// roomid !foo:bar.com
		messagex := di.(binding.String)
		message, err := messagex.Get()
		gopp.ErrPrint(err, messagex)
		// log.Println(message, reflect.TypeOf(di), reflect.ValueOf(di), co)

		var ci2 *chatitem
		if false {
			ci := co.(*fyne.Container)
			_ = ci
			ci2 = chatitemby(ci)
		} else {
			ci2 = co.(*chatitem)
		}
		ci2.setbody(message)
		// ci2.setchatname(message)

		ci2.setmsgtime(gopp.TimeToFmt1Now()[5:])

		if name, ok := me.rlchanmap[message]; ok {
			ci2.setchatname(name)
		} else {
			ci2.setchatname(message[1:16])
		}
	})

	c := container.NewBorder(nil, nil, nil, nil, me.rlview)
	me.containerui = &containerui{c: c, name: "roomlistwindow"}
	return me
}

func (me *roomlistwindow) addroom(room string, prev bool) error {
	if _, ok := me.rlcmap.Get(room); !ok {
		me.rlcmap.Set(room, 1)
		me.rldata.Append(room)
	}
	return nil
}
func (me *roomlistwindow) movetop(room string) error {
	return nil
}

type messagelistwindow struct {
	*containerui

	mldata binding.StringList
	// mlmap  map[string]*hookinfost
	mlcmap cmap.ConcurrentMap[string, *hookinfost]

	topbarlo   *fyne.Container // todo
	topbar     *fyne.Container
	msgtlen    int
	msgsizelab *widget.Label
	msgcntlab  *widget.Label
	btn        *widget.Button
	btn2       *widget.Button
	btn3       *widget.Button

	msgvbox    *widget.List
	scroll     *container.Scroll
	chatboxbar *chatboxbarst

	backbtn   *widget.Button
	curchanlb *widget.Label
}

var msgitemcnt = 0

func (me *messagelistwindow) initui() {

	/*
		align right
		|BACK|curchan                |btn3|btn2|btn1|
	*/
	me.msgsizelab = widget.NewLabel("00000")
	me.msgcntlab = widget.NewLabel("00000")
	me.btn = widget.NewButton("GOTOP", func() {
		// me.scroll.ScrollToTop()
		me.msgvbox.ScrollToTop()
	})
	me.btn2 = widget.NewButton("ADIA", func() {
		// me.btn.SetText(getfont())
		dia := dialog.NewConfirm(theme.TextFont().Name(), getfont()+"\n"+os.Getenv("FYNE_FONT"), func(b bool) {}, topWindow)
		dia.Show()
	})
	me.btn3 = widget.NewButton("LDHST+", func() { go loadstoremsgsproc() })
	me.topbar = container.NewHBox(me.msgsizelab, me.msgcntlab, me.btn3, me.btn2, me.btn)

	me.backbtn = widget.NewButton("<<<", func() {})
	me.curchanlb = widget.NewLabel("curchan...")
	topbarlft := container.NewHBox(me.backbtn, me.curchanlb)
	me.topbarlo = container.NewBorder(nil, nil, topbarlft, me.topbar)

	// me.mlmap = map[string]*hookinfost{}
	me.mlcmap = cmap.New[*hookinfost]()
	me.mldata = binding.NewStringList()
	// me.msgvbox = container.NewVBox()

	// 需要得到ListItemID
	l := widget.NewList(func() int { return me.mldata.Length() },
		func() fyne.CanvasObject {
			msgitemcnt++
			// log.Println("msgitemcnt", msgitemcnt)
			if false {
				// t := fmt.Sprintf("jkaweif %d", msgitemcnt)
				return NewCustomObject(theme.InfoIcon())
			}
			mi := newmessageitem()
			runtime.SetFinalizer(mi, func(obj any) {
				msgitemcnt--
				// log.Println("finalobj", reflect.TypeOf(obj), msgitemcnt)
			})
			return mi
		}, func(lii widget.ListItemID, co fyne.CanvasObject) {
			if false {
				item, err := me.mldata.GetItem(lii)
				if err != nil {
					fyne.LogError(fmt.Sprintf("Error getting data item %d", lii), err)
					return
				}

				msgx := item.(binding.String)
				msg, err := msgx.Get()
				gopp.ErrPrint(err)
				ui := co.(*CustomObject)
				// ui.Text = "ijweaoifjewif"
				// ui.SetText(msg)
				// log.Println(reflect.TypeOf(item), msg) //
				// log.Println(ui.Text)

				hki, ok := me.mlcmap.Get(msg)
				gopp.FalsePrint(ok, "hki not found", msg)
				if ui.Get() == hki {
					// log.Println("same no change, skip")
				} else {
					ui.Set(hki)
				}
				return
			}
			item, err := me.mldata.GetItem(lii)
			if err != nil {
				fyne.LogError(fmt.Sprintf("Error getting data item %d", lii), err)
				return
			}
			var prevhki *hookinfost
			if lii > 0 {
				previtem, err := me.mldata.GetItem(lii - 1)
				gopp.ErrPrint(err, lii)
				// log.Println(previtem, lii-1)
				prevalx := previtem.(binding.String)
				preval, err := prevalx.Get()
				gopp.ErrPrint(err)
				prevhki2, ok := me.mlcmap.Get(preval)
				gopp.FalsePrint(ok, lii-1)
				prevhki = prevhki2
			}

			// di is eventid
			messagex := item.(binding.String)
			message, err := messagex.Get()
			gopp.ErrPrint(err, messagex)
			// log.Println(message, reflect.TypeOf(di), reflect.ValueOf(di), co)
			// ci := co.(*widget.Label)
			// _ = ci
			mi := co.(*messageitem)
			// ci := mi
			// oldsz := mi.Size()
			hki, ok := me.mlcmap.Get(message)
			gopp.FalsePrint(ok, "hki not found", message)
			// updateitemfn(lii, item, co)
			mi.updateitemfn(lii, item, co, hki, me.msgvbox, prevhki)
		})
	me.msgvbox = l
	me.mldata.AddListener(binding.NewDataListener(l.Refresh))

	/*
			l := NewList(
			data.Length,
			createItem,
			func(i ListItemID, o fyne.CanvasObject) {
				item, err := data.GetItem(i)
				if err != nil {
					fyne.LogError(fmt.Sprintf("Error getting data item %d", i), err)
					return
				}
				updateItem(item, o)
			})

		data.AddListener(binding.NewDataListener(l.Refresh))
		return l
	*/

	me.scroll = container.NewVScroll(me.msgvbox)

	// me.c = container.NewVBox(me.msgvbox, me.chatboxbar)

	me.chatboxbar = &chatboxbarst{}
	me.chatboxbar.msgscroll = me.scroll
	me.chatboxbar.msgvbox = me.msgvbox
	me.chatboxbar.initui()

	c := container.NewBorder(
		container.NewVBox(me.topbarlo, widget.NewSeparator()), me.chatboxbar, nil, nil, me.scroll)

	me.containerui = &containerui{c: c, name: "messagelistwindow"}
}

func (me *messagelistwindow) addmsg(msg string, hki *hookinfost, prev bool) error {
	if _, ok := me.mlcmap.Get(msg); !ok {
		me.mlcmap.Set(msg, hki)
		if prev {
			me.mldata.Prepend(msg)
		} else {
			me.mldata.Append(msg)
		}
		// log.Println(msg, len(me.mlmap))
		me.msgcntlab.SetText(fmt.Sprintf("mc %d", me.mlcmap.Count()))

		me.msgtlen += hki.memlen()
		cnt := me.mlcmap.Count()
		tlen := int(unsafe.Sizeof(hookinfost{}))*cnt + me.msgtlen*2
		tlen += 11 * 8 * cnt // messageitem大小
		tlen += int(unsafe.Sizeof(widget.Label{})) * 11 * cnt
		me.msgsizelab.SetText(fmt.Sprintf("len %d", tlen))
		// log.Println(tlen, hki.memlen(), cnt, tlen/cnt)
		// 181130 273 200 905  平均1条不到1k，为什么实际占用内存那么大
	}
	return nil
}

type chatboxbarst struct {
	*containerui

	msgscroll *container.Scroll
	msgvbox   *widget.List

	chatinput     *widget.Entry
	chatsendbtn   *widget.Button
	chatimgselbtn *widget.Button
	tobtmbtn      *widget.Button
}

func (me *chatboxbarst) initui() {
	me.chatimgselbtn = widget.NewButton("IMGSEL", func() {})
	me.chatinput = widget.NewMultiLineEntry()
	me.chatsendbtn = widget.NewButton("SEND", func() {})
	me.tobtmbtn = widget.NewButton("GOBTM", func() {
		// me.msgscroll.ScrollToBottom()
		me.msgvbox.ScrollToBottom()
	})

	// me.c = container.NewHBox(me.chatimgselbtn, me.chatinput, me.chatsendbtn)
	c := container.NewBorder(nil, nil, me.chatimgselbtn, container.NewHBox(me.chatsendbtn, me.tobtmbtn), me.chatinput)

	me.containerui = &containerui{c: c, name: "chatboxbar"}
}

////////////////////////////////

func onmatrixevent(hkt *hooktaskqst) {
	hki := hkt.hki
	// log.Println(hki.seenuser, hki.channel, hki.channame, gopp.SubStr(hki.content, 56))

	mwin.romlstwin.addroom(hki.Channel, true)
	mwin.msglstwin.addmsg(hki.Eventid, hki, false)

	err := locsto.addmsg(hki)
	gopp.ErrPrint(err)

	err = locsto.addroom(hki.Channel, hki.Channame, hki.Feditype, hki.Fedisite)
	gopp.ErrPrint(err)
}

func loadstoreroomsproc() error {
	rooms, err := locsto.loadrooms("1=1 order by id asc")
	gopp.ErrPrint(err)
	for _, room := range rooms {
		// log.Println(room == nil)
		mwin.romlstwin.addroom(room.roomid, true)
	}
	return nil
}

func loadstoremsgsproc() error {
	msgs, err := locsto.loadmsgs("1=1 order by mtimems desc limit 800")
	gopp.ErrPrint(err)
	for _, msg := range msgs {
		hki := messagestable2hookinfost(msg)
		mwin.msglstwin.addmsg(msg.eventid, hki, true)
		// gopp.SleepMs(345) // 放缓添加速度，能够降低一点内存使用，但还是远比理论值大100倍
	}
	return nil
}

func messagestable2hookinfost(msg *messagestable) *hookinfost {
	hki := &hookinfost{}

	hki.Eventid = msg.eventid
	hki.Srcid = msg.eventid
	hki.Channel = msg.roomid
	hki.Channame = msg.roomname
	hki.Feditype = msg.feditype
	hki.Fedisite = msg.fedisite
	hki.Content = msg.content
	hki.Seenuser = msg.sender
	hki.Userident = msg.sender
	hki.msgtype = msg.msgtype
	hki.msgfmt = msg.msgfmt
	hki.Mtimems = msg.mtimems
	hki.Ctimems = msg.ctimems

	return hki
}

func loadlastaccountenv() *FediAccount {

	line := os.Getenv("mtxusrinfo")
	gopp.ZeroPrint(line, "Empty envline", line)
	if line == "" {
		return nil
	}

	return parsemtxaccline(line)
}

func parsemtxaccline(accline string) *FediAccount {
	acc := &FediAccount{}
	fields := strings.Split(accline, ",")
	// log.Println(accline, fields, len(fields))
	if len(fields) < 3 {
		return nil
	}

	acc.feditype = backend.FediTypeMatrix // "matrix"
	acc.fedisite = fields[0]
	acc.username = fields[1]
	acc.password = fields[2]
	acc.accesstoken = fields[3]

	acc.active = true

	acc.rooms = binding.NewStringList()
	acc.roomsmap = map[string]*FediRoom{}
	acc.msgs = map[string]binding.StringList{}
	acc.msgsmap = map[string]*FediMessage{}

	key := acc.username + "." + acc.fedisite
	allaccs[key] = acc

	for k, v := range allaccs {
		if v.active {
			curacc = v
			log.Println("setactive", k)
			break
		}
	}
	return curacc
}

func loadlastaccountdb() *FediAccount {
	accline, err := locsto.getcfg("", "lastaccountline")
	gopp.ErrPrint(err)

	return parsemtxaccline(accline)
}

func loadaccountlinesfromdb() []string {
	acclines, err := locsto.listcfg("accountline")
	gopp.ErrPrint(err)

	return acclines
}

// /////////
var curacc *FediAccount
var allaccs = map[string]*FediAccount{}

type FediAccount struct {
	active bool

	backend.FediAccountst // todo

	feditype    string
	fedisite    string
	username    string
	password    string
	accesstoken string

	//binding.StringList
	rooms    binding.StringList            // innerid => *FediRoom
	roomsmap map[string]*FediRoom          // innerid => *FediRoom
	msgs     map[string]binding.StringList // roomid => *FediMessage
	msgsmap  map[string]*FediMessage       // roomid+msgid => *FediMessage

}

func (me *FediAccount) getuid() string {
	return fmt.Sprintf("@%s:%s", me.username, me.fedisite)
}
func (me *FediAccount) getline() string {
	return fmt.Sprintf("%s,%s,%s,%s", me.fedisite, me.username, me.password, me.accesstoken)
}

type FediRoom struct {
	ico      string
	name     string
	innerid  string
	desc     string
	lasttm   string
	lastmsg  string
	lastuser string

	members []string
}

type FediMessage struct {
	evid    string
	user    string
	content string
	ccfmt   string
	ts      string
}

// ////////////
// implment both fyne.CanvasObject and fyne.WidgetRenderer interface
// so it can be used in widget.List createItem method
type chatitem struct {
	/*
		| ico | chat name           |  time  |
		| ico | username | message next line |
		| ico | long message ...
	*/
	*containerui

	icoimg  *canvas.Image
	cntobj  *canvas.Text
	mtstobj *canvas.Text
	unlab   *widget.Label
	mblab   *widget.Label

	// cvobj  fyne.CanvasObject
	// cvhbox *fyne.Container
}

// //////////////////////
func newchatitem() *chatitem {
	ci := &chatitem{}

	ci.initui()
	// return ci
	return ci
}
func (ci *chatitem) initui() {
	ci.cntobj = canvas.NewText("chatname"+fmt.Sprintf("%d", mrand.Int()%10000), theme.ForegroundColor())
	ci.cntobj.TextSize -= 5
	ci.mtstobj = canvas.NewText(gopp.TimeToFmt1Now(), theme.ForegroundColor())
	ci.mtstobj.TextSize -= 5
	b1 := container.NewHBox(ci.cntobj, ci.mtstobj)

	username := "username" + fmt.Sprintf("%d", mrand.Int()%10000)
	ci.mblab = widget.NewLabel(username + ": msgbodyyyyyyy" + fmt.Sprintf("%d", mrand.Int()%10000))
	b2 := container.NewVBox(b1, ci.mblab)

	ci.icoimg = canvas.NewImageFromResource(theme.AccountIcon())
	ci.icoimg.SetMinSize(fyne.NewSize(42, 42))
	ci.icoimg.FillMode = canvas.ImageFillContain
	b3 := container.NewHBox(ci.icoimg, b2)

	c := b3
	ci.containerui = &containerui{c: c, name: "chatitem"}

	// style

}

func (ci *chatitem) setbody(msg string) {
	ci.mblab.SetText(msg)
}
func (ci *chatitem) setchatname(msg string) {
	ci.cntobj.Text = msg
}
func (ci *chatitem) setmsgtime(msg string) {
	msg = msg[:(len(msg) - 3)]
	ci.mtstobj.Text = msg
}
func (ci *chatitem) setusername(msg string) {
	ci.unlab.SetText(msg)
}

// ////////////////////
type messageitem struct {
	*containerui

	usricoimg *canvas.Image
	meicolab  *widget.Label
	meicoimg  *canvas.Image

	usrnametobj *canvas.Text

	channametobj *canvas.Text

	msgtmtobj *canvas.Text

	msgcctxt *widget.RichText

	evtidtobj *canvas.Text
	reactlab  *widget.Label

	// for debug

	upcntlbl *widget.Label // updateItem count real/total
}

func newmessageitem() *messageitem {
	mi := &messageitem{}

	mi.initui()
	return mi
}
func (mi *messageitem) initui() {
	mi.usricoimg = canvas.NewImageFromResource(theme.AccountIcon())
	mi.usricoimg.SetMinSize(fyne.NewSize(42, 42))
	mi.usricoimg.ScaleMode = canvas.ImageScaleFastest
	mi.usricoimg.FillMode = canvas.ImageFillContain

	mi.meicolab = widget.NewLabel("ICOm")
	mi.meicoimg = canvas.NewImageFromResource(theme.AccountIcon())
	mi.meicoimg.SetMinSize(fyne.NewSize(42, 42))
	mi.meicoimg.ScaleMode = canvas.ImageScaleFastest

	mi.usrnametobj = canvas.NewText("UNAME", theme.ForegroundColor())
	mi.usrnametobj.TextSize -= 3

	mi.channametobj = canvas.NewText("CHANAME", theme.ForegroundColor())
	mi.channametobj.TextSize -= 5

	mi.msgtmtobj = canvas.NewText("..........", theme.ForegroundColor())
	mi.msgtmtobj.TextSize -= 5
	mi.msgcctxt = widget.NewRichTextFromMarkdown("***CCCCCC****")
	mi.msgcctxt.Wrapping = fyne.TextWrapWord
	mi.reactlab = widget.NewLabel("GOODREACCC")

	mi.evtidtobj = canvas.NewText("============", theme.ForegroundColor())
	mi.evtidtobj.TextSize -= 5
	mi.upcntlbl = widget.NewLabel("upcnt")

	// sz := mi.msgcctxt.Size()
	// sz.Height += float32(mrand.Int() % 50)
	// mi.msgcctxt.Resize(sz)

	b1 := container.NewBorder(nil, nil, mi.usrnametobj, mi.msgtmtobj, mi.channametobj)
	b2 := container.NewVBox(widget.NewSeparator(), b1, mi.msgcctxt, container.NewBorder(nil, nil, mi.upcntlbl, mi.reactlab, mi.evtidtobj))

	// c := container.NewHBox(mi.usricoimg, b2, mi.meicolab)
	c := container.NewBorder(nil, nil, container.NewVBox(mi.usricoimg), mi.meicolab, b2)
	mi.containerui = &containerui{c: c, name: "messageitem"}

	if false {
		sz := mi.c.Size()           // always zero {0 0 }
		sz = mi.c.MinSize()         // {334.03125 112.296875}
		log.Println("mitmplsz", sz) // always zero {0 0}
	}
}
func (me *messageitem) checkhidden(hki *hookinfost, prevhki *hookinfost) {
	if prevhki == nil {
		return
	}
	behidden := false
	behidden = hki.Userident == prevhki.Userident

	if behidden {
		// me.usricoimg.Hidden = true
		// me.usricoimg.Hide()
		me.usricoimg.Translucency = 1.0
		me.usrnametobj.Color = theme.BackgroundColor()
		// me.usrnametobj.Hide()
		// me.usrnametobj.Hidden = true
		// me.usrnametobj.Text = ""
	}

}
func (me *messageitem) updateitemfn(lii widget.ListItemID, di binding.DataItem, co fyne.CanvasObject, hki *hookinfost, msgvbox *widget.List, prevhki *hookinfost) {
	// di is eventid
	// messagex := di.(binding.String)
	// message, err := messagex.Get()
	// gopp.ErrPrint(err, messagex)
	// log.Println(message, reflect.TypeOf(di), reflect.ValueOf(di), co)
	// ci := co.(*widget.Label)
	// _ = ci
	mi := co.(*messageitem)
	ci := mi
	oldsz := mi.Size()
	// hki, ok := me.mlcmap.Get(message)
	// gopp.FalsePrint(ok, "hki not found", message)

	// check  reupdate
	if mi.chksetupcnts(hki.Eventid) {
		return
	}

	mi.msgcctxt.ParseMarkdown(hki.Content)
	// log.Println("msgmdsegs", len(mi.msgcctxt.Segments), mi.msgcctxt.String(), hki.content)
	mi.usrnametobj.Text = hki.Seenuser
	channame := mtxchanmap[hki.Channel]
	mi.channametobj.Text = gopp.IfElseStr(channame == "", "chan???", channame)
	mi.msgtmtobj.Text = gopp.TimeToFmt1(time.UnixMilli(hki.Ctimems))[5:]
	mi.reactlab.SetText(fmt.Sprintf("react%d", mrand.Int()%1000))
	// endmsg := fmt.Sprintf("%s %s %s ...", gopp.SubStr(message, 8), hki.seenuser, gopp.SubStr(hki.content, 128))
	// ci.SetText(endmsg)
	// mi.msgcctxt.Refresh() // not work
	gopp.FalsePrint(oldsz == ci.Size(), oldsz, "=>", ci.Size()) // seem nochange
	// me.msgvbox.SetItemHeight(di, 12345)
	// log.Println("rtlstviewsize", ci.Size()) // {513.6094 112.296875}
	// {334.03125 112.296875}

	mi.evtidtobj.Text = gopp.SubStr(hki.Eventid, 22)

	mi.checkhidden(hki, prevhki)

	h := mi.msgcctxt.MinSize().Height
	h += mi.reactlab.MinSize().Height
	// h += mi.usrnamelab.MinSize().Height
	h += mi.usrnametobj.MinSize().Height
	// log.Println(ci.Size(), "but need", h)
	if h > ci.Size().Height {
		nh := (h + ci.Size().Height) / 2 // 经验值，似乎不错，对长文，短文，英文，中文,高度都合适
		// me.msgvbox.SetItemHeight(h)
		// log.Println("SetItemHeight", lii, ci.Size(), "=>", nh, h)
		msgvbox.SetItemHeight(lii, nh)
	}

}

// return is reupdate
func (me *messageitem) chksetupcnts(newevid string) bool {
	var oldrealupcnt, oldttlupcnt, newrealupcnt, newttlupcnt int
	txt := me.upcntlbl.Text // should be 123/456 format
	if strings.Contains(txt, "/") {
		fields := strings.Split(txt, "/")
		oldrealupcnt = gopp.MustInt(fields[0])
		oldttlupcnt = gopp.MustInt(fields[1])
	}
	newttlupcnt = oldttlupcnt + 1

	oldevid := me.evtidtobj.Text

	if strings.HasPrefix(newevid, oldevid) {
		// log.Println("No change, skip dup update", oldevid)
		newrealupcnt = oldrealupcnt
		me.upcntlbl.SetText(fmt.Sprintf("%d/%d", newrealupcnt, newttlupcnt))
		return true
	} else {
		newrealupcnt = oldrealupcnt + 1
		me.upcntlbl.SetText(fmt.Sprintf("%d/%d", newrealupcnt, newttlupcnt))
		return false
	}
}

// /////////////////
func main2() {
	a := app.NewWithID("io.fyne.demo")
	a.SetIcon(theme.FyneLogo())
	w := a.NewWindow("Fyne Demo")
	topWindow = w

	newItem := fyne.NewMenuItem("New", nil)
	otherItem := fyne.NewMenuItem("Other", nil)
	otherItem.ChildMenu = fyne.NewMenu("",
		fyne.NewMenuItem("Project", func() { fmt.Println("Menu New->Other->Project") }),
		fyne.NewMenuItem("Mail", func() { fmt.Println("Menu New->Other->Mail") }),
	)
	newItem.ChildMenu = fyne.NewMenu("",
		fyne.NewMenuItem("File", func() { fmt.Println("Menu New->File") }),
		fyne.NewMenuItem("Directory", func() { fmt.Println("Menu New->Directory") }),
		otherItem,
	)
	settingsItem := fyne.NewMenuItem("Settings", func() {
		w := a.NewWindow("Fyne Settings")
		w.SetContent(settings.NewSettings().LoadAppearanceScreen(w))
		w.Resize(fyne.NewSize(480, 480))
		w.Show()
	})

	cutItem := fyne.NewMenuItem("Cut", func() {
		shortcutFocused(&fyne.ShortcutCut{
			Clipboard: w.Clipboard(),
		}, w)
	})
	copyItem := fyne.NewMenuItem("Copy", func() {
		shortcutFocused(&fyne.ShortcutCopy{
			Clipboard: w.Clipboard(),
		}, w)
	})
	pasteItem := fyne.NewMenuItem("Paste", func() {
		shortcutFocused(&fyne.ShortcutPaste{
			Clipboard: w.Clipboard(),
		}, w)
	})
	findItem := fyne.NewMenuItem("Find", func() { fmt.Println("Menu Find") })

	helpMenu := fyne.NewMenu("Help",
		fyne.NewMenuItem("Documentation", func() {
			u, _ := url.Parse("https://developer.fyne.io")
			_ = a.OpenURL(u)
		}),
		fyne.NewMenuItem("Support", func() {
			u, _ := url.Parse("https://fyne.io/support/")
			_ = a.OpenURL(u)
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Sponsor", func() {
			u, _ := url.Parse("https://github.com/sponsors/fyne-io")
			_ = a.OpenURL(u)
		}))
	mainMenu := fyne.NewMainMenu(
		// a quit item will be appended to our first menu
		fyne.NewMenu("File", newItem, fyne.NewMenuItemSeparator(), settingsItem),
		fyne.NewMenu("Edit", cutItem, copyItem, pasteItem, fyne.NewMenuItemSeparator(), findItem),
		helpMenu,
	)
	w.SetMainMenu(mainMenu)
	w.SetMaster()

	content := container.NewMax()
	title := widget.NewLabel("Component name")
	intro := widget.NewLabel("An introduction would probably go\nhere, as well as a")
	intro.Wrapping = fyne.TextWrapWord
	setTutorial := func(t tutorials.Tutorial) {
		if fyne.CurrentDevice().IsMobile() {
			child := a.NewWindow(t.Title)
			topWindow = child
			child.SetContent(t.View(topWindow))
			child.Show()
			child.SetOnClosed(func() {
				topWindow = w
			})
			return
		}

		title.SetText(t.Title)
		intro.SetText(t.Intro)

		content.Objects = []fyne.CanvasObject{t.View(w)}
		content.Refresh()
	}

	tutorial := container.NewBorder(
		container.NewVBox(title, widget.NewSeparator(), intro), nil, nil, nil, content)
	if fyne.CurrentDevice().IsMobile() {
		w.SetContent(makeNav(setTutorial, false))
	} else {
		split := container.NewHSplit(makeNav(setTutorial, true), tutorial)
		split.Offset = 0.2
		w.SetContent(split)
	}
	w.Resize(fyne.NewSize(640, 460))
	w.ShowAndRun()
}
