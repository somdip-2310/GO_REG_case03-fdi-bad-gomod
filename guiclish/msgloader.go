package guiclish

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
	cmap "github.com/orcaman/concurrent-map/v2"

	// todo mautrix v0.19
	mautx "maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	mtxid "maunium.net/go/mautrix/id"

	// "maunium.net/go/mautrix/event"
	// "maunium.net/go/mautrix/id"

	// "github.com/brahma-adshonor/gohook"
	// "github.com/fengyoulin/hookingo"
	// "bou.ke/monkey"

	"github.com/brahma-adshonor/gohook"
	// "github.com/bits-and-blooms/bloom/v3"
	bloom "github.com/bits-and-blooms/bloom/v3"
)

// history loader
// 自动检测是加载本地，或者加载远程
// 检测机制如下：
type MsgLoader struct {
	srv, usr, acctk string

	cli   *mautx.Client // used to sendmsg or get info
	cnter int

	isolnloading atomic.Bool // maybe/about 10sec

	globlefirst    bool
	isolnfirstmore bool

	fullsync_lasttime  time.Time // 超时重新fullsync
	fullsync_nextbatch string

	// roomsync_nextbatchs cmap.ConcurrentMap[string, batchpair] // roomid=>batch

	roomsync_batchmetas cmap.ConcurrentMap[string, *roombatchmetas] // roomid=>batch

	localload_nextbatch int64
	locload_pageno      int // 本地不分群组？？？
}
type roombatchmetas struct {
	roomid          string
	locloaded       bool        // ???
	batchs          []batchpair // TODO 顺序，按照时间从小到大
	realend         bool        // 线上是否没有更多了，已经达到最小的消息了
	olnbatch_merged bool        // 如果在线batch能够与本地的merge，则后续直接加载本地缓存即可
	lastoln_msgcnt  int
	lastoln_pullts  time.Time
	locload_pageno  int

	roomobj *RoomsTable // for room name
}
type batchpair struct {
	Start string
	End   string

	Startbvo *batchvalue
	Endbvo   *batchvalue
}

func batchpairnew(start, end string) batchpair {
	o := batchpair{}
	o.Start = start
	o.End = end
	o.Startbvo = batchvaluenew(start)
	o.Endbvo = batchvaluenew(end)

	return o
}

// https://github.com/matrix-org/synapse/blob/be65a8ec0195955c15fdb179c9158b187638e39a/synapse/types/__init__.py#L822
// https://github.com/matrix-org/synapse/blob/be65a8ec0195955c15fdb179c9158b187638e39a/synapse/types/__init__.py#L513
type batchvalue struct {
	IsHistoricToken bool // start with 't'
	IsLiveToken     bool // start with 's'
	IsLiveToken3    bool // start with 'm'

	Origin string

	// for historic token
	Depth     int64
	Streampos int64

	// for live token
	RoomKey0                 string // RoomStreamToken
	PresenceKey1             string //
	TypingKey2               string //
	ReceiptKey3              string //
	AccountDataKey4          string //
	PushRulesKey5            string //
	ToDeivceKey6             string //
	DeviceLstKey7            string //
	GroupsKey8               string //
	UnpartialStatedRoomsKey9 string //
}

func batchvaluenew(bv string) *batchvalue {
	a := strings.Split(bv, "_")
	// log.Println(len(a), a, bv)
	o := &batchvalue{}
	// log.Println(len(a), a, bv)
	o.RoomKey0, o.PresenceKey1 = a[0], a[1]
	o.TypingKey2 = a[2]
	o.ReceiptKey3 = a[3]
	o.AccountDataKey4 = a[4]
	o.PushRulesKey5 = a[5]
	o.ToDeivceKey6 = a[6]
	o.DeviceLstKey7 = a[7]
	o.GroupsKey8 = a[8]
	o.UnpartialStatedRoomsKey9 = a[9]

	o.IsHistoricToken = strings.HasPrefix(bv, "t")
	o.IsLiveToken = strings.HasPrefix(bv, "s")
	o.IsLiveToken3 = strings.HasPrefix(bv, "m")
	o.Origin = bv
	if o.IsHistoricToken {
		segs := strings.Split(o.RoomKey0[1:], "-")
		o.Depth = gopp.MustInt64(segs[0])
		o.Streampos = gopp.MustInt64(segs[1])
	}

	return o
}

// todo 这个比较需要实现，字符串比较完全不可行
func (me *batchpair) startin(that *batchpair) int {
	if me.Start == that.Start {
		return 2
	}
	if me.Start == that.End {
		return 0
	} else if me.Start > that.End {
		return 1
	} else {
		return -1
	}
}

// 目前只支持 Historic Token 类型的 batch
// 不知道是不是适用 Live Token 的
func (me *batchpair) startin2(that *batchpair) int {
	// 完全相同
	if me.Start == that.Start {
		return 2
	}

	if me.Startbvo.Depth >= that.Endbvo.Depth &&
		me.Startbvo.Depth <= that.Startbvo.Depth &&
		me.Startbvo.Streampos >= that.Endbvo.Streampos &&
		me.Startbvo.Streampos <= that.Startbvo.Streampos {
		return 1
	}
	return -1
}
// 好像只比较depth第一项就可以
// me 整体更旧一些
func (me *batchpair) startin3(that *batchpair) int {
	// 完全相同
	if me.Start == that.Start {
		return 2
	}

	if me.Startbvo.Depth+1 >= that.Endbvo.Depth &&
		me.Startbvo.Depth <= that.Startbvo.Depth  {
		return 1
	}
	return -1
}

func (me *batchpair) Cfgname() string {
	return fmt.Sprintf("roomsync_nextbatch,%d", gopp.Crc64Str(me.Start+me.End))
}
func (me *batchpair) Cfgvalue(roomid string) string {
	return fmt.Sprintf("%s,%s,%s", roomid, me.Start, me.End)
}

var msglder *MsgLoader

func Msglder() *MsgLoader { return msglder }

const msglderCatyname = "mtxmsgloader"
const msglderSepchar = ","
const msglderPagenum = 21 // 31 // 21, default 10

func MsgLoaderNew(srv, usr, acctk string) *MsgLoader {
	me := &MsgLoader{}
	me.globlefirst = true
	me.isolnfirstmore = true
	// me.roomsync_nextbatchs = cmap.New[batchpair]()
	me.roomsync_batchmetas = cmap.New[*roombatchmetas]()

	me.srv, me.usr, me.acctk = srv, usr, acctk
	cli, err := mtxclientnew(srv, usr, acctk)
	gopp.ErrPrint(err)
	me.cli = cli

	mtxsetevtcb(cli)
	cli.RequestHook = me.onRequest
	cli.ResponseHook = me.onResponse // 果然是出错的时候不调用

	if true {
		// oldfn = cli.LogRequestDone
		// android上竟然能执行，但是执行到被替换方法时crash
		//  Fatal signal 4 (SIGILL), code 1 (ILL_ILLOPC), fault addr 0x70779ba920
		// 也许是不支持armcpu
		// gohook.setPageWritable panic: permission denied
		if false {
			err = gohook.HookMethod(cli, "LogRequestDone", MtxClientLogRequestDone, MtxClientLogRequestDone2)
			gopp.ErrPrint(err)
		}
	} else {
		if true {
			// android compile error
			// permission denied!!!
			// hp, err := hookingo.Apply(cli.LogRequestDone, MtxClientLogRequestDone)
			// gopp.ErrPrint(err, hp)
		} else {
			// android compile error
			// panic: permission denied
			// monkey.Patch(fmt.Println, func(a ...interface{}) (n int, err error) {
			// 	s := make([]interface{}, len(a))
			// 	for i, v := range a {
			// 		s[i] = strings.Replace(fmt.Sprint(v), "hell", "*bleep*", -1)
			// 	}
			// 	return fmt.Fprintln(os.Stdout, s...)
			// })
			// fmt.Println("what the hell?") // what the *bleep*?
		}
	}

	return me
}



// for hook
var oldfn func(cli *mautx.Client, req *http.Request, resp *http.Response, err error, handlerErr error, contentLength int, duration time.Duration)

func MtxClientLogRequestDone(cli *mautx.Client, req *http.Request, resp *http.Response, err error, handlerErr error, contentLength int, duration time.Duration) {
	log.Println("hehee", err, contentLength, duration)
}

func MtxClientLogRequestDone2(cli *mautx.Client, req *http.Request, resp *http.Response, err error, handlerErr error, contentLength int, duration time.Duration) {
	log.Println("hehee", err, contentLength, duration)
}

// with upload/download length
// a0: start/end
// a1: up/down length
var netreqnotice = func(start bool, dlen int, requrl string, dtonly bool) {}

func SetNetreqNotecb(f func(bool, int, string, bool)) { netreqnotice = f }

func (me *MsgLoader) onRequest(req *http.Request) {
	// log.Println("mtxreq", req.URL.String(), req.Header)
	netreqnotice(true, len(fmt.Sprintf("%v", req.Header)), req.URL.String(), false)
}
func (me *MsgLoader) onResponse(req *http.Request, resp *http.Response, dur time.Duration) {
	// todo cclen 可能没有设置
	// log.Println("mtxrespok", req.URL.String(), resp.StatusCode, resp.ContentLength)
	// gopp.TruePrint(resp.ContentLength <= 0, "cannot get length", resp.ContentLength, req.URL.String())
	netreqnotice(false, int(resp.ContentLength)+len(fmt.Sprintf("%v", resp.Header)), "", false)
	if resp.ContentLength <= 0 {
		tr := gopp.HtrespTeerNew(resp.Body, func(b []byte) (int, error) {
			// if false {
			netreqnotice(false, len(b), "", true)
			// }
			return len(b), nil
		})
		resp.Body = tr
	}
}

// fix mautrix lib not callback when error
func (me *MsgLoader) onRespError(dur time.Duration) {
	// todo cclen 可能没有设置
	// log.Println("mtxresperr")
	netreqnotice(false, 0, "", false)
}

func (me *MsgLoader) fulluid() string {
	return fmt.Sprintf("@%s:%s", me.usr, me.srv)
}

func (me *MsgLoader) IsolnLoading() bool {
	return me.isolnloading.Load()
}

// 状态机：
/*
传入参数，
roomid: string, 可以不传
newest: bool,

要考虑的参数，
isfirst:
isoffline: 是否在线
olnbatch_merged: 最新的线上拉取是否能够合并
len(batchs): roombatchs是否多与1条，是否有gap

状态处理函数：
loadoffline()
onlinefirst()
onlineolder()

*/
//

// roomidstr empty when first
func (me *MsgLoader) More(roomid string) error {
	gopp.NilPrint(me, "wtf nil this, maybe not login", roomid)
	if me == nil {
		return fmt.Errorf("wtf nil this, maybe not login %s", roomid)
	}

	var err error
	if me.isolnfirstmore && olnkp.isoffline {
		olnkp.checkonlineonce()
		log.Println("isoffline", olnkp.isoffline)
	}
	if me.globlefirst {
		me.globlefirst = false
		me.loadsyncmetas()
	}
	if olnkp.isoffline {
		msgcnt, err2 := me.offlineMore(roomid)
		err = err2
		if err == nil && msgcnt == 0 {
			log.Println("Maybe need switch online mode", roomid)
			if true {
				// err = me.olnmessages(roomid, true)
			}
		}
	} else {

		err = me.onlineMore(roomid)
		// me.isolnfirstmore = false
	}
	return err
}

// 按照roomid，或者所有room，加载本地缓存消息记录
// 出错，msgcnt=-1，忽略该值
func (me *MsgLoader) offlineMore(roomid string) (msgcnt int, err error) {
	// me.loadsyncmetas()
	db := Locdb()
	var condstr string
	if gopp.Empty(roomid) {
		condstr = fmt.Sprintf("1=1 and disabled=0 order by mtimems desc limit %d offset %d", msglderPagenum*3, me.locload_pageno*msglderPagenum*3)
		me.locload_pageno++
	} else {
		btmeta, ok := me.roomsync_batchmetas.Get(roomid)
		gopp.FalsePrint(ok, "ooh not found meta", roomid)
		condstr = fmt.Sprintf("roomid='%s' and disabled=0 order by mtimems desc limit %d offset %d", roomid, msglderPagenum*3, btmeta.locload_pageno*msglderPagenum*3)
		btmeta.locload_pageno++
	}
	msgs, err := db.Loadmsgs(condstr)
	gopp.ErrPrint(err, roomid, condstr)
	if err != nil {
		return -1, err
	}

	for _, msgo := range msgs {
		if me.localload_nextbatch == 0 ||
			(me.localload_nextbatch > 0 && msgo.Mtimems < me.localload_nextbatch) {
			me.localload_nextbatch = msgo.Mtimems
		}
	}
	log.Println("loaded localdb msgs", len(msgs), roomid, me.localload_nextbatch)
	for i, msgo := range msgs {
		mtxevtcbfn(nil, msgo, false, i < len(msgs)-1)
	}

	return len(msgs), nil
}
func (me *MsgLoader) onlineMore(roomid string) error {
	// defer func() { me.cnter += 1 }()
	me.cnter++

	isfirst := me.isolnfirstmore
	since := me.fullsync_nextbatch
	log.Println("olnsyncmode", isfirst, since, me.cnter, roomid)

	if isfirst {
		// me.loadsyncmetas()
		err := me.onlinefirst()
		gopp.ErrPrint(err)
		if err != nil {
			return err
		}
		me.isolnfirstmore = false
	} else {
		resyncdur := Secondof(3 * 60) // todo 怎么定义这个值，可能通过设置
		pastdur := time.Since(me.fullsync_lasttime)
		if pastdur > resyncdur {
			log.Println("Mabybe refullsync bc timeout", pastdur, "setted", resyncdur)
			me.onlinefirst()
			return nil
		}
		gopp.ZeroPrint(roomid, "need roomid after first load", me.cnter)
		if strings.HasPrefix(roomid, "!") {
			me.olnmessages(roomid, false)
		} else {
			// 当roomid为空时，或者可以加载所有已知群组的消息？
			loadlocs := []string{}
			for _, roomid = range me.roomsync_batchmetas.Keys() {
				btmeta, _ := me.roomsync_batchmetas.Get(roomid)
				gopp.NilPrint(btmeta, "wtf", roomid)
				if btmeta == nil {
					continue
				}
				if btmeta.olnbatch_merged {
					// log.Println("should load locdb", roomid, btmeta.lastoln_msgcnt)
					loadlocs = append(loadlocs, roomid, gopp.ToStr(btmeta.lastoln_msgcnt))
					me.offlineMore(roomid)
				} else {
					me.olnmessages(roomid, false)
				}
			}
			if len(loadlocs) > 0 {
				gopp.Println("should load locdb", len(loadlocs), loadlocs)
			}
		}
	}
	return nil
}

// 拉取账号级最新数据
func (me *MsgLoader) onlinefirst() error {
	cli := me.cli

	var btime = time.Now()
	// Query parameter 'set_presence' must be one of ['unavailable', 'online', 'offline']
	since := me.fullsync_nextbatch
	fullst := me.isolnfirstmore || gopp.RandNum(0, 5) == 3 // first or rate 1/5
	resp, err := cli.SyncRequest(context.TODO(), 50, since, "", fullst, event.Presence("online"))
	gopp.ErrPrint(err, time.Since(btime))
	if err != nil {
		me.onRespError(time.Since(btime))
		// todo if timeout, retry fullstate=false
		if gopp.ErrHave(err, "deadline exceeded", "timeout", "timedout") {
			btime = time.Now()
			resp, err = cli.SyncRequest(context.TODO(), 30, since, "", false, event.Presence("online"))
			gopp.ErrPrint(err, time.Since(btime))
			if err != nil {
				me.onRespError(time.Since(btime))
			}
		}
		if err != nil {
			return err
		}
	}
	me.fullsync_lasttime = time.Now()
	log.Println(resp.NextBatch, time.Since(btime))
	log.Println(resp.Rooms, time.Since(btime))
	log.Println(resp.DeviceLists, time.Since(btime))
	log.Println(resp.AccountData, time.Since(btime))
	me.fullsync_nextbatch = resp.NextBatch
	cfgname := fmt.Sprintf("fullsync_nextbatch,%s", me.fulluid())
	err = Locdb().Addsetcfg(cfgname, resp.NextBatch, msglderCatyname)
	gopp.ErrPrint(err)

	for i, e := range resp.AccountData.Events {
		log.Println(i, e.ID, e.Type)
		btime = time.Now()
		hkt := mtxevent2hooktask(e)
		if mtxevtcbfn != nil && hkt != nil {
			mtxevtcbfn(hkt, nil, true, i < len(resp.AccountData.Events)-1)
		}

	}

	// log.Println(len(resp.Rooms.Join), len(resp.Rooms.Invite), len(resp.Rooms.Leave), len(resp.Rooms.Knock))
	me.parseolnresp(resp)

	var roomids = map[string]int{}
	for roomid, _ := range resp.Rooms.Join {
		roomids[roomid.String()] = 1
	}
	log.Println("loading rooms", len(roomids), "...")
	// todo 群多的时候就难搞了，比如超过50个。。。
	for roomid, _ := range roomids {
		err = me.olnmessages(roomid, false)
		// gopp.ErrPrint(err, roomi)
	}

	return err
}

// *FediUser
var tmpusrobjpool2 = sync.Pool{New: func() any { return &FediUser{} }}

// *FediAccountst
var tmpusrobjpool1 = sync.Pool{New: func() any { return &fedcom.FediAccountst{} }}

// 1.2M=100,0000
var blmusrflt = bloom.NewWithEstimates(1_000_000, 0.01)
var hsusrflt = gopp.NewDeduper(128)

// parse fullsync response
func (me *MsgLoader) parseolnresp(resp *mautx.RespSync, roomid ...string) error {
	var err error
	var joincnt, evtcnt, carecnt int
	var blmfltmoded = false
	var uos []*fedcom.FediAccountst
	joincnt = len(resp.Rooms.Join)
	for roomid, x := range resp.Rooms.Join {
		bcc, err := json.Marshal(x)
		gopp.ErrPrint(err, string(bcc))
		// known user put db
		stevts := x.State.Events
		evtcnt += len(stevts)
		for i, evt := range stevts {
			_ = i
			// bcc, err := json.Marshal(evt)
			// log.Println(err, i, evt.Type, string(bcc))
			if evt.Content.Parsed == nil {
				err = evt.Content.ParseRaw(evt.Type)
				gopp.ErrPrint(err, evt.Content)
			}

			switch evt.Type.String() {
			case "m.room.name":
				ev2 := evt.Content.AsRoomName()
				romtb := RoomsTable{}
				romtb.Feditype = fedcom.FediTypeMatrix
				romtb.Roomid = roomid.String()
				romtb.Roomname = ev2.Name
				romtb.Creator = evt.Sender.String()
				romtb.Ctimems = evt.Timestamp
				romtb.Mtimems = evt.Timestamp
				log.Printf("%+#v\n", romtb)
				// todo update dbtable
				// 添加到ui列表，或者加载元数据
				mtxroomcbfn(&romtb)

			case "m.room.topic":
				ev2 := evt.Content.AsTopic()
				acc := fedcom.FediAccountst{}
				acc.Desc = ev2.Topic
				log.Println(acc)

			case "m.room.member":
				// {"state_key":"","sender":"@server:matrix.org","type":"m.room.name","origin_server_ts":1555443689239,"event_id":"$1555443689149850OYlTp:matrix.org","content":{"name":"System Alerts"},"unsigned":{"age":165663712049}}
				// log.Println(evt.Sender, evt.Content)

				// ok1 := hsusrflt.Isdup(evt.Sender.String())
				ok1 := false
				ok2 := blmusrflt.TestOrAddString(evt.Sender.String())
				if ok1 != ok2 {
					// gopp.Warn("Wow not same", ok1, ok2, evt.Sender)
				}
				if ok2 {
					// gopp.Trace("maybe existed blmflt", evt.Sender, blmusrflt.K())
					break
				}
				blmfltmoded = true

				// acc := fedcom.FediAccountst{}
				acc := tmpusrobjpool1.Get().(*fedcom.FediAccountst)
				defer tmpusrobjpool1.Put(gopp.ZeroStfields(acc))

				acc.Type = fedcom.FediTypeMatrix
				acc.Ident = evt.Sender.String()
				acc.Desc = evt.Sender.String()
				idx := strings.Index(acc.Desc, ":") // @user:host
				acc.Name = acc.Desc[1:idx]
				acc.Site = acc.Desc[idx+1:]
				ev2 := evt.Content.AsMember()
				// ev3 := evt.Content
				// log.Println(ev2, evt.Content.Parsed, reflect.TypeOf(evt.Content.Parsed))
				if ev2.Membership == "join" {
				} else if ev2.Membership == "leave" {
				}
				acc.Nick = ev2.Displayname
				acc.Iconurl = string(ev2.AvatarURL)
				if false {
					log.Printf("%+#v\n", acc)
				}

				uos = append(uos, acc)
				if len(uos) >= 100 {
					gopp.Info("save db new users", len(uos), evtcnt, carecnt)
					err = Locdb().AddUsers(uos)
					gopp.ErrPrint(err, acc)
					uos = uos[:0]
				}
				// err = Locdb().AddUser2(acc)
				// gopp.ErrPrint(err, acc)

				// todo save db

			default:
				carecnt++
				log.Println("Nocat", evt.Type, evt.Sender, evt.Content)
			}
		}
	}
	// todo how handle other rooms, Rooms.{Invite,Leave,Knock}
	gopp.TruePrint(evtcnt > 123, "wow so many events", evtcnt, joincnt, carecnt, roomid)
	if len(uos) >= 100 {
		gopp.Info("save db new users", len(uos), evtcnt, carecnt)
		err = Locdb().AddUsers(uos)
		gopp.ErrPrint(err, "last")
		uos = uos[:0]
	}
	if blmfltmoded {
		var buf bytes.Buffer
		blmusrflt.WriteTo(&buf)
		gopp.SafeWriteFile("blmflt.mtxmembers.dat", buf.Bytes(), os.ModePerm)
	}
	if evtcnt > 9999 {
		fp, err := os.Create("bigfile.json")
		gopp.ErrPrint(err)
		defer fp.Close()
		je := json.NewEncoder(fp)
		err = je.Encode(resp)
		gopp.ErrPrint(err)
	}

	return err
}

// 拉取batchs最新一条之后的gap空洞区
func (me *MsgLoader) MoreOnlineOlder() error {
	cli := me.cli

	var btime = time.Now()
	_, _ = cli, btime

	var roomid string
	// 当roomid为空时，或者可以加载所有已知群组的消息？
	loadlocs := []string{}
	for _, roomid = range me.roomsync_batchmetas.Keys() {
		btmeta, _ := me.roomsync_batchmetas.Get(roomid)
		if len(btmeta.batchs) > 1 {
			me.olnmessages(roomid, true)
		} else {
			log.Println("batchs <= 1, noload more", roomid)
		}
	}
	if len(loadlocs) > 0 {
		gopp.Println("should load locdb", len(loadlocs), loadlocs)
	}

	// olnmessages(roomid, true)

	return nil
}

// todo
// LastofG[string](vx)
func LastofGv[T any](vx []T) (rv T) {
	// var s string = LastofG([]string{}) // cannot infer VT
	if len(vx) > 0 {
		return vx[len(vx)-1]
	}
	return
}
func LastofGm[T any](vx map[any]T) (rv T) {
	// var s string = LastofG([]string{}) // cannot infer VT
	if len(vx) > 0 {
		for _, v := range vx {
			rv = v
			return
		}
	}
	return
}

// todo
// LastofG[string](vx)
func LastofG[VT any, T map[any]VT | []VT | string](vx T) (rv VT) {
	// var s string = LastofG([]string{}) // cannot infer VT

	return
}

// roomid 不能为空，必须有效
// oldest=false, 加载现在之前到本地缓存最新记录位置
// oldest=true, 加载本地缓存最小记录位置之前的数据，
func (me *MsgLoader) olnmessages(roomid string, older bool) error {
	cli := me.cli

	me.isolnloading.Store(true)
	defer me.isolnloading.Store(false)

	// 该函数的区间永远是半开的，或者全开，也就是frombt和tobt有一个为空，或者都为空
	var frombt = ""
	var tobt = ""
	var ftdir = mautx.DirectionBackward // fetch direction
	var ftdirstr = gopp.IfElse2(ftdir == mautx.DirectionBackward, "<=", "=>")

	btmeta, ok := me.roomsync_batchmetas.Get(roomid)
	// btpair, ok := me.roomsync_nextbatchs.Get(roomid)
	if ok && len(btmeta.batchs) > 0 {
		// btpair0 := gopp.Firstof(btmeta.batchs).I.(batchpair)
		btpairz := LastofGv(btmeta.batchs)
		if older {
			// frombt = btpair0.End
			frombt = btpairz.End
		} else {
			tobt = btpairz.Start
		}
	} else {

	}
	gopp.TruePrint(frombt == "" && tobt == "", "No old btmeta of room", roomid)

	var btime = time.Now()
	roomido := mtxid.RoomID(roomid)
	log.Println("Get room msgs...", roomid, "older", older, "[", tobt, ftdirstr, frombt, "]")
	resp, err := cli.Messages(context.TODO(), roomido, frombt, tobt, ftdir, nil, msglderPagenum)
	gopp.ErrPrint(err, roomid, time.Since(btime))
	if err != nil {
		me.onRespError(time.Since(btime))
		return err
	}
	if true {
		log.Println(roomid, len(resp.State), len(resp.Chunk), time.Since(btime), "[", resp.End, ftdirstr, resp.Start, "]")
	}
	if gopp.Empty(resp.End) {
		// no more???
		log.Println("Resp no end, using ours", tobt, roomid)
		resp.End = tobt
	}
	// me.roomsync_nextbatchs.Set(roomid, batchpairnew(resp.Start, resp.End))

	// todo 这里不能直接更新，要涉及区间重叠检测，区间重叠合并。如果没有重叠，还要考虑存储带GAP的多条记录。
	cfgname := fmt.Sprintf("roomsync_nextbatch,%d", gopp.Crc64Str(resp.Start+resp.End))
	cfgvalue := fmt.Sprintf("%s,%s,%s", roomid, resp.Start, resp.End)
	err = Locdb().Addcfg(cfgname, cfgvalue, msglderCatyname)
	gopp.ErrPrint(err, cfgname, cfgvalue)
	if err != nil {
		return err
	}
	if btmeta == nil {
		btmeta = &roombatchmetas{}
	}
	btmeta.lastoln_msgcnt = len(resp.Chunk)
	btmeta.lastoln_pullts = time.Now()

	var btimems = btime.UnixMilli()
	var etimems int64
	for i, e := range resp.Chunk {
		if false {
			log.Println(i, e.ID)
		}
		hkt := mtxevent2hooktask(e)
		// gopp.TruePrint(hkt == nil || hkt.Hki == nil, "wtf", roomid) // maybe nocat event
		if hkt == nil || hkt.Hki == nil {
			continue
		}
		if mtxevtcbfn != nil && hkt != nil {
			mtxevtcbfn(hkt, nil, true, i < len(resp.Chunk)-1)
		}
		if hkt != nil {
			err = Locdb().Addmsg(hkt.Hki)
		}
		etimems = gopp.IfElse2(hkt.Hki.Mtimems > etimems, hkt.Hki.Mtimems, etimems)
		btimems = gopp.IfElse2(hkt.Hki.Mtimems < btimems, hkt.Hki.Mtimems, btimems)
	}
	log.Println("TimeRange", time.UnixMilli(btimems), time.UnixMilli(etimems), roomid, older)
	for i, e := range resp.State {
		log.Println(i, e.ID, e.Type)
	}
	if resp.Start == "" || resp.End == "" {
		log.Println(resp.Start, resp.End, roomid, cfgname, cfgvalue, len(resp.Chunk))
	}
	/////
	btpair2 := batchpairnew(resp.Start, resp.End)
	if older {
		mrged := me.mergesyncmeta(roomid, btpair2)
		log.Println("TODO, merge older", mrged)
	} else {
		mrged := me.mergesyncmeta(roomid, btpair2)
		if mrged { // 检查一下不要从true修改为false了
			btmeta.olnbatch_merged = mrged
		}
	}
	// me.addsyncmeta(roomid, btpair2)
	return nil
}

// 如果merge成功，表示后续直接加载本地存储即可
func (me *MsgLoader) mergesyncmeta(roomid string, btpair batchpair) (batchmerged bool) {
	db := Locdb()
	meta, ok := me.roomsync_batchmetas.Get(roomid)
	// gopp.FalsePrint(ok, "must have but none,", roomid)
	if !ok {
		me.addsyncmeta(roomid, btpair)
		return
	} else {
		var mgidxs []int
		canmerge := -1
		cmpval := -2
		for i, btpo := range meta.batchs {
			cmpval = btpo.startin3(&btpair)
			switch cmpval {
			case 1:
				// log.Println("maybe mergeable batch section???", i, btpo.Start, "in",
				// btpair.End, btpair.Start)
				canmerge = i
				mgidxs = append(mgidxs, i)
			case 2:
				// log.Println("must mergeable batch section???", i, btpo.Start, "in",
				// btpair.End, btpair.Start)
				canmerge = i
				mgidxs = append(mgidxs, i)
			default:
				// log.Println("not mergeable", i, cmpval)
			}
		}

		if canmerge >= 0 {
			var newbtpair batchpair
			newbtpair.Start = btpair.Start
			newbtpair.Startbvo = btpair.Startbvo
			log.Println("To mridxs", mgidxs, len(mgidxs), "in", len(meta.batchs), roomid)
			for _, idx := range mgidxs {
				btpo := meta.batchs[idx]
				// log.Println("maybe mergeable batch section???", canmerge, cmpval, btpo.Start, "in",
				// btpair.End, btpair.Start)
				newbtpair.End = btpo.End
				newbtpair.Endbvo = btpo.Endbvo
				break
			}
			// locdb delete old
			// locdb insert merged one
			for _, idx := range mgidxs {
				if idx >= len(meta.batchs) {
					break
				}
				btpo := meta.batchs[idx]
				cfgname := fmt.Sprintf("roomsync_nextbatch,%d", gopp.Crc64Str(btpo.Start+btpo.End))
				err := db.Delcfg(cfgname, msglderCatyname)
				gopp.ErrPrint(err, cfgname, msglderCatyname)
			}
			slices.Reverse(mgidxs)
			for _, idx := range mgidxs {
				if idx >= len(meta.batchs)-1 {
					break
				}
				meta.batchs = slices.Delete(meta.batchs, idx, idx+1)
			}
			me.addsyncmeta(roomid, newbtpair)
			cfgname := fmt.Sprintf("roomsync_nextbatch,%d", gopp.Crc64Str(newbtpair.Start+newbtpair.End))
			cfgvalue := fmt.Sprintf("%s,%s,%s", roomid, newbtpair.Start, newbtpair.End)
			err := db.Addcfg(cfgname, cfgvalue, msglderCatyname)
			gopp.ErrPrint(err, newbtpair)
			if gopp.ErrHave(err, "UNIQUE constraint failed") {
				// 为什么已经存在了，什么时候存入的
			}
			batchmerged = true
		} else {
			meta0 := gopp.FirstofGv(meta.batchs)
			log.Println("cannot merge, just addit", len(meta.batchs), btpair.End, btpair.Start, "vs.", meta0.End, meta0.Start)
			me.addsyncmeta(roomid, btpair)
		}
	}
	return
}

func (me *MsgLoader) addsyncmeta(roomid string, btpair batchpair) {
	if btpair.Startbvo.Depth == btpair.Endbvo.Depth {
		return
	}
	v, ok := me.roomsync_batchmetas.Get(roomid)
	if !ok {
		v = &roombatchmetas{}
		v.locloaded = true
		me.roomsync_batchmetas.Set(roomid, v)
	}
	v.batchs = append(v.batchs, btpair)
}

// 只执行一次
func (me *MsgLoader) loadsyncmetas() {
	if me.fullsync_nextbatch != "" {
		log.Println("Maybe already loaded???", me.fullsync_nextbatch, me.roomsync_batchmetas.Count())
	}

	db := Locdb()
	btime := time.Now()
	names, values, err := db.Listcfg2(msglderCatyname)
	etime := time.Now()
	gopp.ErrPrint(err)
	gopp.GOUSED(names, values)
	groupbys := map[string]int{}
	for i, value := range values {
		name := names[i]
		if strings.HasPrefix(name, "fullsync") {
			me.fullsync_nextbatch = value
			continue
		}
		// roomsync_nextbatch...
		fields := strings.Split(value, ",")
		if len(fields) != 3 {
			log.Println("wtf", i, len(names), fields, name)
			continue
		}
		if fields[0] == "" || fields[1] == "" || fields[2] == "" {
			log.Println(len(fields), fields, value)
			continue
		}
		// roomid,start,end

		roomid, startbt, endbt := fields[0], fields[1], fields[2]
		items := groupbys[roomid]
		items += 1
		groupbys[roomid]=items
		if items > 160 {
			continue
		}
		me.addsyncmeta(roomid, batchpairnew(startbt, endbt))
	}
	log.Println("sync meta loaded", len(values), etime.Sub(btime), time.Since(etime))
	// sync meta loaded 83801 1.606751248s 195.148537ms
}

func (me *MsgLoader) CalcSyncmetas() int {
	if me == nil {
		return -1
	}
	totlen := 0

	keys := me.roomsync_batchmetas.Keys()
	for _, key := range keys {
		val, ok := me.roomsync_batchmetas.Get(key)
		if !ok {
			continue
		}
		totlen += gopp.CalcMemlen(val)
	}

	return totlen
}

func mtxsetevtcb(client *mautx.Client) {
	syncer := client.Syncer.(*mautx.DefaultSyncer)
	syncer.OnEventType(event.EventMessage, func(ctx context.Context, evt *event.Event) {
		mtxrcvcnt++
		humants := time.UnixMilli(evt.Timestamp).Format(fedcom.Rfc3339DatemsFmtStr)
		_ = humants
		// log.Println(rcvcnt, evt.ID, lastRoomID, evt.Type, evt.Sender, evt.Timestamp, humants)

		hkt := mtxevent2hooktask(evt)

		if mtxevtcbfn != nil {
			mtxevtcbfn(hkt, nil, true, false)
		}

		//rl.SetPrompt(fmt.Sprintf("%s> ", lastRoomID))
		// log.Info().
		// 	Str("sender", evt.Sender.String()).
		// 	Str("type", evt.Type.String()).
		// 	Str("id", evt.ID.String()).
		// 	Str("body", evt.Content.AsMessage().Body).
		// 	Msg("Received message")
	})

	syncer.OnEventType(event.StateMember, func(ctx context.Context, evt *event.Event) {
		if evt.GetStateKey() == client.UserID.String() && evt.Content.AsMember().Membership == event.MembershipInvite {
			_, err := client.JoinRoomByID(ctx, evt.RoomID)
			gopp.ErrPrint(err, evt)
			if err == nil {
				// roomname := matrixchanmap[evt.RoomID.String()]
				roomname := evt.RoomID.String()
				log.Println("Joined", roomname, evt.RoomID, evt.ID, evt.Sender, evt.Timestamp)

				hkt := mtxevent2hooktask(evt)
				if mtxevtcbfn != nil {
					mtxevtcbfn(hkt, nil, true, false)
				}

				// rl.SetPrompt(fmt.Sprintf("%s> ", lastRoomID))
				// log.Info().
				// 	Str("room_id", evt.RoomID.String()).
				// 	Str("inviter", evt.Sender.String()).
				// 	Msg("Joined room after invite")
			} else {
				// 	log.Error().Err(err).
				// 		Str("room_id", evt.RoomID.String()).
				// 		Str("inviter", evt.Sender.String()).
				// 		Msg("Failed to join room after invite")
			}
		}
	})
}

func messagestable2hookinfost(msg *Messagestable) *Hookinfost {
	if false {
		// todo duplicate with thinmtxpoll.go:Msgtbl2hooktask
		Msgtbl2hooktask(msg)
	}
	hki := &Hookinfost{}

	hki.Eventid = msg.Eventid
	hki.Srcid = msg.Eventid
	hki.Channel = msg.Roomid
	hki.Channame = msg.Roomname
	hki.Feditype = msg.Feditype
	hki.Fedisite = msg.Fedisite
	hki.Content = msg.Content
	hki.Seenuser = msg.Sender
	gopp.AssignNotempty(&hki.Seenuser, msg.Username)
	hki.Userident = msg.Sender
	hki.Msgtype = msg.Msgtype
	hki.Msgfmt = msg.Msgfmt
	hki.Mtimems = msg.Mtimems
	hki.Ctimems = msg.Ctimems
	hki.Title = msg.Title
	hki.Tags = msg.Tags
	hki.Me = msg.Me

	return hki
}

func hookinfost2messagetable(hki *Hookinfost) (msg *Messagestable) {
	msg = &Messagestable{}

	// gopp.AssignNotempty(&msg.Eventid, hki.Eventid, hki.Srcid)
	gopp.AssignNotempty(&msg.Eventid, hki.Eventid)
	gopp.AssignNotempty(&msg.Eventid, hki.Srcid)
	msg.Roomid = hki.Channel
	msg.Roomname = hki.Channame
	msg.Feditype = hki.Feditype
	msg.Fedisite = hki.Fedisite
	msg.Content = hki.Content
	// msg.Sender = hki.Seenuser
	msg.Sender = hki.Userident
	msg.Username = hki.Seenuser
	msg.Msgtype = hki.Msgtype
	msg.Msgfmt = hki.Msgfmt
	msg.Mtimems = hki.Mtimems
	msg.Ctimems = hki.Ctimems
	msg.Sendty = hki.Sendty
	msg.Tmzone = hki.Tmzone
	msg.Picurls = strings.Join(hki.Picurls, ",")
	msg.Title = hki.Title
	msg.Tags = hki.Tags
	msg.Me = hki.Me

	if false {
		log.Println(gopp.ToStr(hki, 1))
		log.Println(gopp.ToStr(msg, 1))
	}

	return
}
