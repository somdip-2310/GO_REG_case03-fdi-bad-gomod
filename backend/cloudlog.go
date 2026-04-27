package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
	"bytes"
	"net/http"

	spjson "github.com/bitly/go-simplejson"
	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/jackc/puddle/v2"
	"github.com/kitech/gopp"

	"github.com/juju/ratelimit"
)

// usage:
// just call Cdlog(...)

// log entry
func Cdlog(args ...any) {
	s := gopp.PackArgs(args...)
	asynccloudlogprovider(s)
}

// /////////////////////
// current dryrun mode
var cdlogpool = newCdlogPool() // *puddle.Pool[*cdlogconn]

type cdlogconn struct {
	fedcom.Concurrentpoolbase

	// session data
	table   string
	condsql string
}

func newCdlogPool() *puddle.Pool[*cdlogconn] {
	var cfg = &puddle.Config[*cdlogconn]{}
	cfg.MaxSize = 3
	var cnter = 10000
	cfg.Constructor = func(ctx context.Context) (res *cdlogconn, err error) {
		cnter++
		res = &cdlogconn{}
		res.Seqno = cnter
		res.Name = fmt.Sprintf("cdlogconn%d", cnter)
		res.Ctime = time.Now()
		return res, nil
	}
	cfg.Destructor = func(res *cdlogconn) {
		log.Println("dtor", res.Name, time.Since(res.Btime))
	}

	pool, err := puddle.NewPool[*cdlogconn](cfg)
	gopp.ErrPrint(err)
	if err != nil {
	}

	return pool
}

// ///////////
var cdlogbulkflushcnt = 13
var cdlogbulkflushdur = 7 * time.Second

// 实现非长时间goroutine版本，每次刷新完就退出
// todo redeploy 会丢失日志
// 入队，或者开启刷新缓存发送数据的goroutine
// var cdlogbulkpool = LimitCacherNew[string](cdlogbulkflushcnt, cdlogbulkflushdur, cdlogbulkflushrunner)
var cdlogbulkpool = gopp.LimitCacherNew[string](cdlogbulkflushcnt, cdlogbulkflushdur, cdlogbulkflushrunner)

type LimitCacher[T any] struct {
	first  int32
	ch     chan T
	Maxcnt int
	timeo  time.Duration
	tick   *time.Ticker

	// call when full or timeo
	// eventfn func(vals []T, full bool, timeo bool)
	// eventfn func(vals []T)
	eventfnx any

	Stat struct {
		InrunCount int32
		TotalCount int
		FullCount  int
		TimeoCount int
	}
}

// notify full or timeo
func LimitCacherNew[T any, FT func([]T) | func([]T, bool, bool)](max int, timeo time.Duration, notifyfn FT) *LimitCacher[T] {
	me := &LimitCacher[T]{}
	me.first = 1
	me.ch = make(chan T, max*3)
	me.Maxcnt = max
	me.eventfnx = notifyfn
	me.timeo = timeo
	me.tick = time.NewTicker(timeo)
	return me
}

func (me *LimitCacher[T]) Add(v T) {
	if atomic.CompareAndSwapInt32(&me.first, 1, 0) {
		go me.readtickproc()
	}
	me.ch <- v
	if len(me.ch) >= me.Maxcnt {
		me.notify(true, false)
	}
}
func (me *LimitCacher[T]) notify(full bool, timeo bool) {
	var chlen = len(me.ch)
	var vals []T
	for i := 0; i < me.Maxcnt && i < chlen; i++ {
		v := <-me.ch
		vals = append(vals, v)
	}
	// lftlen := len(me.ch)
	// log.Println("condok", "full", full, "timeo", timeo, "chlen", chlen, "lftlen", lftlen)
	if len(vals) > 0 {
		if me.eventfnx != nil {
			go func() {
				atomic.AddInt32(&me.Stat.InrunCount, 1)
				defer atomic.AddInt32(&me.Stat.InrunCount, -1)
				switch fn := me.eventfnx.(type) {
				case func([]T, bool, bool):
					fn(vals, full, timeo)
				case func([]T):
					fn(vals)
				}

			}()
		} else {
			log.Println("eventfn not set", me.eventfnx == nil)
		}
	}
	if timeo {
		cdlog_chantrypop1(me.ch)
		//me.tick.Reset(me.timeo)
		go me.readtickproc()
	}
}
func (me *LimitCacher[T]) readtickproc() {
	select {
	case tm, ok := <-me.tick.C:
		// log.Println(tm, ok)
		if tm.IsZero() || !ok {
			break
		}
		me.notify(false, true)
	}
}
func (me *LimitCacher[T]) Flush() {
	me.notify(false, false)
}

// ///////
func cdlogbulkflushrunner(contents []string, full bool, timeo bool) {
	cloudlogbulksender(contents)
}

func cdlog_chantrypop1[T any](c <-chan T) (v T) {
	select {
	default:
	case v = <-c:
	}
	return
}

/////

func init() {
	if envcfg.Mynode == "local" ||
		envcfg.Mynode == envcfg.FedinNodeAndroid ||
		runtime.GOOS == "android" {
	} else {
		gopp.SetLogPrintFunc(false, gopplogprivider)
		// gopp.TruePrint(true, "heheh test")
	}
}

func gopplogprivider(content string) {
	asynccloudlogprovider(content)
}
func logrusprovider(content string) {
	asynccloudlogprovider(content)
}
func asynccloudlogprovider(content string) {
	pfx := gopp.GetCallerInfo(3)
	if strings.Contains(pfx, "/gopp.") {
		pfx = gopp.GetCallerInfo(4)
	}
	content = fmt.Sprintf("[%s] %s %s", envcfg.Mynode, pfx, content)
	// go func(s string) { cloudlogsender(s) }(content)
	cdlogbulkpool.Add(content) // for bulk flush

}

var cdlogrl = ratelimit.NewBucket(50*time.Millisecond, 30)

func cloudlogsender(content string) {
	cdlogrl.Wait(1)

	// dryrun acquire connection
	{
		if err := cdlogpool.CreateResource(context.TODO()); err != nil {
			fmt.Println(err, "cdlog conn full ccc", *cdlogpool.Stat())
		}
		vconn, err := cdlogpool.TryAcquire(context.TODO())
		// gopp.ErrPrint(err, "cdlogconn full") // maybe cycle
		if err != nil {
			fmt.Println(err, "cdlog conn full aaa", *cdlogpool.Stat())
		}
		if err == nil {
			vconn.Value().Btime = time.Now()
			// vconn.Value().table = table
			// vconn.Value().condsql = condsql
			defer vconn.Release()
		}
	}

	var s = content

	var nowt = time.Now()
	var succnum = 0
	var errs = map[string]string{}
	var btime = nowt

	err := Logflare(s)
	errs["Logflare"] = fmt.Sprintf("%v %v", time.Since(btime), err)
	succnum += fedcom.Toint(err == nil)

	btime = time.Now()
	err = Sematext(s)
	errs["Sematext"] = fmt.Sprintf("%v %v", time.Since(btime), err)
	succnum += fedcom.Toint(err == nil)

	btime = time.Now()
	err = Sumologic(s)
	errs["Sumologic"] = fmt.Sprintf("%v %v", time.Since(btime), err)
	succnum += fedcom.Toint(err == nil)

	btime = time.Now()
	err = Edgeone(s)
	errs["Edgeone"] = fmt.Sprintf("%v %v", time.Since(btime), err)
	succnum += fedcom.Toint(err == nil)

	if time.Since(nowt) > 4*time.Second || succnum != 3 {
		fmt.Printf("cdlog send %d/4 too long %v or error %v\n", succnum, time.Since(nowt), errs)
	}

}

func cloudlogbulksender(content []string) {

	var nilerr error
	var nilerrstr = fmt.Sprintf(" %v", nilerr)
	var ups = map[string]int{"Logflare": 0, "Sematext": 0, "Sumologic": 0, "Edgeone":1}

	for i := 0; i < 1; i++ {
		errs := cloudlogbulksenderimpl(content, ups)
		errcnt := 0
		for k, v := range errs {
			if strings.HasSuffix(v, nilerrstr) {
				ups[k] = 0
			} else {
				ups[k] = 1
				errcnt += 1
			}
		}
		if errcnt > 0 {
			continue
		} else {
			break
		}

	}
}

func cloudlogbulksenderimpl(content []string, ups map[string]int) map[string]string {
	cdlogrl.Wait(1)

	// dryrun acquire connection
	{
		if err := cdlogpool.CreateResource(context.TODO()); err != nil {
			fmt.Println(err, "cdlog conn full", *cdlogpool.Stat())
		}
		vconn, err := cdlogpool.TryAcquire(context.TODO())
		// gopp.ErrPrint(err, "cdlogconn full") // maybe cycle
		if err != nil {
			fmt.Println(err, "cdlog conn full", *cdlogpool.Stat())
		}
		if err == nil {
			vconn.Value().Btime = time.Now()
			// vconn.Value().table = table
			// vconn.Value().condsql = condsql
			defer vconn.Release()
		}
	}

	var s = content

	var nowt = time.Now()
	var succnum = 0
	var errs = map[string]string{}
	var btime = nowt
	var err error

	upname := "Logflare"
	if ups[upname] == 1 {
		err = LogflareBulk(s...)
		errs[upname] = fmt.Sprintf("%v %v", time.Since(btime), err)
		succnum += fedcom.Toint(err == nil)
	}

	upname = "Sematext"
	if ups[upname] == 1 {
		btime = time.Now()
		err = SematextBulk(s...)
		errs[upname] = fmt.Sprintf("%v %v", time.Since(btime), err)
		succnum += fedcom.Toint(err == nil)
	}

	upname = "Sumologic"
	if ups[upname] == 1 {
		btime = time.Now()
		err = SumologicBulk(s...)
		errs[upname] = fmt.Sprintf("%v %v", time.Since(btime), err)
		succnum += fedcom.Toint(err == nil)
	}

	upname = "Edgeone"
	if ups[upname] == 1 {
		btime = time.Now()
		err = EdgeoneBulk(s...)
		errs[upname] = fmt.Sprintf("%v %v", time.Since(btime), err)
		succnum += fedcom.Toint(err == nil)
	}

	if time.Since(nowt) > 4*time.Second || succnum != 3 {
		fmt.Printf("cdlog send %d/4 too long %v or error %v\n", succnum, time.Since(nowt), errs)
	}

	return errs
}

// https://api.jp.sumologic.com/docs/#section/Getting-Started/API-Endpoints
// https://api.jp.sumologic.com/api/

var logflrips = []string{"104.21.55.56", "172.67.144.216"} //, "2606:4700:3033::ac43:90d8", "2606:4700:3031::6815:3738"}

func Logflare(content string) error {
	var hturl = "https://api.logflare.app/logs?source=%s"
	hturl = fmt.Sprintf(hturl, envcfg.LogflareSrcid)

	var data = map[string]any{"mynode": envcfg.Mynode, "myip": envcfg.Mineip}
	data["event_message"] = content
	var hdr = url.Values{}
	hdr.Set("x-api-key", envcfg.LogflareApikey)
	hdr.Set("dialip", gopp.Randof(logflrips).Str())
	// log.Println(hdr)

	resp, err := fedcom.HttpPostJson(hturl, hdr, data)
	gopp.ErrPrint(err, len(content)) // err 中包含 , hturl)
	if err != nil {
		return err
	}

	jso, err := spjson.NewJson(resp)
	gopp.ErrPrint(err)
	// log.Println(jso)
	// {map[message:Logged!]}
	if jso.Get("message").MustString() == "Logged!" {
		return nil
	}

	return err
}

// https://docs.logflare.app/concepts/ingestion/#batching-your-events
/*
{
  "batch": [
    {"message": "your event message 1", "metadata": {...}},
    {"message": "your event message 2", "metadata": {...}},
    ...
  ]
}

respose:
{"message": "Logged!"}
*/

// works now.
func LogflareBulk(contents ...string) error {
	var hturl = "https://api.logflare.app/logs?source=%s"
	hturl = fmt.Sprintf(hturl, envcfg.LogflareSrcid)

	var datalist = []any{}
	for _, content := range contents {
		var data = map[string]any{"mynode": envcfg.Mynode, "myip": envcfg.Mineip}
		// data["event_message"] = content
		data["message"] = content
		datalist = append(datalist, data)
	}
	var batchdata = map[string]any{"batch": datalist}

	var hdr = url.Values{}
	hdr.Set("x-api-key", envcfg.LogflareApikey)
	hdr.Set("content-type", gopp.HttpCTJson)
	// log.Println(hdr)
	hdr.Set("dialip", gopp.Randof(logflrips).Str())

	resp, err := fedcom.HttpPostJson(hturl, hdr, batchdata)
	gopp.ErrPrint(err, len(contents), len(datalist)) // err 中包含 , hturl)
	if err != nil {
		return err
	}

	jso, err := spjson.NewJson(resp)
	gopp.ErrPrint(err)
	// log.Println(jso)
	// {map[message:Logged!]}
	if jso.Get("message").MustString() == "Logged!" {
		return nil
	} else {
		log.Println(jso)
	}

	return err
}

var semaips = []string{"52.2.65.179", "54.226.235.231"}

func Sematext(content string) error {
	var hturl = "https://logsene-receiver.sematext.com/%s/_doc/"
	hturl = fmt.Sprintf(hturl, envcfg.SematextApikey)

	var data = map[string]any{"mynode": envcfg.Mynode, "myip": envcfg.Mineip}
	data["message"] = content
	bcc, err := json.Marshal(data)
	gopp.ErrPrint(err)
	var hdr = url.Values{}
	// hdr.Set("content-type", HttpContentTypeXWWWUrlEncoded)
	hdr.Set("reqlen", gopp.ToStr(len(bcc)))
	hdr.Set("dialip", gopp.Randof(semaips).Str())
	// hdr = nil

	resp, err := fedcom.HttpPostRaw(hturl, hdr, bcc)
	gopp.ErrPrint(err, len(content)) // err 中包含 , hturl)
	// log.Println(string(resp))
	if err != nil {
		return err
	}

	jso, err := spjson.NewJson(resp)
	gopp.ErrPrint(err, string(resp))
	// log.Println(jso)
	// {map[acknowledged:true shards_acknowledged:true]}
	if jso.Get("acknowledged").MustString() == "true" {
		// ok
		return nil
	}

	return err
}

// https://sematext.com/docs/logs/index-events-via-elasticsearch-api/
// https://www.elastic.co/guide/en/elasticsearch/reference/current/docs-bulk.html

// works now, _index set as SematextApikey
func SematextBulk(contents ...string) error {
	var hturl = "https://logsene-receiver.sematext.com/%s/_bulk/?pretty"
	hturl = fmt.Sprintf(hturl, envcfg.SematextApikey)

	var fulldata = ""
	for i, content := range contents {
		var data = map[string]any{}

		data = map[string]any{"index": map[string]any{"_index": envcfg.SematextApikey}}
		bcc, err := json.Marshal(data)
		gopp.ErrPrint(err, i)
		fulldata += string(bcc) + "\n"

		data = map[string]any{"message": content}
		bcc, err = json.Marshal(data)
		gopp.ErrPrint(err, i)
		fulldata += string(bcc) + "\n"

		// break
	}
	// log.Println(fulldata)
	var hdr = url.Values{}
	hdr.Set("content-type", "application/x-ndjson")
	// hdr.Set("dialip", gopp.Randof(semaips).Str())
	// hdr.Set("Authorization", fmt.Sprintf("apiKey %s", envcfg.SematextApikey)) // 这个似乎不管用
	// hdr = nil
	// log.Println(hdr)

	resp, err := fedcom.HttpPostRaw(hturl, hdr, []byte(fulldata))
	gopp.ErrPrint(err, len(contents), gopp.SubStr(string(resp), 123))
	if err != nil {
		return err
	}

	jso, err := spjson.NewJson(resp)
	gopp.ErrPrint(err)
	//log.Println(jso, hturl)
	if jso != nil {
		if jso.Get("erros").MustBool() == true {
			log.Println(jso, hturl)
		}
	}
	return err
}

var sumoips = []string{"44.210.46.238", "44.212.186.158", "23.20.202.221", "18.208.15.187"}

func Sumologic(content string) error {
	return SumologicBulk(content)
}

// 每条消息一行，单条日志中间不能有换行，如果有换行会被自动转义
func SumologicBulk(lines ...string) error {
	var hturl = "https://endpoint4.collection.sumologic.com/receiver/v1/%s/%s"
	hturl = fmt.Sprintf(hturl, envcfg.SumologicSrcid, envcfg.SumologicApikey)

	var fulldata string
	for i, content := range lines {
		if i > 0 {
			fulldata += "\n"
		}
		fulldata += strings.ReplaceAll(content, "\n", "\\\n")
	}
	var hdr = url.Values{}
	// hdr = nil
	// hdr.Set("dialip", gopp.Randof(sumoips).Str())

	resp, err := fedcom.HttpPostRaw(hturl, hdr, []byte(fulldata))
	gopp.ErrPrint(err, len(fulldata), gopp.SubStr(string(resp), 1280))

	if len(resp) == 0 {
		// empty ok, 200 status ok
	}

	return err

}

/*
PostLog 提交日志到服务器

url:  日志服务地址，如 "http://localhost:8080/log?act=put"
line: 日志内容
from: 来源标识

示例:
  err := PostLog("http://localhost:8080/log?act=put", "hello world", "client1")
  if err != nil {
      fmt.Println(err)
  }
*/

func Edgeone(content string) error {
	err := EdgeoneBulk(content)
	return err
}
func EdgeoneBulk(contents ... string) error {
	url := "https://ggggg.edgeone.dev/log?act=put"
	line := strings.Join(contents, "\n")
	err := EdgeonePostLog(url, line, "fene")
	return err
}
	type LogEntry struct {
		Time time.Time `json:"Time"`
		Line string    `json:"Line"`
		From string    `json:"From,omitempty"`
	}
func EdgeonePostLog(url string, line string, from string) error {
	entry := LogEntry{
		Time: time.Now(),
		Line: line,
		From: from,
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed: %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}
	if !result["success"].(bool) {
		return fmt.Errorf("%v", result["errmsg"])
	}

	return nil
}
