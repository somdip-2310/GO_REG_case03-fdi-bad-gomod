package guiclish

import (
	"encoding/json"
	"fmt"
	"log"
	mrand "math/rand"
	"slices"
	"strings"
	"time"
	"unsafe"

	spjson "github.com/bitly/go-simplejson"
	"github.com/kitech/gopp"
	// "honnef.co/go/tools/functions"

	// "github.com/kitech/gopp/cgopp"

	"github.com/ebitengine/purego"
	_ "github.com/ebitengine/purego"
	// _ "github.com/kitech/gopp/cgopp"
	// _ "github.com/jupiterrider/ffi"
)

/*
 */
// import "C"

func keeppp() {
	// cgopp.Go2cBool(true)
}

type Cmdinfo struct {
	Cmd  string `json:",omitempty"` //`json:"cmd,omitempty"`
	Argc int    `json:",omitempty"` //`json:"argc,omitempty"`
	Argv []any  `json:",omitempty"` //`json:"argv,omitempty"`

	// default false
	// 通过 Retc>0 判断是否返回,不需要添加字段
	// Retful bool   `json:",omitempty"`
	Retc   int    `json:",omitempty"` //`json:"retc,omitempty"`
	Retv   []any  `json:",omitempty"` //`json:"retv,omitempty"`
	Dtime  string `json:",omitempty"` //`json:"dtime,omitempty"`
	Errmsg string `json:",omitempty"` //`json:"errmsg,omitempty"`
}

func (me *Cmdinfo) Retful() bool { return me.Retc > 0 || len(me.Retv) > 0 }

func nowtimerfc3389() string {
	return gopp.TimeRfc3389ms(time.Now())
}

var uiappcbfn = func(*Cmdinfo) {}

func SetUiappCbfn(f func(*Cmdinfo)) { uiappcbfn = f }

func InvokeProcessor(vx unsafe.Pointer, n usize) string {
	// v := (*ffiparam)(vx)
	// log.Println("invoke raw", vx, n, nowtimerfc3389())
	// reqdata := C.GoStringN(v.ptr, C.int(v.len))
	// reqdata := C.GoStringN((*C.char)(vx), C.int(n))
	reqdata := gopp.GoStringN(vx, int(n))
	// reqdata := ""
	if strings.Contains(reqdata, `"cmd":"remlog"`) {
		log.Println(reqdata, vx, nowtimerfc3389())
		return ""
	}

	go func() {
		rv, ok := asyncInvokeProcessor(reqdata)
		// todo 对于不需要返回值的就不要再发送了
		// todo 返回给uiapp层次
		if ok {
			EmitEventFrontRaw(rv)
		}
	}()
	return "Promis<String>"
}
func asyncInvokeProcessor(reqdata string) (string, bool) {
	// log.Println("reqdata txt", reqdata, nowtimerfc3389())

	cio, err := Invokecmdparse(reqdata)
	gopp.ErrPrint(err, reqdata)
	if err != nil {
		return gopp.JsonMarshalMust(&Cmdinfo{Errmsg: err.Error()}), true
	}
	cmdrun(cio)

	cio.Retc = len(cio.Retv)
	resp, err := json.Marshal(cio)
	gopp.ErrPrint(err, cio)
	log.Println("resp ready", len(resp), gopp.SubStr(string(resp), 66))
	// v.resp = C.CString(string(resp))
	// v.len2 = usize(len(resp))

	uiappcbfn(cio)

	return string(resp), cio.Retful()

	// log.Println("respobj", v)
}

func Invokecmdparse(jstr string) (*Cmdinfo, error) {
	var data = jstr

	// data := C.GoStringN(prm.ptr, C.int(prm.len))
	jso, err := spjson.NewJson([]byte(data))
	gopp.ErrPrint(err, jstr, jso != nil)
	if err != nil {
		return nil, err
	}

	// log.Println(jso.Get("cmd"), jso.Get("argc"), jso.Get("argv"))
	// log.Println(jso)
	cio := &Cmdinfo{}
	err = json.Unmarshal([]byte(data), cio)
	gopp.ErrPrint(err, jstr)
	// log.Println(cio)
	return cio, err
}
func cmdrun(cio *Cmdinfo) {
	var nowt = time.Now()
	switch cio.Cmd {
	case "cmd1":
		retval := fmt.Sprintf("cmd %s res %v", cio.Cmd, gopp.TimeRfc3389ms(nowt))
		cio.Retv = append(cio.Retv, retval)
	case "addnum":
		retval := 0
		for _, vx := range cio.Argv {
			// v := vx.(int)
			v := gopp.Toint(vx)
			retval += v
		}
		cio.Retv = append(cio.Retv, retval)
	case "remlog":
		log.Println(cio.Argv...)
		cio.Retv = append(cio.Retv, "OK")

	case "sendmsg":
		// cio.Retful = true
		sndmode := cio.Argv[0].(string)
		if slices.Contains([]string{"dftim", "gptcf", "cmd"}, sndmode) {
		}

		msg := cio.Argv[1].(string)
		var acc any
		jso, err := SendmsgGptcf(sndmode, msg)
		gopp.ErrPrint(err, cio.Argv...)
		if err != nil {
			acc = err.Error()
		} else {
			acc = jso
		}
		// todo add feditype=gptcf

		cio.Retv = append(cio.Retv, acc)

	case "loadmsg":
		// cio.Retful = true
		cond := cio.Argv[0].(string)
		locdb := Locdb()
		recs, err := locdb.Loadmsgs(cond)
		gopp.ErrPrint(err, cond)
		for i, rec := range recs {
			cio.Retv = append(cio.Retv, rec)
			gopp.GOUSED(i)
		}
	case "loadmorert":
		err := msglder.More(cio.Argv[0].(string))
		gopp.ErrPrint(err)
		if err != nil {
			cio.Errmsg = err.Error()
		}
	case "loadroom":
		// cio.Retful = true
		cond := cio.Argv[0].(string)
		locdb := Locdb()
		recs, err := locdb.Loadrooms(cond)
		gopp.ErrPrint(err, cond)
		for i, rec := range recs {
			// bcc, err := json.Marshal(rec)
			// gopp.ErrPrint(err, i)
			// cio.Retv = append(cio.Retv, string(bcc))
			cio.Retv = append(cio.Retv, rec)
			gopp.GOUSED(i)
		}
	case "listcfg":
		// cio.Retful = true
		caty := cio.Argv[0].(string)
		lines := OnFrontuiListcfg(caty)
		cio.Retv = gopp.Strs2IV(lines)
		// locdb := Locdb()
		// lines, err := locdb.Listcfg(caty)
		// gopp.ErrPrint(err)
		// for _, line := range lines {
		// 	cio.Retv = append(cio.Retv, line)
		// }
	case "getcfg":
		// cio.Retful = true
		name := cio.Argv[0].(string)
		caty := cio.Argv[1].(string)
		line := OnFrontuiGetcfg(name, caty)
		cio.Retv = append(cio.Retv, line)

	case "loginaccountline":
		// cio.Retful = true
		// srv,usr,pass,acctk
		// fields := strings.Split(cio.Argv[0].(string), ",")
		// msglder = MsgLoaderNew(fields[0], fields[1], fields[3])
		// go msglder.First()
		// go NonhttpThinmtxproc(fields[0], fields[1], fields[3])
		rv := OnFrontuiLoginAccountline(cio.Argv[0].(string))
		cio.Retv = append(cio.Retv, rv)

	// case "qmlAppEngineCreated":
	// 	OnFrontuiCreated()
	default:
		retval := fmt.Sprintf("cmd %s unsupport, %v", cio.Cmd, gopp.TimeRfc3389ms(nowt))
		cio.Retv = append(cio.Retv, retval)
	}
	cio.Dtime = time.Since(nowt).String()

	if false {
		log.Println(cio.Cmd, len(cio.Retv), cio.Retv, cio.Cmd)
	}
}

var _ = gopp.FakeRef(OnFrontuiCreated)

func OnFrontuiCreated() {
	// olnkp.checkonlineproc()
	time.AfterFunc(gopp.DurandMs(3, 5), olnkp.checkonlineproc)
}

var _ = gopp.FakeRef(OnFrontuiGetcfg)

func OnFrontuiGetcfg(name, caty string) string {

	locdb := Locdb()
	line, err := locdb.Getcfg(name, caty)
	gopp.ErrPrint(err, name, caty)

	return line
}

var _ = gopp.FakeRef(OnFrontuiListcfg)

func OnFrontuiListcfg(caty string) (lines []string) {
	locdb := Locdb()
	lines, err := locdb.Listcfg(caty)
	gopp.ErrPrint(err, caty)
	for _, line := range lines {
		lines = append(lines, line)
	}
	return
}

var _ = gopp.FakeRef(OnFrontuiLoginAccountline)

func OnFrontuiLoginAccountline(accline string) bool {
	fields := strings.Split(accline, ",")
	msglder = MsgLoaderNew(fields[0], fields[1], fields[3])
	return true
}

// ///// emit event to ts
var EmitEventFrontFunc voidptr    // func (voidptr)
var EmitEventFrontFuncName string // like "qtemitcallqml"

var frontfuncs = &FrontFuncs{}
type FrontFuncs struct {
	EmitEventFunc func(voidptr)
	EmitEventFuncName string
}

func RegisterEmitEventFrontFunc(fun func(voidptr), name string) {
	frontfuncs.EmitEventFunc = fun
	frontfuncs.EmitEventFuncName = name
}

func (f *FrontFuncs) call(data voidptr) {
	if f.EmitEventFunc!=nil {
		f.EmitEventFunc(data)
	}
	if EmitEventFrontFunc!=nil {
		gopp.FfiCall[int](EmitEventFrontFunc, data)
	}
}

func EmitEventFrontRaw(jstr string) {
	// gopp.FalsePrint(gopp.StrIsNilTail(&jstr), "oohmy gostr not nil tail", gopp.SubStr(jstr, 32))
	if EmitEventFrontFunc == nil {
		gopp.ZeroPrint(EmitEventFrontFuncName, "funcname empty")
		sym, err := purego.Dlsym(purego.RTLD_DEFAULT, EmitEventFrontFuncName)
		gopp.ErrPrint(err, EmitEventFrontFuncName)
		EmitEventFrontFunc = voidptr(sym)
	}
	gopp.NilPrint(EmitEventFrontFunc, "nil emit func", EmitEventFrontFuncName, jstr)
	scc4c := gopp.StrtoRefc(&jstr)
	gopp.GOUSED(scc4c)
	// cgopp.Litfficallg(EmitEventFrontFunc, voidptr(scc4c))
	frontfuncs.call(scc4c)
}

func EmitEventFront(cmd string, argv ...any) {
	cio := &Cmdinfo{}
	cio.Cmd = cmd
	cio.Argv = argv
	cio.Argc = len(cio.Argv)
	scc := gopp.JsonMarshalMust(cio)

	EmitEventFrontRaw(scc)
}
func Emitmsgtsrand() {
	cio := &Cmdinfo{}
	cio.Cmd = gopp.RandomStringPrintable(6)
	cio.Argv = append(cio.Argv, mrand.Int()%999, 55.5, 456, "789", gopp.RandStrHex(5))
	EmitEventFront(cio.Cmd, cio.Argv...)
}
