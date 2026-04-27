package nostrht

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	mrand "math/rand"
	"net/http"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/gobwas/ws"
	"github.com/kitech/gopp"
	jspretty "github.com/tidwall/pretty"

	cmap "github.com/orcaman/concurrent-map/v2"

	// "github.com/gobwas/ws/wsutil"

	"github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip19"
)

type wstransport struct {
	wsd   *ws.Dialer
	wscon *nostr.Connection
	nscon *nostr.Relay
}
type httransport struct {
	Apiurl string
}

// 每个Client只连接一个上游relay
// 只加载到EPOS，永远不等待
type Client struct {
	Pubkey string
	seckey string
	Hexpk  string
	hexsk  string
	noauth bool

	// trasnport http
	Apiurl string
	tptype int // 0, wss, 1, http

	bsurl string
	Wsurl string
	// transport wss
	wsd   *ws.Dialer
	wscon *nostr.Connection
	nscon *nostr.Relay

	netuplen int
	netdllen int

	Ctts cmap.ConcurrentMap[string, Contact]
	// chanid =>
	// pubkey => ???
	Chans cmap.ConcurrentMap[string, Channel] //*ChannelList
	// Groups    cmap.ConcurrentMap[string, int]
	Mutesp    cmap.ConcurrentMap[string, int]
	Muteswd   cmap.ConcurrentMap[string, int]
	Bookmarks cmap.ConcurrentMap[string, int]
	Follows   cmap.ConcurrentMap[string, int]

	Upsurls   cmap.ConcurrentMap[string, *nostr.Relay] // wsurl =>
	states    []State
	lastswrly time.Time

	MyInfo    Userpf
	UpsInfo   cmap.ConcurrentMap[string, *Relaypf] // wsurl =>
	SeenUsers cmap.ConcurrentMap[string, *Userpf]  // hexpk =>

	conned atomic.Bool
	closed atomic.Bool
	added  []string // tmp
}

type clientData struct {
}

// no auth/account
func Newna(wsurl string, apiurl ...string) *Client {
	return New(wsurl, "noacc", apiurl...)
}

func New(wsurl string, seckey string, apiurl ...string) *Client {
	me := newimpl(wsurl, seckey, nil)
	me.tptype = gopp.IfElse2(len(apiurl) > 0, 1, 0)
	me.Apiurl = gopp.FirstofGv(apiurl)

	if me.tptype == 0 {
		// todo delay connect
		// me.connect()
		me.createrelay()
	}
	return me
}
func Newof(rly *nostr.Relay, seckey string) *Client {
	me := newimpl(rly.URL, seckey, rly)
	return me
}
func newimpl(wsurl string, seckey string, rly *nostr.Relay) *Client {
	me := &Client{}
	me.Wsurl = wsurl
	me.bsurl = wsurl
	me.seckey = seckey

	if seckey == "noacc" {
	} else {
		pfx, val, err := nip19.Decode(seckey)
		gopp.ErrPrint(err, seckey)
		log.Println(pfx, val, seckey)
		me.hexsk = val.(string)

		hexpk, err := nostr.GetPublicKey(me.hexsk)
		gopp.ErrPrint(err)
		// log.Println(hexpk)
		me.Hexpk = hexpk

		me.Pubkey, err = nip19.EncodePublicKey(hexpk)
		gopp.ErrPrint(err)
	}
	// os.Exit(0)

	me.nscon = rly

	me.Ctts = cmap.New[Contact]()
	me.Chans = cmap.New[Channel]()
	// me.Groups = cmap.New[int]()
	me.Mutesp = cmap.New[int]()
	me.Muteswd = cmap.New[int]()
	me.Bookmarks = cmap.New[int]()
	me.Follows = cmap.New[int]()

	me.Upsurls = cmap.New[*nostr.Relay]()
	me.UpsInfo = cmap.New[*Relaypf]()
	me.SeenUsers = cmap.New[*Userpf]()

	return me
}

func (me *Client) createrelay() error {
	// if !me.conned.CompareAndSwap(false, true) {
	// 	return nil // already connected
	// }

	var wsurl = me.Wsurl
	if false {
		var tlscfg = &tls.Config{}
		tlscfg.InsecureSkipVerify = true
		con, err := nostr.NewConnection(context.TODO(), wsurl, nil, tlscfg)
		gopp.ErrPrint(err, wsurl)
		me.wscon = con
		if err != nil {
			me.conned.CompareAndSwap(true, false)
		}
	}

	con := nostr.NewRelay(context.TODO(), wsurl, nostr.WithNoticeHandler(func(notice string) {
		log.Println("nsnotice", notice)
	}), nostr.WithSignatureChecker(func(e nostr.Event) bool {
		return true
	}))
	me.nscon = con
	// 创建还没有连接就是 Conntected???
	// log.Println(con.IsConnected(), wsurl)

	if con == nil {
		// me.conned.CompareAndSwap(true, false)
	}
	return nil
}

func (me *Client) connect() error {
	// if !me.conned.CompareAndSwap(false, true) {
	// 	return nil // already connected
	// }

	var wsurl = me.Wsurl
	// if false {
	// 	var tlscfg = &tls.Config{}
	// 	tlscfg.InsecureSkipVerify = true
	// 	con, err := nostr.NewConnection(context.TODO(), wsurl, nil, tlscfg)
	// 	gopp.ErrPrint(err, wsurl)
	// 	me.wscon = con
	// 	if err != nil {
	// 		me.conned.CompareAndSwap(true, false)
	// 	}
	// }

	// con := nostr.NewRelay(context.TODO(), wsurl, nostr.WithNoticeHandler(func(notice string) {
	// 	log.Println("nsnotice", notice)
	// }), nostr.WithSignatureChecker(func(e nostr.Event) bool {
	// 	return true
	// }))
	// me.nscon = con

	// if con == nil {
	// 	// me.conned.CompareAndSwap(true, false)
	// }
	//

	con := me.nscon
	log.Println("nsconnecting ...", wsurl)
	nowt := time.Now()
	err := con.Connect(context.TODO())
	gopp.ErrPrint(err, wsurl, "contm", time.Since(nowt))
	// log.Println("contm", time.Since(nowt))

	return nil
}

func (me *Client) Close() {
	if me.tptype == 1 {
	} else {
		// me.nscon.Close()
	}
}

func (me *Client) Snap() State {
	st := State{}
	st.Ctcnt = me.Ctts.Count()
	st.Chcnt = me.Chans.Count()
	// st.Grpcnt = me.Groups.Count()
	st.Bmcnt = me.Bookmarks.Count()
	st.Flwcnt = me.Follows.Count()
	st.Mutecnt = me.Mutesp.Count() + me.Muteswd.Count()

	return st
}

func (me *Client) DumpMsgFltExcept1() {
	line := fmt.Sprintf("%+v, UP/DL: %d/%d, GRCNT: %d", me.Snap(), me.netuplen, me.netdllen, runtime.NumGoroutine())
	log.Println(line)
	log.Println("Ctts", me.Ctts.Count(), me.Ctts.Keys())
	log.Println("Chans", me.Chans.Count(), me.Chans.Keys())
	// log.Println("Grps", me.Groups.Count(), me.Groups.Keys())
}

func (me *Client) SwitchRelay() bool {
	// if me.tptype == 1 {
	// 	return true
	// }
	return me.SwitchRelayWss()
}

func (me *Client) ensurenscon() {
	if me.tptype == 1 {
		return
	}
	if !me.nscon.IsConnected() {
		err := me.nscon.Connect(context.Background())
		gopp.ErrPrint(err, me.nscon.URL)
	}
}
func (me *Client) SwitchRelayWss() bool {
	// 如果是三次状态没有变化，则切换
	me.states = append(me.states, me.Snap())
	if len(me.states) > 5 {
		me.states = me.states[2:]
	}
	lastswtm := me.lastswrly
	if len(me.states) < 3 || me.Upsurls.Count() == 0 {
		me.ensurenscon()
		return false
	}
	s0, s1, s2 := me.states[0], me.states[1], me.states[2]
	if s0 == s1 && s1 == s2 {
		log.Println("try switch relay", time.Since(lastswtm), me.Upsurls.Count())
		me.lastswrly = time.Now()

		urls := me.Upsurls.Keys()
		wsurl := urls[mrand.Int()%len(urls)]

		var oldwsurl string
		var err error
		if me.tptype == 1 {
			oldwsurl = me.Wsurl
			me.Wsurl = wsurl
		} else {
			oldwsurl = me.nscon.URL
			rly := nostr.NewRelay(context.TODO(), wsurl)
			err = rly.Connect(context.TODO())
			gopp.ErrPrint(err, wsurl)
			if err == nil {
				me.nscon.Close()
				me.nscon = nil
				me.nscon = rly
			}
		}
		log.Println("try switch relay", time.Since(lastswtm), me.Upsurls.Count(), oldwsurl, "=>", wsurl, err == nil)
		if err == nil {
			me.states = me.states[:0]
		}

	}

	return true
}

func (me *Client) DumpMetaData() string {
	bcc, err := json.Marshal(me)
	gopp.ErrPrint(err)
	return string(bcc)
}
func (me *Client) SaveMetaData() {
	bcc, err := json.Marshal(me)
	gopp.ErrPrint(err)
	log.Println(len(bcc), gopp.SubStr(string(bcc), 88), len(bcc))

	if err == nil {
		bcc = jspretty.Pretty(bcc)
		err = gopp.SafeWriteFile("nostrhtmd.json", bcc, 0644)
		gopp.ErrPrint(err)
	}
}
func (me *Client) LoadMetaData() bool {
	oldapiurl := me.Apiurl
	oldtptype := me.tptype

	bcc, err := gopp.ReadFile("nostrhtmd.json")
	gopp.ErrPrint(err)
	if err == nil {
		err = json.Unmarshal([]byte(bcc), me)
		gopp.ErrPrint(err)
		me.Apiurl = oldapiurl
		me.tptype = oldtptype
		me.DumpMsgFltExcept1()
	}

	return err == nil
}
func (me *Client) LoadMetaData2(data string) bool {
	err := json.Unmarshal([]byte(data), me)
	gopp.ErrPrint(err)
	me.DumpMsgFltExcept1()
	return true
}

func (me *Client) subtest() ([]*nostr.Event, error) {
	rly := me.nscon

	var flts nostr.Filters
	var flt nostr.Filter
	sub := rly.PrepareSubscription(context.TODO(), flts)
	sub.Sub(context.TODO(), flts)

	evts, err := rly.QuerySync(context.TODO(), flt)
	gopp.ErrPrint(err)
	log.Println(flt, "sync evts", len(evts))

	return evts, err
}

type FilterBuilder struct {
}

func (me *Client) PackFilter(limit int, kinds []int, hexpks []string, evids []string, authors []string, since, until time.Time, seword string) nostr.Filter {

	var flt nostr.Filter
	gopp.AssignNotempty(&flt.Limit, limit)
	gopp.AssignNotempty(&flt.Search, seword)
	flt.Kinds = gopp.IfElse2(len(kinds) > 0, kinds, nil)
	flt.Authors = gopp.IfElse2(len(authors) > 0, authors, nil)
	flt.IDs = gopp.IfElse2(len(evids) > 0, evids, nil)

	// 可能这个flt.Tags不对？？？
	// if len(hexpks) > 0 || len(evids) > 0 {
	// 	flt.Tags = nostr.TagMap{}
	// }
	// var tags nostr.Tag
	// for _, id := range evids {
	// 	tags = append(tags, id)
	// }
	// if tags != nil {
	// 	flt.Tags["e"] = tags
	// 	tags = nil
	// }

	// for _, pk := range hexpks {
	// 	tags = append(tags, pk)
	// }
	// if tags != nil {
	// 	flt.Tags["p"] = tags
	// 	tags = nil
	// }

	if !since.IsZero() {
		v := nostr.Timestamp(since.Unix())
		flt.Since = &v
	}
	if !until.IsZero() {
		v := nostr.Timestamp(until.Unix())
		flt.Since = &v
	}

	return flt
}

func (me *Client) ListEvent(limit int, kinds []int, hexpks []string, evids []string, authors []string, since, until time.Time, seword string) (nostr.Filter, []*nostr.Event, error) {

	log.Println(me.tptype, me.Apiurl, kinds)

	var flt nostr.Filter
	flt = me.PackFilter(limit, kinds, hexpks, evids, authors, since, until, seword)

	var evts []*nostr.Event
	var err error
	flt, evts, err = me.ListEvent2(flt)

	return flt, evts, err
}

func (me *Client) ListEvent2(flt nostr.Filter) (nostr.Filter, []*nostr.Event, error) {

	netuplen := gopp.DeepSizeof(flt, 0)
	var evts []*nostr.Event
	var err error
	var btime = time.Now()

	if me.tptype == 1 {
		evts, err = me.implListEventOverhttp(flt)
		// return flt, evts, err
	} else {
		evts, err = me.implListEventOverwss(flt)
	}
	netdllen := gopp.DeepSizeof(evts, 0)
	me.netuplen += netuplen
	me.netdllen += netdllen

	log.Println("tptype", me.tptype, len(evts), flt, "cnt", len(evts), "UP/DL", netuplen, netdllen, time.Since(btime))
	return flt, evts, err
}

func (me *Client) implListEventOverwss(flt nostr.Filter) ([]*nostr.Event, error) {
	// log.Panic(123)
	rly := me.nscon

	for i := 0; i <= 1; i++ {
		evts, err := rly.QuerySync(context.TODO(), flt)
		gopp.ErrPrint(err, i)
		// log.Println(flt, "sync evts", len(evts))
		if i == 0 && gopp.ErrHave(err, "not connected") {
			log.Println("nsrly.Connect for", err)
			err := rly.Connect(context.TODO())
			gopp.ErrPrint(err, rly.URL)
			if err != nil {
				return nil, err
			} else {
				continue
			}
		}
		return evts, err
	}
	// 这个应该是执行不到的
	return nil, os.ErrInvalid
}

func (me *Client) implListEventOverhttp(flt nostr.Filter) ([]*nostr.Event, error) {

	apiurl := me.Apiurl
	prm := Reqparam{Filter: flt}
	prm.Wsurl = me.Wsurl
	prm.Filter = flt

	if apiurl == "" {
		log.Panic(123)
	}
	var nowt = time.Now()
	log.Println("Posting...", prm.Wsurl, apiurl)
	htcli := gopp.NewHttpClient().BodyJson(prm)
	htcli.Post(apiurl)
	resp, err := htcli.Do()
	gopp.ErrPrint(err)
	log.Println("Done, ", err == nil, apiurl, time.Since(nowt))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// log.Println(flt, "sync evts", len(evts))
	// netdllen := gopp.DeepSizeof(evts, 0)
	bcc, err := io.ReadAll(resp.Body)
	gopp.ErrPrint(err, resp.Status)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(bcc, &prm)
	gopp.ErrPrint(err, resp.Status, string(bcc))
	evts := prm.Events

	return evts, err
}

func (me *Client) ListMyContacts() (ctts *ContactList, err error) {
	// rly := me.nscon
	// var flts nostr.Filters
	// var flt nostr.Filter
	// flt.Kinds = []int{nostr.KindContactList}
	// flt.Limit = 21
	// flt.Tags = nostr.TagMap{}
	// flt.Tags["p"] = []string{me.hexpk}
	// // flt.Authors = Sliceof(me.hexpk)
	// evts, err := rly.QuerySync(context.TODO(), flt)
	// gopp.ErrPrint(err)

	flt, evts, err := me.ListEvent(21, gopp.Sliceof(nostr.KindContactList), gopp.Sliceof(me.Hexpk), nil, nil, gopp.ZeroTime, gopp.ZeroTime, "")
	log.Println("sync evts", len(evts), flt)

	if false {
		log.Println(evts)
		log.Println(flt, "sync evts", len(evts))
	}

	me.parseallmeta(evts)
	// log.Println(ctts)
	var added = me.added
	gopp.TrueThen(len(added) > 0, log.Println, "added ctts", len(added))

	return
}

func (me *Client) ListMyChannels() error {
	// rly := me.nscon
	_, err := me.ListChannelsByAuthors(me.Hexpk)
	return err
}

// hexpks author publickey
func (me *Client) ListChannelsByAuthors(hexpks ...string) (ro *Channel, err error) {
	// rly := me.nscon

	flt, evts, err := me.ListEvent(21, gopp.Sliceof(nostr.KindChannelCreation, nostr.KindChannelMetadata), nil, nil, hexpks, gopp.ZeroTime, gopp.ZeroTime, "")
	gopp.ErrPrint(err)
	log.Println("sync evts", len(evts), flt)

	if false {
		log.Println(evts)
		log.Println(flt, "sync evts", len(evts))
	}

	me.parseallmeta(evts)
	var added = me.added
	gopp.TrueThen(len(added) > 0, log.Println, "added chans", len(added), added)

	err = os.ErrNotExist

	return
}

// hexpks channel event id
func (me *Client) ListChannelsByEvids(hexpks ...string) (ro *Channel, err error) {
	// rly := me.nscon
	// hexpks = gopp.Sliceof("31dab0a50bb6f97c2fda7d23bcf2023ee286b2cf2fa7e1d7781908dbff87c5c8")
	// hexpks = nil
	flt, evts, err := me.ListEvent(21, gopp.Sliceof(nostr.KindChannelCreation, nostr.KindChannelMetadata), nil, hexpks, nil, gopp.ZeroTime, gopp.ZeroTime, "")
	gopp.ErrPrint(err)
	log.Println("sync evts", len(evts), flt)

	if false {
		log.Println(evts)
		log.Println(flt, "sync evts", len(evts))
	}

	err = me.parseallmeta(evts)
	var added = me.added
	gopp.TrueThen(len(added) > 0, log.Println, "added chans", len(added), added)

	if upo, ok := me.Chans.Get(gopp.FirstofGv(hexpks)); ok {
		return &upo, nil
	}

	err = os.ErrNotExist

	return
}

func (me *Client) ListMyBookmarks() {
	// rly := me.nscon
	// var flts nostr.Filters
	// var flt nostr.Filter
	// flt.Kinds = []int{10003, 10005}
	// flt.Limit = 21
	// // flt.Tags = nostr.TagMap{}
	// // flt.Tags["p"] = []string{me.hexpk}
	// flt.Authors = Sliceof(me.hexpk)

	// evts, err := rly.QuerySync(context.TODO(), flt)
	// gopp.ErrPrint(err)
	// log.Println(flt, "sync evts", len(evts))

	flt, evts, err := me.ListEvent(21, gopp.Sliceof(nostr.KindChannelMuteUser, 10000, 10001, 10003, 10004, 10007, 10009, 10015, 100030, 30000, 30002, 300003), nil, nil, gopp.Sliceof(me.Hexpk), gopp.ZeroTime, gopp.ZeroTime, "")
	gopp.ErrPrint(err)
	log.Println(flt, "sync evts", len(evts))

	if false {
		log.Println(evts)
		log.Println(flt, "sync evts", len(evts))
	}

	me.parseallmeta(evts)
	var added = me.added
	gopp.TrueThen(len(added) > 0, log.Println, "added bms", len(added), added)
}

func (me *Client) ListMyUsergroup() {
	// rly := me.nscon
	// var flts nostr.Filters
	// var flt nostr.Filter
	// flt.Kinds = []int{10003, 10005}
	// flt.Limit = 21
	// // flt.Tags = nostr.TagMap{}
	// // flt.Tags["p"] = []string{me.hexpk}
	// flt.Authors = Sliceof(me.hexpk)

	// evts, err := rly.QuerySync(context.TODO(), flt)
	// gopp.ErrPrint(err)
	// log.Println(flt, "sync evts", len(evts))

	flt, evts, err := me.ListEvent(21, gopp.Sliceof(10005), nil, nil, gopp.Sliceof(me.Hexpk), gopp.ZeroTime, gopp.ZeroTime, "")
	gopp.ErrPrint(err)
	log.Println(flt, "sync evts", len(evts))

	log.Println(evts)
	log.Println(flt, "sync evts", len(evts))

	me.parseallmeta(evts)
	var added = me.added
	gopp.TrueThen(len(added) > 0, log.Println, "added groups", len(added), added)
}

func (me *Client) ListMyRelays() {
	// rly := me.nscon
	// var flts nostr.Filters
	// var flt nostr.Filter
	// flt.Kinds = []int{10003, 10005}
	// flt.Limit = 21
	// // flt.Tags = nostr.TagMap{}
	// // flt.Tags["p"] = []string{me.hexpk}
	// flt.Authors = Sliceof(me.hexpk)

	// evts, err := rly.QuerySync(context.TODO(), flt)
	// gopp.ErrPrint(err)
	// log.Println(flt, "sync evts", len(evts))

	flt, evts, err := me.ListEvent(21, gopp.Sliceof(10002, 10006, 10007, 10050, 10095, 100096), nil, nil, gopp.Sliceof(me.Hexpk), gopp.ZeroTime, gopp.ZeroTime, "")
	gopp.ErrPrint(err)
	log.Println(flt, "sync evts", len(evts))
	log.Println(evts)
	log.Println(flt, "sync evts", len(evts))

	me.parseallmeta(evts)
	var added = me.added
	gopp.TrueThen(len(added) > 0, log.Println, "added relays", len(added), added)
}

func (me *Client) ListMyFollows() {
	// rly := me.nscon
	// var flts nostr.Filters
	// var flt nostr.Filter
	// flt.Kinds = []int{10003, 10005}
	// flt.Limit = 21
	// // flt.Tags = nostr.TagMap{}
	// // flt.Tags["p"] = []string{me.hexpk}
	// flt.Authors = Sliceof(me.hexpk)

	// evts, err := rly.QuerySync(context.TODO(), flt)
	// gopp.ErrPrint(err)
	// log.Println(flt, "sync evts", len(evts))

	flt, evts, err := me.ListEvent(21, gopp.Sliceof(30000), nil, nil, gopp.Sliceof(me.Hexpk), gopp.ZeroTime, gopp.ZeroTime, "")
	gopp.ErrPrint(err)
	log.Println(flt, "sync evts", len(evts))

	log.Println(evts)
	log.Println(flt, "sync evts", len(evts))

	me.parseallmeta(evts)
	var added = me.added
	gopp.TrueThen(len(added) > 0, log.Println, "added follows", len(added), added)
}

// 从缓存取值，其值来自 Metadata0()
func (me *Client) GetUserpf(hexpk string) (*Userpf, error) {
	if upo, ok := me.SeenUsers.Get(hexpk); ok {
		return upo, nil
	}
	return nil, os.ErrNotExist
}

func (me *Client) Metadata0() {
	err := me.Metadata0p(me.Hexpk)
	gopp.ErrPrint(err, me.Hexpk)
}

// meta 可能有多种值，没法返回
func (me *Client) Metadata0p(hexpks ...string) error {
	// rly := me.nscon

	// var flts nostr.Filters
	// sub := rly.PrepareSubscription(context.TODO(), flts)
	// sub.Sub(context.TODO(), flts)
	var flt nostr.Filter
	flt.Kinds = []int{0}
	flt.Limit = 21
	// flt.Tags = nostr.TagMap{}
	// flt.Tags["p"] = []string{me.hexpk}
	// not work nsnotice ERROR: bad req: unrecognised filter item
	// flt.Search = me.hexpk
	// flt.Authors = Sliceof(hexpk)
	flt.Authors = hexpks
	// flt.IDs = hexpks

	_, evts, err := me.ListEvent2(flt)
	// evts, err := rly.QuerySync(context.TODO(), flt)
	gopp.ErrPrint(err)
	log.Println(flt, "sync evts", len(evts), evts)
	if err != nil {
		return err
	}

	err = me.parseallmeta(evts)
	if upo, ok := me.SeenUsers.Get(gopp.FirstofGv(hexpks)); ok {
		_ = upo
		return nil
	}
	if upo, ok := me.Chans.Get(gopp.FirstofGv(hexpks)); ok {
		// return
		_ = upo
	}
	return os.ErrNotExist
}

func (me *Client) ListSearch(seword string) {
	rly := me.nscon

	// var flts nostr.Filters
	// sub := rly.PrepareSubscription(context.TODO(), flts)
	// sub.Sub(context.TODO(), flts)
	var flt nostr.Filter
	flt.Kinds = []int{0}
	flt.Limit = 21
	// flt.Tags = nostr.TagMap{}
	// flt.Tags["p"] = []string{me.hexpk}
	// not work nsnotice ERROR: bad req: unrecognised filter item
	flt.Search = seword
	// flt.Authors = Sliceof(me.hexpk)

	evts, err := rly.QuerySync(context.TODO(), flt)
	gopp.ErrPrint(err)
	log.Println(flt, "sync evts", len(evts))

	log.Println(evts)

	for i, evt := range evts {
		log.Println(i, evt.PubKey, evt.Tags)
	}
}

// 这个能不能一次请求实现？
// 我的FOLLOWs，我的收藏，我的屏蔽列表，我所在的群组
func (me *Client) GetAllMetaData() error {
	kinds := gopp.Sliceof(0, 3,
		nostr.KindChannelCreation, nostr.KindChannelMetadata, nostr.KindChannelMuteUser,
		10005,
		10002, 10006, 10007, 10050, 10095, 100096,
		10000, 10001, 10003, 10004, 10007, 10009, 10015, 100030, 30000, 30002, 300003,
		3000,
	)
	authors := gopp.Sliceof(me.Hexpk)

	flt, evts, err := me.ListEvent(31, kinds, nil, nil, authors, gopp.ZeroTime, gopp.ZeroTime, "")
	gopp.ErrPrint(err)
	if err != nil {
		return err
	}
	log.Println(flt)
	log.Println(len(evts), evts, len(evts), gopp.DeepSizeof(evts, 0))

	// ctts := &ContactList{}
	err = me.parseallmeta(evts)

	return err
}

func (me *Client) Dumpall() {
	rly := me.nscon

	// var flts nostr.Filters
	// sub := rly.PrepareSubscription(context.TODO(), flts)
	// sub.Sub(context.TODO(), flts)
	var flt nostr.Filter
	flt.Kinds = []int{0}
	flt.Limit = 21
	// flt.Tags = nostr.TagMap{}
	// flt.Tags["p"] = []string{me.hexpk}
	// not work nsnotice ERROR: bad req: unrecognised filter item
	// flt.Search = seword
	// flt.Authors = Sliceof(me.hexpk)

	evts, err := rly.QuerySync(context.TODO(), flt)
	gopp.ErrPrint(err)
	log.Println(flt, "sync evts", len(evts))

	log.Println(evts)
	for i, evt := range evts {
		log.Println(i, evt.PubKey, evt.Tags)
	}
}

func (me *Client) GetRelayInfodoc() {
	var wsurl string
	if me.nscon != nil {
		wsurl = me.nscon.URL
	} else {
		wsurl = me.Wsurl
	}

	rlypf, err := GetRelayInfodoc(wsurl)
	gopp.ErrPrint(err)
	me.UpsInfo.Set(wsurl, rlypf)
}

func GetRelayInfodoc(wsurl string) (*Relaypf, error) {
	wshost := wsurl[3:]
	hturl := "https" + wshost
	log.Println(hturl)
	docty := "application/nostr+json"

	cli := &http.Client{}
	req, err := http.NewRequest("GET", hturl, nil)
	req.Header.Set("accept", docty)
	resp, err := cli.Do(req)
	gopp.ErrPrint(err)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(resp.Body)
	gopp.TruePrint(false, string(data), hturl)

	rlypf := &Relaypf{}
	err = json.Unmarshal(data, rlypf)
	gopp.ErrPrint(err, string(data))

	return rlypf, err
}

///// upper meta data event
///// below msg event

// 按照weight的概率比例随机拉取
var MsgKindWeights = map[int]int{
	1: 19, 4: 9, 5: 9,
	6: 1, 7: 1, 9: 1, 10: 1, 11: 1, 12: 1,
	14: 9, 42: 9, 43: 1, 1059: 9,
}

// 按照随机概率选取本次要拉取的kinds
func (me *Client) ListSmartMsgs() (evts []*nostr.Event, err error) {
	var flt = me.PackSmartFilter()
	_, evts, err = me.ListEvent2(flt)
	gopp.ErrPrint(err)
	if err == nil {
		me.parseallmeta(evts)
	}
	return
}

func (me *Client) PackSmartFilter() nostr.Filter {
	rd := gopp.RandNum(0, 8)
	log.Println("rd=", rd)
	var kinds []int
	if rd == 0 {
		kinds = gopp.Sliceof(6, 7, 9, 10, 11, 12)
	} else if rd == 1 {
		kinds = []int{4}
	} else if rd == 2 {
		kinds = []int{5}
	} else if rd == 3 {
		kinds = []int{14}
	} else if rd == 4 {
		kinds = []int{42}
	} else if rd == 5 {
		kinds = []int{1059}
	} else {
		kinds = []int{1}
	}

	var evids []string
	authors := gopp.Sliceof(me.Hexpk)
	// authors = append(authors, me.Ctts.Keys()...)
	if ctt, ok := me.Ctts.Get(me.Hexpk); ok {
		authors = append(authors, ctt.Follows...)
		evids = append(evids, ctt.TagEs...)
	}

	return me.PackFilter(31, kinds, nil, evids, authors, gopp.ZeroTime, gopp.ZeroTime, "")
}

func (me *Client) ListFollowMsgs() (evts []*nostr.Event, err error) {
	var evids []string
	authors := gopp.Sliceof(me.Hexpk)
	// authors = append(authors, me.Ctts.Keys()...)
	if ctt, ok := me.Ctts.Get(me.Hexpk); ok {
		authors = append(authors, ctt.Follows...)
		evids = append(evids, ctt.TagEs...)
	}

	kinds := gopp.MapKeys(MsgKindWeights)
	evts, err = me.ListMessageImpl(kinds, evids, authors)
	gopp.ErrPrint(err)
	if err == nil {
		me.parseallmeta(evts)
	}
	return
}
func (me *Client) ListAllMsgs() (evts []*nostr.Event, err error) {
	var authors []string
	kinds := gopp.MapKeys(MsgKindWeights)
	evts, err = me.ListMessageImpl(kinds, nil, authors)
	return
}

// nostr 返回消息有顺序的吗
func (me *Client) ListMessageImpl(kinds []int, evids, authors []string) (evts []*nostr.Event, err error) {

	// 全部kinds一起请求，数据量太大了
	// kinds := gopp.Sliceof(1, 4, 5, 6, 7, 9, 10, 11, 12, 14, 42, 43, 1059)
	// kinds := gopp.Sliceof(9, 10, 11, 12) // 这几个消息比较少，空的多
	// kinds := gopp.Sliceof(1059)
	flt, evts, err := me.ListEvent(31, kinds, nil, nil, authors, gopp.ZeroTime, gopp.ZeroTime, "")
	gopp.ErrPrint(err)
	log.Println(flt, "sync evts", len(evts), gopp.DeepSizeof(evts, 0))

	if false {
		log.Println(evts)
		log.Println(flt, "sync evts", len(evts))
	}

	added := me.added
	gopp.TrueThen(len(added) > 0, log.Println, "added msgs", len(added), added)
	return
}

func (me *Client) ListMygroupMsgs() (evts []*nostr.Event, err error) {

	evids := gopp.Sliceof(me.Chans.Keys()...)
	// evids = append(evids, me.Groups.Keys()...)

	flt, evts, err := me.ListEvent(21, gopp.Sliceof(42, 43), nil, evids, nil, gopp.ZeroTime, gopp.ZeroTime, "")
	gopp.ErrPrint(err)
	log.Println(flt, "sync evts", len(evts))

	log.Println(evts)
	log.Println(flt, "sync evts", len(evts))

	var added []string
	for i, evt := range evts {
		log.Println(i, evt.Kind, EncPubkey(evt.PubKey), evt.Tags, evt.PubKey)
		// todo decrypt content
		// if _, ok := me.Groups.Get(evt.ID); !ok {
		// 	me.Groups.Set(evt.ID, 1)
		// 	added = append(added, evt.ID)
		// }
	}
	gopp.TrueThen(len(added) > 0, log.Println, "added groups", len(added), added)
	return
}
