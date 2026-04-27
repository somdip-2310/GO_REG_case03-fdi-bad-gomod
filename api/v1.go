package handler

// forcce build +1

// todo rename filename to v1
// so url show /api/v1?

import (
	"bytes"
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"path"
	"runtime"
	"strings"
	"sync"

	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/chzyer/readline"
	"github.com/gorilla/mux"

	"encoding/hex"
	"encoding/json"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"

	spjson "github.com/bitly/go-simplejson"
	bkd "github.com/envsh/fedind/backend"
	_ "github.com/envsh/fedind/httpfs"
	"github.com/kitech/gopp"
	"github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"
	"maunium.net/go/mautrix"
	mautx "maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
	// "github.com/redis/go-redis/v9"
	ccmap "github.com/orcaman/concurrent-map/v2"
)

func dummy() {
	// _ = redis.NewClient
}

// vercel entry/entrypoint
func Handler(w http.ResponseWriter, r *http.Request) {
	var nowt = time.Now()
	defer func() {
		var dtime = time.Since(nowt)
		log.Println("Request in", dtime, r.Method, r.URL.String())
	}()

	bgproconce.Do(func() {}) // 不能依赖这个初始化

	respcommheader(w, r)

	routerhandler(w, r)

	// close connect and do more work
	// has some error
	// closeresper(w)

	// lazy delay finished
	dosomelazywork(r)

}

var htr *mux.Router // = mux.NewRouter()

// /api?hook=1
// /api?dav=/info.json
// /api?shell=1
// /api?admin=1
// /api?cron=1
func routerhandler(w http.ResponseWriter, r *http.Request) {
	var minhdrs = fedcom.MinPlatformHeader(r)
	log.Println("=========================\nNewreq", r.Method, r.URL.String(), minhdrs)

	var backupbuf1 io.ReadCloser
	var backupbuf2 io.ReadCloser
	if r.Body != nil {
		buf, err := io.ReadAll(r.Body)
		if err != nil {
			log.Println(err)
		}
		backupbuf1 = io.NopCloser(bytes.NewBuffer(buf))
		backupbuf2 = io.NopCloser(bytes.NewBuffer(buf))

		//doStuff(rdr1)
		r.Body = backupbuf2 // OK since rdr2 implements the io.ReadCloser interface
	}
	r.ParseForm() // after this, r.Form will contains values
	if r.Body != nil {
		r.Body = backupbuf1
	}

	if r.Form.Get("fakes3") == "1" ||
		strings.HasPrefix(r.URL.String(), "/s3api/") {
		bkd.Fakes3Handler(w, r, envcfg.Sqlpxyezauth)
	} else if r.Form == nil {
		bkd.HaloHandler(w, r)
	} else if r.Form.Get("hook") == "1" {
		hookhandler(w, r)
	} else if r.Form.Get("hookxp") == "1" {
		if false {
			hookxphandler(w, r)
		}
		if true {
			bkd.Hookxphandler(w, r)
		}
	} else if r.Form.Get("hookxpimpl") == "1" {
		hookxphandlerimpl(w, r)
	} else if r.Form.Get("pgsqlpxy") == "1" {
		bkd.PgsqlPxyHandler(envcfg.Sqlpxyezauth, envcfg.Pgsqlconstr, w, r)
	} else if r.Form.Get("admin") == "1" {
		adminhandler(w, r)
	} else if r.Form.Get("thinmtx") == "1" {
		bkd.ThinmtxHandler(w, r, envcfg.Mtxserver, envcfg.Mtxusername, envcfg.Mtxaccesstoken, envcfg.Sqlpxyezauth, envcfg.Mtxchanmap)
	} else if r.Form.Get("htmlpage") == "1" {
		bkd.HtmlPageHandler(w, r, envcfg.Sqlpxyezauth, envcfg.Mtxchanmap)
	} else {
		// log.Println("Must under router", htr)
		htr.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
			// log.Println(route.GetName(), gopp.Retn(route.GetPathTemplate()))
			return nil
		})
		htr.ServeHTTP(w, r)
		// halohandler(w, r)
	}
}
func hookhandler(w http.ResponseWriter, r *http.Request) {
	var hki = &fedcom.FediRecord{}
	// php HTTP_X_MISSKEY_HOOK_SECRET
	var mskysec = r.Header.Get("X-Misskey-Hook-Secret")
	// php HTTP_X_SLACK_SIGNATURE
	var slksig = r.Header.Get("X-Slack-Signature")
	if mskysec != "" {
		var md5val = md5.Sum([]byte(mskysec))
		var md5str = hex.EncodeToString(md5val[:])
		if md5str != "30dbc37fe5a0520e2a7fd94ffd652f28" {
			log.Println("secret error", len(md5val), mskysec, md5str)
			return
		}
		hki.Feditype = "misskey"
	} else if slksig != "" && len(slksig) > 9 {
		hki.Feditype = "slack"
	} else {
		hki.Feditype = "none"
		// for forward from old php hook
		if r.Form.Get("from") == "fwdnh" {
			hki.Feditype = "slack"
		}
	}

	var hkt = &fedcom.Hooktaskqst{}
	hkt.Req = r
	hkt.Ctime = time.Now()
	hkt.Hki = hki
	hkt.Data, hkt.Err = io.ReadAll(r.Body)
	r.Body.Close()
	hkt.Hki.Peerip = fedcom.Getrequestip(r)
	log.Println("ReqBody", r.Method, r.URL.String(), hki.Feditype, len(hkt.Data), gopp.SubStr(string(hkt.Data), 64))

	// slack challenge
	if hki.Feditype == "slack" {
		// challenge
		var jso, err = spjson.NewJson(hkt.Data)
		if err != nil {
			log.Println(err)
			// todo what todo
			return
		}
		var jso2, ok = jso.CheckGet("challenge")
		if ok {
			var result = map[string]any{
				"challenge": jso2.MustString(),
			}
			bkd.HttpRespJson(w, 200, result)
			return
		}
	}

	switch hki.Feditype {
	case "slack":
		fallthrough
	case "misskey":
		fallthrough
	case "matrix":
		hkt.Jso, hkt.Err = spjson.NewJson(hkt.Data)
		gopp.ErrFatal(hkt.Err)
	}

	// todo avoid block
	if false {
		hooktaskq <- hkt
	}
	log.Println("Enque task", hki.Feditype, len(hkt.Data))
	senddblog("Enque task", len(hooktaskq), r.Method, r.URL.String(), hki.Feditype, len(hkt.Data))

	var btime = time.Now()
	hooktaskproc2(hkt)
	var dtime = time.Since(btime)
	log.Println("taskproc usedtime", dtime)

	rspdata := map[string]any{
		"code":   201,
		"status": "success",
		"errmsg": hkt.Err,
		"timems": time.Now().UnixMilli(),
	}
	bkd.HttpRespJson(w, 200, rspdata)
}

func applyslackchallenge(hki *fedcom.FediRecord) (bool, error) {
	return false, nil
}

var hooktaskq = make(chan *fedcom.Hooktaskqst, 1000)

func hooktaskproc() {
	log.Println("hooktaskproc started")
	for {
		var hkt = <-hooktaskq
		hooktaskproc2(hkt)
	}

}
func hooktaskproc2(hkt *fedcom.Hooktaskqst) {
	var nowt = time.Now()
	defer log.Println("hooktaskproc2 done", time.Since(nowt))

	//var r = hkt.req
	var hki = hkt.Hki

	switch hki.Feditype {
	case "misskey":
		bkd.Parsemisskeyevent(hkt)
	case "slack":
		bkd.Parseslackevent(hkt)
		fedcom.Probeytcmd(hki)
	default:
		hkt.Err = fmt.Errorf("Not supported %s %s", hki.Feditype, hki.Fedisite)
	}
	if hkt.Err != nil {
		log.Println(hkt.Err)
		senddblog(hkt.Err)
		return
	}
	idmapkey := fmt.Sprintf("%s.%s", hki.Feditype, fedcom.Md5str(hki.Content))
	err := bkd.Cfkv().Put(idmapkey, hki.Srcid, fedcom.HookxpItemExpire)
	gopp.ErrPrint(err, idmapkey, hki.DbgStrs())
	if true {
		idmapkey2 := fmt.Sprintf("%s.%s", fedcom.FediTypeMatrix, fedcom.Md5str(hki.Content))
		slkid, err := bkd.Cfkv().Get(idmapkey2)
		gopp.ErrPrint(err, idmapkey2, hki.DbgStrs())
		log.Println("got idmapkv mtxid???", slkid != "", slkid, idmapkey2, idmapkey)
	}

	// unclear messages
	if fedcom.IsBloatContent(hki.Content) {
		log.Println("Skip bloat line", hki.DbgStrs())
		return
	}

	// todo deduplicate, 只处理webhook重发的
	eok, err := bkd.FediMsgCheckDbexist2(hki)
	if err != nil {
		log.Println(err, hki.DbgStrs())
	} else if eok {
		log.Println("Skip exist duphook", hki.DbgStrs())
		return
	} else {
		// log.Println()
	}

	if strings.HasSuffix(hki.Content, fedcom.FediNohookfwd) {
	} else {
		lastid, err := bkd.Savedbhooktask(hkt, envcfg.Sqlpxyezauth)
		if err != nil {
			log.Println(err, lastid)
		} else {
			hki.Mydbid = lastid
		}
	}

	if hki.Deleting {
		forwardhooktaskdelete(hkt)
	} else if hki.Editing {
		forwardhooktaskedit(hkt)
	} else {
		forwardhooktasknew(hkt)

		if hki.Iscmd {
			var cmdresch = make(chan int, 3)
			runcmdproc := func() {
				var nowt = time.Now()
				fedcom.Runcmdhooktask(hkt)
				bkd.Respcmdhooktask(hkt)
				cmdresch <- 1
				log.Println("runcmd dtime", time.Since(nowt), hki.DbgStrs())
			}
			if hki.Ctfields[0] == "!gpt" {
				// 耗时cmd
				go runcmdproc()
			} else {
				cmdresch <- 1
				runcmdproc()
			}
			// waitchanordur:=func(dur time.Duration, chx any /*chan any*/) {
			// 	select {
			// 	case <-time.After(dur):
			// 	case <- chx:
			// 	}
			// }
			select {
			case <-time.After(1 * time.Second):
				log.Println("runcmd timeout 1s", hki.DbgStrs())
			case <-cmdresch:
			}
		}

	}
}

// 一种实现是使用cron，不过有延迟, 1min
// 一种实现是使用pubsub平台，不过系统就变更复杂了
// 做异步的后处理，像nostr的广播
func hookxphandler(w http.ResponseWriter, r *http.Request) {
	const timeo = 2 * time.Second
	var nowt = time.Now()

	// new goroutine way
	if true {
		var resch = make(chan string, 9)
		// 在 goroutine 里执行，似乎允许执行时间超过10秒，但不知道是多少
		// log: hookxpimpl2 done, cnt=4, 29.331348133s v1.go:445
		// log: hookxpimpl2 done, cnt=4, 1m10.324652139s v1.go:445
		go func() {
			var logstr = hookxphandlerimpl2()
			resch <- logstr
		}()

		select {
		// wait cosume Execution time, short it
		case <-time.After(timeo):
		case resval := <-resch:
			fmt.Fprintf(w, "%s", resval)
			log.Println("gr done", resval, time.Since(nowt))
			return
		}
		fmt.Fprintf(w, "timedout %v\n", timeo)
		return
	}

	// old new request way
	var resch = make(chan string, 9)
	go func() {
		var hturl = "https://fedind.vercel.app/api/v1?hookxpimpl=1&boot=cjogr"
		resp, err := fedcom.HttpGetRaw(hturl, nil, "", nil)
		if err != nil {
			resch <- err.Error()
		} else {
			resch <- string(resp)
		}
	}()

	select {
	case <-time.After(timeo):
	case resval := <-resch:
		fmt.Fprintf(w, "%s", resval)
		return
	}
	fmt.Fprintf(w, "timedout %v\n", timeo)
}

func hookxphandlerimpl(w http.ResponseWriter, r *http.Request) {
	var logstr = hookxphandlerimpl2()
	fmt.Fprintf(w, "%s\n", logstr)
}

func hookxphandlerimpl2() string {
	// func hookxphandlerimpl(resch chan string, r *http.Request) {
	var nowt = time.Now()
	var cnt = 0
	for {
		if time.Since(nowt) > 7*time.Second {
			break
		}
		val, err := bkd.Htkvgetq()
		gopp.ErrPrint(err, val)
		if err != nil {
			time.Sleep(1 * time.Second)
			continue
		}
		// gopp.ZeroPrint(len(val.MustArray()), "whattodo")

		var btime = time.Now()
		for i := 0; i < len(val.MustArray()); i++ {
			row := val.GetIndex(i)
			key := row.Get("name").MustString()
			value := row.Get("value").MustString()
			err = bkd.Htkvdel(key)
			gopp.ErrPrint(err, key)
			var okrelays []string

			var nev bkd.NostrEvent
			err = json.Unmarshal([]byte(value), &nev)
			gopp.ErrPrint(err, key, len(value)) // not possible error, just logit

			var myrelays string
			if nev.GetExtra("myrelays") != nil {
				myrelays = nev.GetExtra("myrelays").(string)
				nev.RemoveExtra("myrelays")
			}

			gopp.TruePrint(strings.HasPrefix(key, "delete."), key, err == nil)
			if strings.HasPrefix(key, "delete.") {
				var nostrid string

				if myrelays == "byid" {
					var sql = "select * from messages where id=" + key[7:]
					resp, err := bkd.Htdbrun(sql)
					gopp.ErrPrint(err, sql)
					gopp.ZeroPrint(len(resp.MustArray()), sql, key)
					myrelays = resp.GetIndex(0).Get("digest").MustString()
					nostrid = resp.GetIndex(0).Get("nostrid").MustString()

					e, err := bkd.NostrPackDeleteNote(envcfg.Nostrseckey, nostrid)
					gopp.ErrPrint(err, nostrid, nev)
					if err == nil {
						nev = *e
					}
				} else {
					nostrid = strings.Split(key, ".")[1]
					// 这里不能使用数据库中的，修改操作的时候，这个值可能已经修改掉了
					// 使用临时备份数据

				}
				// 尝试获取实时线上数据，但现在暂时不使用，只做为对比
				rtrelays, err := bkd.NostrNjumpEventRelays(nostrid)
				gopp.ErrPrint(err, rtrelays, nostrid)
				gopp.ZeroPrint(nostrid, key, nev)
				gopp.ZeroPrint(len(myrelays), key, nev)
				if myrelays == "" && len(rtrelays) > 0 {
					// log.Println("empty old relays, try rtrelays", rtrelays)
					// myrelays = strings.Join(rtrelays, ",")
				}
				if myrelays == "" {
					_, err = bkd.NostrBroadcastEvent(&nev, true)
					gopp.ErrPrint(err, key, nev)
				} else {
					_, err = bkd.NostrBroadcastEventManualRelays(&nev, strings.Split(myrelays, ","))
					gopp.ErrPrint(err, nev, myrelays)
					log.Println("perform delete", err == nil, nostrid, myrelays, "rtrelays", rtrelays)
				}
			} else {

				okrelays, err = bkd.NostrBroadcastEvent(&nev, true)
				gopp.ErrPrint(err, key, len(value))
				gopp.ZeroPrint(len(okrelays), "maybe broadcast error", err, nev)
				if len(okrelays) > 0 {
					sentlist := strings.Join(okrelays, ",")
					// todo and digest=""
					var sql = "update messages set digest='%s' where nostrid='%s'    limit 3"
					sql = fmt.Sprintf(sql, sentlist, key)
					resp, err := bkd.Htdbrun(sql)
					gopp.ErrPrint(err, resp)
				}
			}
			// go bkd.NlyPostJsonProc("/nostr/sendevent", bkd.NostrEventDupNoextra(&nev), nil)
			go nlyPostJsonProcDbReplica("messages", fmt.Sprintf("nostrid='%s'", key))
			if err == nil {
				cnt++
			} else {
				bkd.Htkvundel(key)
			}

		}
		if time.Since(nowt) > 7*time.Second {
			break
		}
		if time.Since(btime) < 1*time.Second {
			// time.Sleep(1 * time.Second)
			gopp.SleepMs(555)
		}
	}

	var logstr = fmt.Sprintf("hookxpimpl2 done, cnt=%d, %v<br/>\n", cnt, time.Since(nowt))
	log.Println(logstr)

	return logstr
}

func forwardhooktaskdelete(hkt *fedcom.Hooktaskqst) {
	var hki = hkt.Hki
	log.Println("deleting", hki.Feditype, hki.Channel, hki.Srcid, hki.Oldsrcid)
	var sql = fmt.Sprintf("select * from messages where %sid='%s' limit 3", hki.Feditype, hki.Oldsrcid)
	resp, err := bkd.Htdbrun(sql)
	gopp.ErrPrint(err, sql)
	if err != nil {
		return
	}
	if len(resp.MustArray()) == 0 {
		log.Println("not found", sql)
		return
	}
	switch hki.Feditype {
	case "slack": // => misskey,nostr,xmpp?,
		oldmskyid := resp.GetIndex(0).Get("misskeyid").MustString()
		gopp.ZeroPrint(oldmskyid, hki.Feditype, hki.Channame, hki.Srcid, hki.Oldsrcid)
		if oldmskyid != "" {
			// only use first pair, but msky instance not good
			for instance, token := range envcfg.Mskytokens {
				err = bkd.MskyDeleteNote(instance, token, oldmskyid)
				gopp.ErrPrint(err, "delete oldmskyid", oldmskyid, instance)
				log.Println("delete oldmskyid", err == nil, oldmskyid, err, instance)
				// todo update setting first, then enable
				if err == nil {
					break
				}
			}

		}

		// 删除不再使用

		nostrid := resp.GetIndex(0).Get("nostrid").MustString()
		gopp.ZeroPrint(nostrid, hki.Feditype, hki.Channame, hki.Srcid, hki.Oldsrcid)
		myrelays := resp.GetIndex(0).Get("digest").MustString()
		gopp.ZeroPrint(len(myrelays), hki.Feditype, hki.Channame, hki.Srcid, nostrid)
		if nostrid != "" {
			if false {
				err = bkd.NostrDeleteNote(envcfg.Nostrseckey, nostrid)
				gopp.ErrPrint(err, nostrid, hki.Feditype, hki.Channel)
			} else {
				var evt *bkd.NostrEvent
				evt, err = bkd.NostrPackDeleteNote(envcfg.Nostrseckey, nostrid)
				gopp.ErrPrint(err, evt, nostrid, hki.Feditype, hki.Channame, hki.Srcid)
				evt.SetExtra("myrelays", myrelays)
				err = bkd.Htkvset("delete."+nostrid, evt, fedcom.HookxpItemExpire)
				gopp.ErrPrint(err, evt, nostrid, hki.Feditype, hki.Channame, hki.Srcid)
			}
		}

	case fedcom.FediTypeMisskey: // todo how???
	default:
	}

	var nowt = time.Now()
	sql = fmt.Sprintf("update messages set deleted=1, mtime=%d where %sid=\"%s\" limit 3", nowt.UnixMilli(), hki.Feditype, hki.Oldsrcid)
	resp, err = bkd.Htdbrun(sql)
	gopp.ErrPrint(err, resp, sql)

	go nlyPostJsonProcDbReplica("messages", fmt.Sprintf("%sid='%s'", hki.Feditype, hki.Oldsrcid))
}

func forwardhooktaskedit(hkt *fedcom.Hooktaskqst) {
	var hki = hkt.Hki
	log.Println("editing", hki.DbgStrs())

	var sql = fmt.Sprintf("select * from messages where %sid=\"%s\" limit 3", hki.Feditype, hki.Oldsrcid)
	resp, err := bkd.Htdbrun(sql)
	gopp.ErrPrint(err, sql, resp)
	if err != nil {
		return
	}
	gopp.ZeroPrint(len(resp.MustArray()), "not found", hki.DbgStrs(), sql)
	// notfound 这种情况应该是 edit 比 new 早收到的情况
	// 但是期望new晚到，能够正确处理，一般两次时间相差不大。
	if len(resp.MustArray()) == 0 {
		return
	}
	// 这种情况是new早到，但是还未处理完成
	if len(resp.MustArray()) == 1 &&
		resp.GetIndex(0).Get("nostrid").MustString() == "" {
		octime := resp.GetIndex(0).Get("ctime").MustInt64()
		log.Println("Why empty nostrid", time.Now().UnixMilli()-octime, hki.DbgStrs())
		// 7secs
		if time.Now().UnixMilli()-octime < 9000 {
			log.Warnln("Maybe fake editing", hki.DbgStrs())
			return
		}
	}
	if true && hki.Feditype == fedcom.FediTypeSlack {
		tsdiff := bkd.SlktsDiff(hki.Srcid, hki.Oldsrcid)
		if tsdiff < 9*time.Second {
			log.Warnln("Should be fake editing, skip", tsdiff, hki.DbgStrs())
			var sql = "delete from messages where id=%v and %vid='%v' limit 1"
			_, err := bkd.HttpDBQueryArgs(envcfg.Sqlpxyezauth, sql, hki.Mydbid, hki.Feditype, hki.Srcid)
			gopp.ErrPrint(err, sql, hki.DbgStrs())
			return
		}
		if tsdiff < 29*time.Second {
			log.Warnln("Possible fake editing", tsdiff, hki.DbgStrs())
		}
	}
	if len(resp.MustArray()) != 1 {
		log.Println("wtf", len(resp.MustArray()), gopp.SubStr(hki.Content, -64), sql)
	}

	if strings.HasSuffix(hki.Content, fedcom.FediNohookfwd) {
		log.Println("tagged nohookfwd skip", hki.DbgStrs())
		return
	}

	// 只需要处理一个群组,其他的没有私有群组跳过没
	var newmskyid string
	var newnostrid string
	switch hki.Feditype {
	case "slack": // => misskey,nostr,xmpp?,

		// process misskey forward
		if hki.Channame == fedcom.FediChanMmca {
			oldmskyid := resp.GetIndex(0).Get("misskeyid").MustString()
			gopp.ZeroPrint(oldmskyid, "empty oldmskyid", hki.Srcid, hki.Oldsrcid, hki.Channame)
			// only use first pair, but msky instance not good
			for instance, token := range envcfg.Mskytokens {
				newmskyid, err = bkd.MskySendNote(instance, token, true, hki.Content+fedcom.FediNohookfwd, hki.Picurls)
				gopp.ErrPrint(err, newmskyid, "<=old", oldmskyid, instance)
				sderr := err

				gopp.ZeroPrint(oldmskyid, "empty oldmskyid", hki.Srcid, len(resp.MustArray()), hki.Channame, instance, token)
				if oldmskyid != "" {
					err = bkd.MskyDeleteNote(instance, token, oldmskyid)
					gopp.ErrPrint(err, "delete oldmskyid", oldmskyid)
					log.Println("delete misskey", err == nil, oldmskyid, err)
				}
				// todo update setting first, then enable
				if sderr == nil {
					break
				}
			}
		}

		// process nostr forward
		newnostrid, err = forwardhooktaskedit2nostr(hkt, resp)
		gopp.ErrPrint(err, hki.Channame, hki.Feditype, hki.Content)

	case fedcom.FediTypeMisskey: // todo how???
	default:
	}

	// 可能是不转发的群出现这种情况
	if newmskyid == "" && newnostrid == "" {
		log.Errorln("smth. error, newids empty")
		return
	}

	// set new or old?
	// set new and keep old
	// set new and old both
	var nowt = time.Now()

	if newmskyid != "" && newnostrid != "" {
		// todo  and nostrid=""
		sql = fmt.Sprintf("update messages set misskeyid=\"%s\", nostrid=\"%s\", mtime=%d where %sid=\"%s\" limit 3", newmskyid, newnostrid, nowt.UnixMilli(), hki.Feditype, hki.Oldsrcid)
		resp, err = bkd.Htdbrun(sql)
		gopp.ErrPrint(err, resp, sql)
	} else if newnostrid != "" {
		sql = fmt.Sprintf("update messages set nostrid=\"%s\", mtime=%d where %sid=\"%s\" limit 3", newnostrid, nowt.UnixMilli(), hki.Feditype, hki.Oldsrcid)
		resp, err = bkd.Htdbrun(sql)
		gopp.ErrPrint(err, resp, sql)
	}
	go nlyPostJsonProcDbReplica("messages", fmt.Sprintf("nostrid='%s'", newnostrid))

	// 要不要保留修改记录呢
	// 删除当前修改记录
	if true && err == nil {
		// sql = fmt.Sprintf("delete from messages where %sid='%s' limit 1", hki.Feditype, hki.Srcid)
		sql = fmt.Sprintf("update messages set deleted=1 where %sid='%s' limit 1", hki.Feditype, hki.Srcid)
		resp, err = bkd.Htdbrun(sql)
		gopp.ErrPrint(err, resp, sql)
		go nlyPostJsonProcDbReplica("messages", fmt.Sprintf("%sid='%s'", hki.Feditype, hki.Srcid))
	}
}

// just wrapper
func nlyPostJsonProcDbReplica(table string, cond string) error {
	err := bkd.NlyPostJsonProc("/dbreplicacond", map[string]any{"table": table, "cond": cond}, url.Values{"ezauth": []string{envcfg.Sqlpxyezauth}})
	gopp.ErrPrint(err, table, cond)

	if true {
		// dryrun now, params not enough
		name := "/dbreplicacond"
		value := map[string]any{"table": table, "cond": cond}
		err = bkd.JobQ().Enqueuex(name, value, fedcom.HookxpItemExpire, rand.Int()%7+1)
		gopp.ErrPrint(err, name, value)
	}
	return err
}

// return newid
func forwardhooktaskedit2nostr(hkt *fedcom.Hooktaskqst, oldrecs *spjson.Json) (string, error) {
	var hki = hkt.Hki
	var resp = oldrecs

	var newnostrid string
	var err error

	var channame = hki.Channame
	var nostrchankey = envcfg.Nostrchanmap[channame]
	var content = fmt.Sprintf("%s: %s", hki.Seenuser, hki.Content)

	// public channel
	if hki.Channame == fedcom.FediChanRsshub ||
		hki.Channame == fedcom.FediChanMmca {
		// nothing special
	}

	// private channel
	if false && (hki.Channame == fedcom.FediChanYtblp ||
		hki.Channame == fedcom.FediChanDevops) {
		channame = channame + "enc"
		nostrchankey = envcfg.Nostrchanmap[channame]
		content, err = bkd.NostrCustomEncryptContent(nostrchankey, content)
		gopp.ErrPrint(err, channame, nostrchankey)
		// for testing
		// content = hki.Content + " " + content
	}

	nostrid := resp.GetIndex(0).Get("nostrid").MustString()
	gopp.ZeroPrint(nostrid, "empty nostrid", hki.Srcid, hki.Oldsrcid, hki.Channame)
	myrelays := resp.GetIndex(0).Get("digest").MustString()
	if myrelays == "" {
		log.Warnln("myrelays empty, skip???", nostrid, myrelays, hki.DbgStrs())
		// return "",
	}

	var utags = map[string]string{"slackid": hki.Srcid, "channame": hki.Channame}
	if envcfg.Nostrseckey == "" || nostrchankey == "" {
		// senddblog("invalid param", err, channame, nostrchankey, content)
		log.Errorln("invalid param", err, channame, nostrchankey, content)
	}
	if false {
		evtobj, err := bkd.NostrSendtoPublicChannel(envcfg.Nostrseckey, nostrchankey, content, utags)
		gopp.ErrPrint(err, channame, evtobj)
		newnostrid = evtobj.GetID()
		bkd.Htkvset(evtobj.GetID(), evtobj, fedcom.HookxpItemExpire)

	} else if false {
		evtobj, err := bkd.NostrPackPubchanEvent(envcfg.Nostrseckey, nostrchankey, content, utags)
		gopp.ErrPrint(err, channame, evtobj)
		newnostrid = evtobj.GetID()
		err = bkd.Htkvset(evtobj.GetID(), evtobj, fedcom.HookxpItemExpire)
		gopp.ErrPrint(err, channame, evtobj)
		go bkd.NlyPostJsonProc("/nostr/sendevent", bkd.NostrEventDupNoextra(evtobj), nil)
	} else {
		var peers = nostrprivchanpeers(hki.Channame)
		yt002seckey := envcfg.Nostrseckey
		evo, err := bkd.NostrPackPeersEvent(yt002seckey, peers, hki.Content)
		gopp.ErrPrint(err)
		// log.Println(evo)

		// ev2, err := bkd.NostrPackSealedGossipEvent(evo)
		// gopp.ErrPrint(err)
		// log.Println(ev2)

		ev2js, err := json.Marshal(evo)
		gopp.ErrPrint(err)

		privchanhex := envcfg.Nostrchanmap[channame]
		nostrchan := privchanhex
		var expiredur time.Duration
		if hki.Channame == fedcom.FediChanDevops {
			expiredur = fedcom.DevopsItemExpire
		}
		ev3, err := bkd.NostrPackPrivchanEvent(yt002seckey, privchanhex, string(ev2js), expiredur, nil)
		// ev3, err := bkd.NostrPackPrivchanEvent(yt002seckey, peers[0], string(ev2js), nil)
		gopp.ErrPrint(err)
		// log.Println(ev3)
		if err == nil {
			newnostrid = ev3.GetID()
			log.Println(err, channame, newnostrid, nostrchan, gopp.SubStr(string(ev2js), 32), peers)
			bkd.Htkvset(ev3.GetID(), ev3, fedcom.HookxpItemExpire)
			go bkd.NlyPostJsonProc("/nostr/sendevent", bkd.NostrEventDupNoextra(ev3), nil)

			// dryrun now, params not enough
			name := "/nostr/sendevent"
			value := bkd.NostrEventDupNoextra(ev3)
			err = bkd.JobQ().Enqueuex(name, value, fedcom.HookxpItemExpire, rand.Int()%7+1)
			gopp.ErrPrint(err)
		}
	}

	// var asyncdata = map[string]any{"oldsrcid": hki.Oldsrcid, "from": "editing", "myrelays": ""}
	if nostrid != "" {
		if false {
			err = bkd.NostrDeleteNote(envcfg.Nostrseckey, nostrid)
			gopp.ErrPrint(err, nostrid, hki.Feditype, hki.Channel)

		} else {
			evtobj, err := bkd.NostrPackDeleteNote(envcfg.Nostrseckey, nostrid)
			gopp.ErrPrint(err, nostrid, hki.Feditype, hki.Channel, hki.Srcid, hki.Oldsrcid)
			evtobj.SetExtra("myrelays", myrelays)
			err = bkd.Htkvset("delete."+nostrid, evtobj, fedcom.HookxpItemExpire)
			gopp.ErrPrint(err, nostrid, hki.Feditype, hki.Channel, hki.Srcid, hki.Oldsrcid)
			go bkd.NlyPostJsonProc("/nostr/sendevent", bkd.NostrEventDupNoextra(evtobj), nil)

			if true {
				// dryrun now, params not enough
				name := "/nostr/sendevent"
				value := bkd.NostrEventDupNoextra(evtobj)
				err = bkd.JobQ().Enqueuex(name, value, fedcom.HookxpItemExpire, rand.Int()%7+1)
				gopp.ErrPrint(err)
			}
		}
	} else {
		// 保存一个无效event点位，在执行的时候检测
		nostrid = hki.Oldsrcid
		// evtobj, err := bkd.NostrPackDeleteNoteDelay(envvars.nostrseckey, nostrid, 99*time.Second)
		evtobj, err := bkd.NostrPackDeleteNote(envcfg.Nostrseckey, nostrid)
		gopp.ErrPrint(err, nostrid, hki.Feditype, hki.Channel, hki.Srcid, hki.Oldsrcid)
		evtobj.SetExtra("myrelays", "byid")
		var key = fmt.Sprintf("delete.%v", oldrecs.GetIndex(0).Get("id").MustInt64())
		err = bkd.Htkvset(key, evtobj, fedcom.HookxpItemExpire)
		gopp.ErrPrint(err, nostrid, hki.Feditype, hki.Channel, hki.Srcid, hki.Oldsrcid)
		go bkd.NlyPostJsonProc("/nostr/sendevent", bkd.NostrEventDupNoextra(evtobj), nil)
	}

	return newnostrid, err
	// return "", nil
}

func nostrprivchanpeers(channame string) []string {
	var peers []string
	for _, v := range envcfg.Nostrpubkeys {
		if strings.HasPrefix(v, "npub") {
			peers = append(peers, v)
		}
	}
	if channame == fedcom.FediChanYtblp {
		for _, v := range envcfg.MstdmskyNostrpubkeys {
			if strings.HasPrefix(v, "npub") {
				peers = append(peers, v)
			}
		}
		//gopp.Assert(len(peers) > 3, "seems add extra peers none", len(peers), peers, len(envvars.mstdmskynostrpubkeys), envvars.mstdmskynostrpubkeys)
	}
	return peers
}

/*
slack 的事件，有时候两条hook时间相差很近，而且new事件后来，edit事件先来
而处理new事件没有检查旧有记录，所以出现转发两条的情况。
一条是先来的edit触发，一条是后来的new触发，这也和看到的转发结果顺序一致。

*/

// 原来是因为slack改变了内容格式，从md到他私有的，所以使用内容匹配找不到。

// run about 50sec，10times
func trymaptomtxproc2(hki *fedcom.FediRecord) {
	var nowt = time.Now()
	var mtxid string
	var jplid string

	for i := 0; i < 9; i++ {
		gopp.SleepMs(4234)
		if time.Since(nowt) > 50*time.Second {
			break
		}

		var channame = hki.Channame
		var mtxchanid = envcfg.Mtxchanmap[channame]
		gopp.ZeroPrint(mtxchanid, channame)
		var md5val = fedcom.Md5str(hki.Content)
		var sql = "select * from messages where feditype='matrix' and channel=:channel and md5val=:md5val and ctime>:ctimems order by id desc limit 3"
		var binds = map[string]any{":md5val": md5val, ":channel": mtxchanid, ":ctimems": hki.Ctimems - 150*1000}
		resp, err := bkd.HttpDBExecFull("prepare", sql, binds, nil, envcfg.Sqlpxyezauth)
		gopp.ErrPrint(err, sql, binds)
		if err != nil {
			break
		}
		log.Println("rowcnt", resp.Get("rowcnt"), sql, binds, hki.DbgStrs(), time.Since(nowt))
		mtxevtid := resp.Get("rows").GetIndex(0).Get("matrixid").MustString()

		if err == nil && mtxevtid != "" {
			mtxid = mtxevtid
			jplid = resp.Get("rows").GetIndex(0).Get("joplinid").MustString()
			break
		}
	}

	if mtxid != "" && jplid != "" {
		var sql = fmt.Sprintf("update messages set matrixid='%s',joplinid='%s'  where %sid='%s' limit 3", mtxid, jplid, hki.Feditype, hki.Srcid)
		resp, err := bkd.Htdbrun(sql)
		gopp.ErrPrint(err, resp)
	} else if mtxid != "" {
		var sql = fmt.Sprintf("update messages set matrixid='%s' where %sid='%s' limit 3", mtxid, hki.Feditype, hki.Srcid)
		resp, err := bkd.Htdbrun(sql)
		gopp.ErrPrint(err, resp)
	}
	if mtxid != "" {
		var sql = fmt.Sprintf("update messages set deleted=1 where feditype='matrix' and  matrixid='%s' limit 3", mtxid)
		resp, err := bkd.Htdbrun(sql)
		gopp.ErrPrint(err, resp)
		go nlyPostJsonProcDbReplica("messages", fmt.Sprintf("%sid='%s'", hki.Feditype, hki.Srcid))
	}
	log.Println("maptomtxid done", mtxid != "", mtxid, time.Since(nowt), hki.DbgStrs())
}

// run about 50sec，10times
func trymaptomtxproc(hki *fedcom.FediRecord) {
	var nowt = time.Now()
	var mtxid string

	for i := 0; i < 9; i++ {
		gopp.SleepMs(4234)
		if time.Since(nowt) > 50*time.Second {
			break
		}

		var channame = hki.Channame
		var mtxchanid = envcfg.Mtxchanmap[channame]
		gopp.ZeroPrint(mtxchanid, channame)
		mtxevtid, err := bkd.MatrixTryGetRecentEventIDByContent(envcfg.Mtxaccesstoken, mtxchanid, hki.Content)
		gopp.ErrPrint(err, channame, mtxchanid, gopp.SubStr(hki.Content, 32))
		gopp.TruePrint(mtxevtid != "", "got mtxevtid", mtxevtid, hki.DbgStrs())

		if err == nil && mtxevtid != "" {
			mtxid = mtxevtid
			break
		}
	}

	if mtxid != "" {
		var sql = fmt.Sprintf("update messages set matrixid='%s' where %sid='%s' limit 3", mtxid, hki.Feditype, hki.Srcid)
		resp, err := bkd.Htdbrun(sql)
		gopp.ErrPrint(err, resp)
	}
	log.Println("maptomtxid done", mtxid != "", mtxid, time.Since(nowt), hki.DbgStrs())
}

///// 代码清楚 ，开关方便
var forwarders = ccmap.New[Forwarder]() // protocol =>
func init() {
	forwarders.Set("nostr", &NostrFwder{})
	forwarders.Set("misskey", &MisskeyFwder{})
	forwarders.Set("matrix", &MatrixFwder{})
	forwarders.Set("command", &CommandFwder{})
}

// protocol dispatcher
// like matrix, misskey, nostr, ...
type Forwarder interface {
	Enabled() bool
	EditAsync() bool
	DeleteAsync() bool
	NewAsync() bool
	Edit(hkt *fedcom.Hooktaskqst) error
	Delete(hkt *fedcom.Hooktaskqst) error
	// return msgid
	Newit(hkt *fedcom.Hooktaskqst) (string, error)
	// empty for nomap
	Roomid(name string) string
}


type NostrFwder struct {}

func (o *NostrFwder) Enabled() bool { return true }
func (o *NostrFwder) EditAsync() bool { return true }
func (o *NostrFwder) DeleteAsync() bool { return true }
func (o *NostrFwder) NewAsync() bool { return true }

func (o *NostrFwder) 	Edit(hkt *fedcom.Hooktaskqst) error {
return nil
}
func (o *NostrFwder) Delete(hkt *fedcom.Hooktaskqst) error{
	return nil
}
func (o *NostrFwder) Newit(hkt *fedcom.Hooktaskqst) (string, error){
	return "", nil
}

func (o *NostrFwder) Roomid(name string) string {
	return envcfg.Nostrchanmap[name]
}

///

type MisskeyFwder struct {}

func (o *MisskeyFwder) Enabled() bool { return true }
func (o *MisskeyFwder) EditAsync() bool { return true }
func (o *MisskeyFwder) DeleteAsync() bool { return true }
func (o *MisskeyFwder) NewAsync() bool { return true }

func (o *MisskeyFwder) 	Edit(hkt *fedcom.Hooktaskqst) error {
	return nil
}
func (o *MisskeyFwder) Delete(hkt *fedcom.Hooktaskqst) error{
	return nil
}
func (o *MisskeyFwder) Newit(hkt *fedcom.Hooktaskqst) (string, error){
	return "",nil
}

func (o *MisskeyFwder) Roomid(name string) string {
	return name
	// return envcfg.Mskychanmap[name]
}

///

type MatrixFwder struct {}

func (o *MatrixFwder) Enabled() bool { return true }
func (o *MatrixFwder) EditAsync() bool { return true }
func (o *MatrixFwder) DeleteAsync() bool { return true }
func (o *MatrixFwder) NewAsync() bool { return true }

func (o *MatrixFwder) 	Edit(hkt *fedcom.Hooktaskqst) error {
	return nil
}
func (o *MatrixFwder) Delete(hkt *fedcom.Hooktaskqst) error{
	return nil
}
func (o *MatrixFwder) Newit(hkt *fedcom.Hooktaskqst) (string, error) {
	return "", nil
}

func (o *MatrixFwder) Roomid(name string) string {
	return envcfg.Mtxchanmap[name]
}


///

type CommandFwder struct {}

func (o *CommandFwder) Enabled() bool { return true }
func (o *CommandFwder) EditAsync() bool { return true }
func (o *CommandFwder) DeleteAsync() bool { return true }
func (o *CommandFwder) NewAsync() bool { return true }

func (o *CommandFwder) 	Edit(hkt *fedcom.Hooktaskqst) error {
	return nil
}
func (o *CommandFwder) Delete(hkt *fedcom.Hooktaskqst) error{
	return nil
}
func (o *CommandFwder) Newit(hkt *fedcom.Hooktaskqst) (string, error){
	return "", nil
}

func (o *CommandFwder) Roomid(name string) string {
	return ""
}

////////

// 超时会被立即中断，所以先处理misskey转发，再处理nostr转发
func forwardhooktasknew(hkt *fedcom.Hooktaskqst) {
	var hki = hkt.Hki
	log.Println("newing", hki.DbgStrs())

	var hookfwded = strings.HasSuffix(hki.Content, fedcom.FediNohookfwd)

	switch hki.Feditype {
	case "slack": // => misskey,nostr,xmpp?,
		var err error
		var nostrchan string
		var channame = envcfg.Slkchanmap[hki.Channel]
		var newmskyid, newnostrid string
		gopp.TruePrint(true, "nohookfwd", hookfwded, channame, hki.Content)
		var picurls = hki.Picurls // []string
		var picurlscc = strings.Join(picurls, " ")
		var utags = map[string]string{"slackid": hki.Srcid}
		var content = fmt.Sprintf("%s: %s %s %s %s", hki.Seenuser, hki.Content, picurlscc, fedcom.FediMsgUnvidSnip(hki.UnvidPick()), fedcom.FediNohookfwd)
		if hookfwded {
			content = fmt.Sprintf("%s: %s %s", hki.Seenuser, hki.Content, picurlscc)
		}

		if false { // 先停掉，然后看看有没有其他办法
			go trymaptomtxproc2(hki)
		}
		if false {
			go trymaptomtxproc(hki)
		}
		if true {
			rcs := bkd.FediMsgMapBySimilary(hki.Content, fedcom.FediTypeMatrix, time.UnixMilli(hki.Mtimems))
			rc, cv := bkd.FediMsgSimilaryResolve(rcs)
			if len(rc) > 0 && cv == 1.0 {
				gopp.Infop("must got", cv, fedcom.FediTypeMatrix, rc, hki.DbgStrs())
				var sql = "update messages set slackid='%s' where feditype='%s' and %sid='%s' order by id desc limit 1"
				sql = fmt.Sprintf(sql, hki.Srcid, fedcom.FediTypeMatrix, fedcom.FediTypeMatrix, rc)
				resp, err := bkd.Htdbrun(sql)
				gopp.ErrPrint(err, sql, resp)
			} else if len(rc) > 0 && cv > 0.8 {
				gopp.Infop("maybe got", cv, fedcom.FediTypeMatrix, rc, hki.DbgStrs())
			} else {
				// nothing
			}
		}
		if hki.Unvid != 0 {
			var sql = "update messages set slackid='%s' where id=%d limit 1"
			sql = fmt.Sprintf(sql, hki.Srcid, hki.Unvid)
			resp, err := bkd.Htdbrun(sql)
			gopp.ErrPrint(err, sql, resp)
		}
		//	var mtxchanid = envvars.mtxchanmap[channame]
		//	gopp.ZeroPrint(mtxchanid, channame)
		//	mtxevtid, err := bkd.MatrixTryGetRecentEventIDByContent(envvars.mtxaccesstoken, mtxchanid, hki.Content)
		//	gopp.ErrPrint(err, channame, mtxchanid, gopp.SubStr(hki.Content, 32))
		//	gopp.TruePrint(mtxevtid != "", "got mtxevtid", mtxevtid, channame, mtxchanid, gopp.SubStr(hki.Content, 32))
		err = nil

		//if hookfwded { break } // quick break
		for _, proto := range forwarders.Keys() {
			if proto == hki.Feditype { continue }
			fwder, ok := forwarders.Get(proto)
			if !ok {continue}
			if !fwder.Enabled(){continue}
			if fwder.Roomid(channame) == "" {continue}

		}

		if channame == "rsshub" || channame == "mmca" {
			// only use first pair
			for instance, token := range envcfg.Mskytokens {
				// todo 解决循环转发再开启
				if !hookfwded && hki.Seenuser != "vatic" && channame == "mmca" {
					newmskyid, err = bkd.MskySendNote(instance, token, true, content, picurls)
					gopp.ErrPrint(err, newmskyid, instance, true)
					if err != nil {
					} else {
					}
				}
				if err == nil {
					break
				}
			}
			// 由于nostr可能超时，这里先update一次
			if false {
				var sql = fmt.Sprintf("update messages set misskeyid='%s', nostrid='%s' where %sid='%s' limit 3", newmskyid, newnostrid, hki.Feditype, hki.Srcid)
				resp, err := bkd.Htdbrun(sql)
				gopp.ErrPrint(err, sql, resp)
				log.Println("update httpdb", err == nil, channame, hki.Mydbid, hki.Srcid, newmskyid, newnostrid, resp, gopp.SubStr(content, 56))
			}

			nostrchan = envcfg.Nostrchanmap[channame]
			if envcfg.Nostrseckey == "" || nostrchan == "" {
				// senddblog("invalid param", err, channame, nostrchan, content)
				log.Println("invalid param", err, channame, nostrchan, content)
			}
			// evtobj, err := bkd.NostrSendtoPublicChannel(envvars.nostrseckey, nostrchan, content, utags)
			evtobj, err := bkd.NostrPackPubchanEvent(envcfg.Nostrseckey, nostrchan, content, utags)
			gopp.ErrPrint(err, channame, evtobj)

			newnostrid = evtobj.GetID()
			bkd.Htkvset(evtobj.GetID(), evtobj, fedcom.HookxpItemExpire)
			go bkd.NlyPostJsonProc("/nostr/sendevent", bkd.NostrEventDupNoextra(evtobj), nil)
			{
				// dryrun now, params not enough
				name := "/nostr/sendevent"
				value := bkd.NostrEventDupNoextra(evtobj)
				err = bkd.JobQ().Enqueuex(name, value, fedcom.HookxpItemExpire, rand.Int()%7+1)
				gopp.ErrPrint(err)

			}

			if true && channame == "mmca" && newmskyid != "" { // todo misskeyid maybe empty
				var sql = fmt.Sprintf("update messages set misskeyid='%s', nostrid='%s' where %sid='%s' limit 3", newmskyid, newnostrid, hki.Feditype, hki.Srcid)
				resp, err := bkd.Htdbrun(sql)
				gopp.ErrPrint(err, sql, resp)
				gopp.Infop("update httpdb", err == nil, channame, hki.Mydbid, hki.Srcid, newmskyid, newnostrid, resp, gopp.SubStr(content, 56))
			} else if true {
				var sql = fmt.Sprintf("update messages set nostrid='%s' where %sid='%s' limit 3", newnostrid, hki.Feditype, hki.Srcid)
				resp, err := bkd.Htdbrun(sql)
				gopp.ErrPrint(err, sql, resp)
				gopp.Infop("update httpdb", err == nil, channame, hki.Mydbid, hki.Srcid, newmskyid, newnostrid, resp, gopp.SubStr(content, 56))

			}
			go nlyPostJsonProcDbReplica("messages", fmt.Sprintf("%sid='%s'", hki.Feditype, hki.Srcid))

		} else if channame == "ytblp" || channame == "devops" {
			// 暂时关闭吧，被好多relay给block了
			if false {
				log.Println(err, channame, envcfg.Nostrpubkeys)
				content = fmt.Sprintf("%s@%s: %s", hki.Seenuser, channame, hki.Content)
				evtids, err := bkd.NostrSendtoPeerMap(envcfg.Nostrseckey, envcfg.Nostrpubkeys, content)
				if err != nil {
					log.Println(err, channame, envcfg.Nostrpubkeys, evtids)
				}
			}
			if false && hki.Channame == fedcom.FediChanDevops { // privmsg in pubchan
				channame += "enc"
				nostrchan = envcfg.Nostrchanmap[channame]
				if envcfg.Nostrseckey == "" || nostrchan == "" {
					// senddblog("invalid param", err, channame, nostrchan, content)
					log.Println("invalid param", err, channame, nostrchan, content)
				}
				enctxt, err := bkd.NostrCustomEncryptContent(nostrchan, content)
				gopp.ErrPrint(err, channame, nostrchan)
				// for testing
				// enctxt = hki.Content + " " + enctxt
				evtobj, err := bkd.NostrPackPubchanEvent(envcfg.Nostrseckey, nostrchan, enctxt, utags)
				gopp.ErrPrint(err, channame, nostrchan, evtobj)
				newnostrid = evtobj.GetID()
				log.Println(err, channame, newnostrid, nostrchan, gopp.SubStr(enctxt, 32), envcfg.Nostrpubkeys)
				bkd.Htkvset(evtobj.GetID(), evtobj, fedcom.HookxpItemExpire)

			}
			if true /*&& (hki.Channame == bkd.FediChanYtblp || hki.Channame == bkd.FediChanDevops)*/ { // privmsg in privchan, experimental/testing
				var peers = nostrprivchanpeers(hki.Channame)
				yt002seckey := envcfg.Nostrseckey
				evo, err := bkd.NostrPackPeersEvent(yt002seckey, peers, hki.Content)
				gopp.ErrPrint(err)
				// log.Println(evo)

				// ev2, err := bkd.NostrPackSealedGossipEvent(evo)
				// gopp.ErrPrint(err)
				// log.Println(ev2)

				ev2js, err := json.Marshal(evo)
				gopp.ErrPrint(err)

				privchanhex := envcfg.Nostrchanmap[channame]
				nostrchan = privchanhex
				// log.Println(channame, nostrchan, len(peers), peers, gopp.SubStr(hki.Content, 56), len(envcfg.MstdmskyNostrpubkeys), envcfg.MstdmskyNostrpubkeys, os.Getenv("mstdmskynostrpubkeys"))
				var expiredur time.Duration
				if hki.Channame == fedcom.FediChanDevops {
					expiredur = fedcom.DevopsItemExpire
				}
				ev3, err := bkd.NostrPackPrivchanEvent(yt002seckey, privchanhex, string(ev2js), expiredur, nil)
				// ev3, err := bkd.NostrPackPrivchanEvent(yt002seckey, peers[0], string(ev2js), nil)
				gopp.ErrPrint(err)
				// log.Println(ev3)
				if err == nil {
					newnostrid = ev3.GetID()
					log.Println(err, channame, newnostrid, nostrchan, gopp.SubStr(string(ev2js), 32), peers)
					bkd.Htkvset(ev3.GetID(), ev3, fedcom.HookxpItemExpire)
					go bkd.NlyPostJsonProc("/nostr/sendevent", bkd.NostrEventDupNoextra(ev3), nil)

					{
						// dryrun now, params not enough
						name := "/nostr/sendevent"
						value := bkd.NostrEventDupNoextra(ev3)
						err = bkd.JobQ().Enqueuex(name, value, fedcom.HookxpItemExpire, rand.Int()%7+1)
						gopp.ErrPrint(err)

					}
				}
			}

			if true {
				var sql = fmt.Sprintf("update messages set nostrid=\"%s\" where %sid=\"%s\" limit 3", newnostrid, hki.Feditype, hki.Srcid)
				resp, err := bkd.Htdbrun(sql)
				gopp.ErrPrint(err, sql, resp)
				log.Println("update httpdb", err == nil, channame, hki.Mydbid, hki.Srcid, newnostrid, resp, gopp.SubStr(content, 56))
			}

			// only use first pair
			for instance, token := range envcfg.Mskytokens {
				// todo 解决循环转发再开启
				if false && !hookfwded && hki.Seenuser != "vatic" {
					newmskyid, err = bkd.MskySendNoteToUsers(instance, token, envcfg.Mskyids, content, picurls)
					if err != nil {
						log.Println(err, newmskyid, instance, envcfg.Mskyids)
					}
				}
				if err == nil {
					break
				}
			}
		}
		gopp.ErrPrint(err, channame, err, content)
		var dbgpfx = gopp.GetCallerInfo(1)
		senddblog("000", dbgpfx, err, newmskyid, channame, nostrchan, content)

	case "misskey": // => matrix
		if hookfwded {
			break
		}
		// add suffix MskyNohookfwd to avoid loop forward
		var content = fmt.Sprintf("[%s] %s %s %s", hki.Fedisite, hki.Content, fedcom.FediMsgUnvidSnip(hki.UnvidPick()), fedcom.FediNohookfwd)
		var channame = hki.Channame
		var mtxchan = envcfg.Mtxchanmap[hki.Channame]
		var bdata, err = bkd.MatrixSendMessage(envcfg.Mtxaccesstoken, mtxchan, content, hki.Srcurl)
		gopp.ErrPrint(err, channame, mtxchan)
		if err != nil {
		} else {
			jso, err := spjson.NewJson(bdata)
			gopp.ErrPrint(err, len(bdata), string(bdata))
			var mtxid = jso.Get("event_id").MustString()
			var sql = fmt.Sprintf("update messages set matrixid=\"%s\" where %sid=\"%s\" limit 3", mtxid, hki.Feditype, hki.Srcid)
			resp, err := bkd.Htdbrun(sql)
			gopp.ErrPrint(err, sql, resp)
			log.Println("update httpdb", channame, hki.Mydbid, hki.Srcid, len(bdata), string(bdata), sql)

		}
		var dbgpfx = gopp.GetCallerInfo(1)
		senddblog("000", dbgpfx, err, channame, content, "rsplen", len(bdata))

	}

}

// ////////////

func getCallerChain() []string {
	var chain []string

	// 1. 这里只分配 3 个单位的长度，限制捕获深度
	pcs := make([]uintptr, 3)

	// Skip 2: 跳过 runtime.Callers 和 getCallerChain 自身
	n := runtime.Callers(2, pcs)
	if n == 0 {
		return chain
	}

	frames := runtime.CallersFrames(pcs[:n])

	for {
		frame, more := frames.Next()

		str := fmt.Sprintf("%s:%d:%s", frame.File, frame.Line, frame.Function)
		chain = append(chain, str)

		// 这里的判断会自动处理不足 3 层的情况
		if !more {
			break
		}
	}

	return chain
}

func senddblog(args ...any) {

	var nowt = time.Now()
	var logstr = gopp.PackArgs(args...)

	var extra = "file:line funcname"
	extra = gopp.GetCallerInfo(2)
	extra = strings.Join(getCallerChain(), " # ")

	var saveurl = bkd.Sfhtdburl
	var sql = "insert into weblogs(ctime, stime, extra, log) values (:ctime, :stime, :extra, :log)"
	var data = map[string]any{
		"nowt":  nowt.String(),
		"sqlty": "prepare",
		"sql":   sql,
		"binds": map[string]any{
			":ctime": nowt.UnixMilli(),
			":stime": fedcom.TimeRfc3389ms(nowt), // nowt.String(),
			":extra": extra,
			":log":   logstr,
		},

		"cbdata": map[string]any{
			"timems": nowt.UnixMilli(),
		},
	}
	data["bindtys"] = fedcom.GetPdoBindtys(data["binds"])

	var headers = url.Values{
		"content-type": []string{"application/json"},
		"ezauth":       []string{envcfg.Sqlpxyezauth},
	}

	// 429 Too Many Requests
	if true {
		log.Println(extra, args)
		bkd.Cdlog(extra + " " + logstr)
		return
	}

	var bdata, err = httpPost(saveurl, headers, data)
	gopp.ErrPrint(err, len(bdata), "save http dblog error", data)
	// log.Println("Savedblog", err, string(bdata))
	if err != nil {
		log.Println(err, data)
	} else {
		// log.Println(err, data, string(bdata))
		jso, err := spjson.NewJson(bdata)
		gopp.ErrPrint(err)
		if err == nil {
			lastid := gopp.MustInt64(jso.Get("lastinsertid").MustString())
			gopp.ZeroPrint(lastid, "dblog", lastid, jso.Get("lastinsertid"))
			if lastid != 0 {
				go nlyPostJsonProcDbReplica("weblogs", fmt.Sprintf("id=%d", lastid))
			}
		}
	}
}

// todo load mtx channel recent messages about 10-20
// todo check nostr nip features
func adminhandler(w http.ResponseWriter, r *http.Request) {
	bkd.AdminIndexHandler(w, r)

	delnostrid := r.Form.Get("delnostrid")
	if delnostrid != "" {
		evt, err := bkd.NostrPackDeleteNote(envcfg.Nostrseckey, delnostrid)
		gopp.ErrPrint(err, delnostrid)
		_, err = bkd.NostrBroadcastEvent(evt, true)
		gopp.ErrPrint(err, delnostrid)
	}

}

func dosomelazywork(r *http.Request) {

}

func respcommheader(w http.ResponseWriter, r *http.Request) {
	hthdr := fedcom.MakeCommHttpRespHeader(r)
	hthdr.Set("bizname", envcfg.Mynode + "EEE")
	hthdr.Set("InitLoaded", fmt.Sprintf("%v", envcfg.InitLoaded))
	fedcom.SendCommHttpRespHeader(w, hthdr)
}

// cause some error, dont use
func closeresper(w http.ResponseWriter) {
	// close connect and do more work
	hj, ok := w.(http.Hijacker)
	if ok {
		// Hijack the rw.
		conn, _, err := hj.Hijack()
		if err != nil {
			// handle error
			log.Println(err)
		} else {
			// Close the hijacked raw tcp connection.
			if err := conn.Close(); err != nil {
				// handle error
				log.Println(err)
			}
		}
	}
}

// 大概只能保活几分钟？？？？？
func bgonceprocfn() {
	for {
		time.Sleep(5 * time.Second)
		bgcnter++
	}
	if false {
		bkd.Dummy()
	}
}

var bgproconce = sync.Once{}
var bgcnter = 0
var starttime = time.Now()
var exepath = envcfg.Exepath
var Commit = "none"
var mineip = ""
var mynode = envcfg.Mynode //  "none" // which platform or local

func init() {
	initlog()
	fedcom.TryImproveRunEnv()
	htr = bkd.SetAllHandler()
	go hooktaskproc()
	go bgonceprocfn()
	// go reportself()
	// go ltcronself()
}

/////////////////////////

// depcreated
func mainhttppost() {
	hturl := "https://example.com/api"
	requestBody := map[string]any{
		"key1": "value1",
		"key2": "value2",
	}

	responseData, err := httpPost(hturl, nil, requestBody)
	if err != nil {
		fmt.Printf("Error making POST request: %v\n", err)
		return
	}

	var responseMap map[string]any
	if err := json.Unmarshal(responseData, &responseMap); err != nil {
		fmt.Printf("Error parsing JSON response: %v\n", err)
		return
	}

	fmt.Printf("Response data: %v\n", responseMap)
}

func httpPost(hturl string, headers url.Values, datamap any) ([]byte, error) {
	return fedcom.HttpPostJson(hturl, headers, datamap)
}

func dummyyyyy() {
	// Log as JSON instead of the default ASCII formatter.
	log.SetFormatter(&log.JSONFormatter{})

	// Output to stdout instead of the default stderr
	// Can be any io.Writer, see below for File example
	log.SetOutput(os.Stdout)

	// Only log the warning severity or above.
	log.SetLevel(log.WarnLevel)
	log.Println(mautx.Version)

}

func initlog() {
	// Log as JSON instead of the default ASCII formatter.
	// log.SetFormatter(&log.JSONFormatter{})
	formatter := logrus.TextFormatter{
		CallerPrettyfier: func(f *runtime.Frame) (string, string) {
			filename := path.Base(f.File)
			// fields := strings.Split(f.Function, "/")
			cnt := strings.Count(f.Function, "/")
			pos := -1
			if cnt >= 2 {
				pos = strings.LastIndex(f.Function, "/")
				pos = strings.LastIndex(f.Function[:pos], "/")
			}
			return fmt.Sprintf("%s()", f.Function[pos+1:]), fmt.Sprintf("%s:%d", filename, f.Line)
		},
	}

	log.SetReportCaller(true)
	// formatter.Package = true
	formatter.DisableQuote = true
	formatter.DisableTimestamp = false
	formatter.FullTimestamp = true
	formatter.TimestampFormat = "2006-01-02 15:04:05.999"
	log.SetFormatter(&formatter)

	// Output to stdout instead of the default stderr
	// Can be any io.Writer, see below for File example
	log.SetOutput(os.Stdout)

	// Only log the warning severity or above.
	log.SetLevel(log.DebugLevel)
}

// webapp.io and local and vm entry
func Xmain() {

	log.Println("started", envcfg.Mynode, time.Now())
	port1 := gopp.IfElseInt(envcfg.Mynode == envcfg.FediNodeLocal ||
		envcfg.Mynode == envcfg.FediNodeEnvsnet, 3080, 80)
	go halohtmain(port1, "/")
	go halohtmain(1443, "/keep")

	// 2、3、5、7、11、13、17、19、23、29、31、37、41、43、47、53、59、61、67、71、73、79、83、89、97
	for no := 0; ; no++ {
		time.Sleep(89 * time.Second)
		var nowt = time.Now()
		var dur = nowt.Sub(starttime)
		if dur > 50*time.Second {
			//break
		}
		log.Println("progress", no, dur)
	}

	log.Println("finished", time.Now())
}

func Matrixmain() {

	log.Println("started", time.Now())

	{
		mtxuid := "@" + envcfg.Mtxusername + ":" + envcfg.Mtxserver
		mtxcli, err := mautx.NewClient(envcfg.Mtxserver, id.UserID(mtxuid), envcfg.Mtxaccesstoken)
		log.Println(mtxcli, err)
		var client = mtxcli
		rl, err := readline.New("[no room]> ")
		if err != nil {
			panic(err)
		}
		defer rl.Close()

		var lastRoomID id.RoomID

		syncer := client.Syncer.(*mautrix.DefaultSyncer)
		syncer.OnEventType(event.EventMessage, func(ctx context.Context, evt *event.Event) {
			lastRoomID = evt.RoomID
			log.Println(evt)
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
				if err == nil {
					lastRoomID = evt.RoomID
					log.Println(evt)
					// rl.SetPrompt(fmt.Sprintf("%s> ", lastRoomID))
					// log.Info().
					// 	Str("room_id", evt.RoomID.String()).
					// 	Str("inviter", evt.Sender.String()).
					// 	Msg("Joined room after invite")
				} else {
					log.Println(err, evt)
					// 	log.Error().Err(err).
					// 		Str("room_id", evt.RoomID.String()).
					// 		Str("inviter", evt.Sender.String()).
					// 		Msg("Failed to join room after invite")
				}
			}
		})

		// cryptoHelper, err := cryptohelper.NewCryptoHelper(client, []byte("meow"), *database)
		// if err != nil {
		// 	panic(err)
		// }

		// You can also store the user/device IDs and access token and put them in the client beforehand instead of using LoginAs.
		//client.UserID = "..."
		//client.DeviceID = "..."
		//client.AccessToken = "..."
		// You don't need to set a device ID in LoginAs because the crypto helper will set it for you if necessary.
		// cryptoHelper.LoginAs = &mautrix.ReqLogin{
		// 	Type:       mautrix.AuthTypePassword,
		// 	Identifier: mautrix.UserIdentifier{Type: mautrix.IdentifierTypeUser, User: *username},
		// 	Password:   *password,
		// }
		// If you want to use multiple clients with the same DB, you should set a distinct database account ID for each one.
		//cryptoHelper.DBAccountID = ""
		// err = cryptoHelper.Init(context.TODO())
		// if err != nil {
		// 	panic(err)
		// }
		// Set the client crypto helper in order to automatically encrypt outgoing messages
		// client.Crypto = cryptoHelper

		// log.Info().Msg("Now running")
		syncCtx, cancelSync := context.WithCancel(context.Background())
		var syncStopWait sync.WaitGroup
		syncStopWait.Add(1)

		go func() {
			err = client.SyncWithContext(syncCtx)
			defer syncStopWait.Done()
			if err != nil && !errors.Is(err, context.Canceled) {
				panic(err)
			}
		}()

		for {
			// 2、3、5、7、11、13、17、19、23、29、31、37、41、43、47、53、59、61、67、71、73、79、83、89、97
			time.Sleep(53 * time.Second)
			log.Println("mtxsync...")
			if false {
				line, err := rl.Readline()
				if err != nil { // io.EOF
					break
				}

				if lastRoomID == "" {
					// log.Error().Msg("Wait for an incoming message before sending messages")
					log.Println("Wait for an incoming message before sending messages")
					continue
				}
				resp, err := client.SendText(context.TODO(), lastRoomID, line)
				if err != nil {
					// log.Error().Err(err).Msg("Failed to send event")
					log.Println(err, "Failed to send event")
				} else {
					// log.Info().Str("event_id", resp.EventID.String()).Msg("Event sent")
					log.Println("event_id", resp.EventID.String(), "Event sent")
				}
			}
		}
		cancelSync()
		syncStopWait.Wait()
		// err = cryptoHelper.Close()
		// if err != nil {
		// 	log.Error().Err(err).Msg("Error closing database")
		// }

	}

	log.Println("finished", time.Now())
}

func halohtmain(port int, pinfo string) {
	// http.HandleFunc("/", halohandler)
	//http.HandleFunc(pinfo, halohandler)
	log.Println("Listening", pinfo, port, os.Getenv("PORT"))
	http.HandleFunc(pinfo, Handler)
	// log.Fatal(http.ListenAndServe(":80", nil))
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), nil))
}
