package backend

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

// 一种实现是使用cron，不过有延迟, 1min
// 一种实现是使用pubsub平台，不过系统就变更复杂了
// 做异步的后处理，像nostr的广播
func Hookxphandler(w http.ResponseWriter, r *http.Request) {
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
		val, err := Htkvgetq()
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
			err = Htkvdel(key)
			gopp.ErrPrint(err, key)
			var okrelays []string

			var nev NostrEvent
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
					resp, err := Htdbrun(sql)
					gopp.ErrPrint(err, sql)
					gopp.ZeroPrint(len(resp.MustArray()), sql, key)
					myrelays = resp.GetIndex(0).Get("digest").MustString()
					nostrid = resp.GetIndex(0).Get("nostrid").MustString()

					e, err := NostrPackDeleteNote(envcfg.Nostrseckey, nostrid)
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
				rtrelays, err := NostrNjumpEventRelays(nostrid)
				gopp.ErrPrint(err, rtrelays, nostrid)
				gopp.ZeroPrint(nostrid, key, nev)
				gopp.ZeroPrint(len(myrelays), key, nev)
				if myrelays == "" && len(rtrelays) > 0 {
					// log.Println("empty old relays, try rtrelays", rtrelays)
					// myrelays = strings.Join(rtrelays, ",")
				}
				if myrelays == "" {
					_, err = NostrBroadcastEvent(&nev, true)
					gopp.ErrPrint(err, key, nev)
				} else {
					_, err = NostrBroadcastEventManualRelays(&nev, strings.Split(myrelays, ","))
					gopp.ErrPrint(err, nev, myrelays)
					log.Println("perform delete", err == nil, nostrid, myrelays, "rtrelays", rtrelays)
				}
			} else {

				okrelays, err = NostrBroadcastEvent(&nev, true)
				gopp.ErrPrint(err, key, len(value))
				gopp.ZeroPrint(len(okrelays), "maybe broadcast error", err, nev)
				if len(okrelays) > 0 {
					sentlist := strings.Join(okrelays, ",")
					// todo and digest=""
					var sql = "update messages set digest='%s' where nostrid='%s'    limit 3"
					sql = fmt.Sprintf(sql, sentlist, key)
					resp, err := Htdbrun(sql)
					gopp.ErrPrint(err, resp)
				}
			}
			go NlyPostJsonProc("/nostr/sendevent", NostrEventDupNoextra(&nev), nil)
			go nlyPostJsonProcDbReplica("messages", fmt.Sprintf("nostrid='%s'", key))
			if err == nil {
				cnt++
			} else {
				Htkvundel(key)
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
