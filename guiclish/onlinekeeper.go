package guiclish

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync/atomic"
	"time"

	"github.com/kitech/gopp"
)

// 1. 定时check http/tcp
// 2. websocket 长连接
type onlinekeeper struct {
	isfirst    bool
	isoffline  bool
	inchecking int32
}

var olnkp *onlinekeeper = &onlinekeeper{true, true, 0}
var onlinestatuschangecbfn = func(online bool, errmsg string) {}

func OnlineStatusSetcb(fn func(bool, string)) {
	onlinestatuschangecbfn = fn
}
func (me *onlinekeeper) Checking() bool {
	return atomic.LoadInt32(&me.inchecking) == 1
}
func (me *onlinekeeper) setChecking(chk bool) {
	val := gopp.IfElse2[int32](chk, 1, 0)
	val2 := gopp.IfElse2[int32](chk, 0, 1)
	atomic.CompareAndSwapInt32(&me.inchecking, val2, val)
}
func (me *onlinekeeper) checkonlineproc() {
	me.checkonlineonce()
	if me.isoffline {
		time.AfterFunc(Msecondof(3234), me.checkonlineproc)
	}
	// return me.isoffline
}

// /// fix android dns
func init() {
	var dialer net.Dialer
	net.DefaultResolver = &net.Resolver{
		PreferGo: false,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			conn, err := dialer.DialContext(ctx, "udp", "1.1.1.1:53")
			if err != nil {
				return nil, err
			}
			return conn, nil
		},
	}
}

/////

func (me *onlinekeeper) checkonlineonce() {
	if me.Checking() {
		log.Println("wtf, dup checking proc???")
	}
	me.setChecking(true)
	defer me.setChecking(false)

	const requrl = "https://global.bing.com/chatgpt"
	// cli := me.cli
	// if false {
	// 	cli.Whoami(context.TODO())
	// 	cli.Versions(context.TODO())
	// }
	btime := time.Now()
	oldval := me.isoffline
	newval := me.isoffline
	// netreqnotice(true, len(fmt.Sprintf("%v", "")))
	netreqnotice(true, 1, requrl, false)
	htcli := gopp.HttpClientNew().Timeout(Secondof(3)).Redirect(false)
	resp, err := htcli.Get("https://global.bing.com/chatgpt").Do()
	gopp.ErrPrint(err)
	if err != nil {
		// log.Println(err)
		EmitEventFront("notice", "olnchkerr", err.Error())
	}
	rsplen := 1
	if err == nil {
		rsplen = int(resp.ContentLength) + len(fmt.Sprintf("%v", resp.Header))
	}
	netreqnotice(false, rsplen, requrl, false)

	if resp != nil {
		log.Println(resp.StatusCode, resp.Status, resp.ContentLength, time.Since(btime))
	}
	if gopp.ErrHave(err, "connect: network is unreachable") {
		// me.isoffline = true
		newval = true
	}
	if resp != nil && resp.StatusCode >= 200 && resp.StatusCode < 500 {
		// me.isoffline = false
		newval = false
	} else {
		// me.isoffline = true
		newval = true
	}
	if newval != oldval || me.isfirst || err != nil {
		// online status changed
		me.isfirst = false
		me.isoffline = newval
		errmsg := gopp.Errtostr(err)
		onlinestatuschangecbfn(!newval, errmsg)
	}
	if me.isoffline {
		// time.AfterFunc(Msecondof(3234), me.checkonlineproc)
	}

	// return me.isoffline
}

func Secondof(n int) time.Duration  { return time.Second * time.Duration(n) }
func Msecondof(n int) time.Duration { return time.Millisecond * time.Duration(n) }
