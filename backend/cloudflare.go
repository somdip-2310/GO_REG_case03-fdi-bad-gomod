package backend

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	mrand "math/rand"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/envsh/fedind/fedcom"
	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
	"github.com/kitech/gopp"
	"github.com/nbd-wtf/go-nostr"
	cmap "github.com/orcaman/concurrent-map/v2"
)

/// cloudflare d1 database sqlpxy
/// protocol, websocket
/// 可以在一个连接上多次执行sql

const (
	SQLTY_RAW     = "raw"
	SQLTY_PREPARE = "prepare"
	SQLTY_SQLFILE = "sqlfile"
	SQLTY_EZKV    = "sqlkv"
)

// if sqlty= ezkv, sql=key, Binds.value=value,Binds.expire=expire
type SqlpxyParam struct {
	// 客户端有时不关心该id，调用时可以不填写
	Reqid string `json:"reqid"`
	Sqlty string `json:"sqlty"` // raw, prepare, sqlfile, sqlkv
	Sql   string `json:"sql"`
	// Binds   map[string]any `json:"binds"` // for mysql
	// Binds []any `json:"binds"` // for sqlite
	Binds   []any          `json:"binds"` // for all
	Bindtys map[string]any `json:"bindtys"`
	Cbdata  map[string]any `json:"cbdata"`
}
type SqlpxyResponse struct {
	Reqid     string           `json:"reqid"`
	Code      int              `json:"code"`
	Errmsg    string           `json:"msg"`
	Lastinsid int64            `json:"lastinsertid"`
	Rowcnt    int              `json:"rowcnt"`
	Rows      []map[string]any `json:"rows"` // todo safe rowat
	// Dtime     time.Duration    `json:"dtime"`
	Dtime  int64          `json:"dtime"` // ms
	Cbdata map[string]any `json:"cbdata"`
}

type Cfd1SqlpxyTransport interface {
	Connect() error
	Reconnect() error
	Close() error
	Closed() bool
	Ping() error
}

type Cfd1SqlpxyTransportWebsocket struct {
	uc *nostr.Connection
}
type Cfd1SqlpxyTransportHttp struct {
}

// ////////////
// sqlite syntax
type Cfd1WSSqlpxy struct {
	wsurl string
	wscon net.Conn
	d     *ws.Dialer
	x     *wsutil.Reader

	c2         *nostr.Connection
	waitresp   bool
	waitchans  cmap.ConcurrentMap[string, chan *SqlpxyResponse]
	lastconnts time.Time
	lastrecvts time.Time
	lastsql    string
	readprocst int32 // 0, 1, 2
	pingprocst int   // 0, 1, 2
	reconcnt   int

	pingtick *time.Timer
}

// func NewSqlpxyParam()

func NewCfd1WSSqlpxy(wsurl string) *Cfd1WSSqlpxy {
	me := &Cfd1WSSqlpxy{}
	me.wsurl = wsurl
	me.waitchans = cmap.New[chan *SqlpxyResponse]()
	return me
}

func (me *Cfd1WSSqlpxy) Connect() error {
	err := me.connectimpl()
	if err != nil {
		log.Println(err)
	}
	// go me.pingproc()

	return err
}
func (me *Cfd1WSSqlpxy) Reconnect() error {
	me.reconcnt++
	err := me.connectimpl()
	if err != nil {
		log.Println(err, me.reconcnt)
	}
	return err
}
func (me *Cfd1WSSqlpxy) connectimpl() error {
	var wsurl = me.wsurl
	var tlscfg = &tls.Config{}
	tlscfg.InsecureSkipVerify = true
	me.Close()
	con, err := nostr.NewConnection(context.TODO(), wsurl, nil, tlscfg)
	gopp.ErrPrint(err, wsurl)
	if err != nil {
		return err
	}

	atomic.StoreInt32(&me.readprocst, 1)
	me.lastconnts = time.Now()
	me.c2 = con
	// go me.readproc()
	return err
}
func (me *Cfd1WSSqlpxy) statstr() string {
	return fmt.Sprintf("rpst %v, reconcnt %v, lastrecv %v, lastconn %v, lastsql %v", me.readprocst, me.reconcnt, time.Since(me.lastrecvts), time.Since(me.lastconnts), me.lastsql)
}
func (me *Cfd1WSSqlpxy) Ping() error {
	pingreq := gopp.MapSA{"ping": gopp.TimeToFmt1Now()}
	scc := gopp.JsonMarshalMust(pingreq)
	err := me.c2.WriteMessage(context.TODO(), []byte(scc))
	gopp.ErrPrint(err, me.reconcnt, me.Closed(), scc)
	if err != nil && me.checkreconnerr(err) {
		err = me.Reconnect()
		if err != nil {
			log.Println(err, "reconn", me.reconcnt)
		}
	}
	if err != nil {
		return err
	}
	return nil
}
func (me *Cfd1WSSqlpxy) Closed() bool {
	return atomic.LoadInt32(&me.readprocst) == 2
}
func (me *Cfd1WSSqlpxy) Close() error {
	if me.c2 == nil {
		return nil
	}
	atomic.StoreInt32(&me.readprocst, 2)
	return me.c2.Close()
}

// 突然想起来，长时间的goroutine调度可能会延迟，还不能这么搞
// 要改成写一条请求，读取一条响应结果
func (me *Cfd1WSSqlpxy) readprocddd() {
	me.readprocst = 1
	defer func() { me.readprocst = 2 }()
	var nowt = time.Now()
	for {
		var rdbuf = bytes.NewBuffer(nil)
		err := me.c2.ReadMessage(context.TODO(), rdbuf)
		gopp.ErrPrint(err, me.statstr())
		// log.Println(rdbuf.Len(), len(rdbuf.Bytes()), string(rdbuf.Bytes()))
		if err != nil {
			if gopp.ErrHave(err, "use of closed network connection") {
				// good
			}
			break
		}
		me.lastrecvts = time.Now()

		var sprsp = &SqlpxyResponse{}
		err = json.Unmarshal(rdbuf.Bytes(), sprsp)
		gopp.ErrPrint(err)
		var reqid = sprsp.Reqid
		ch, ok := me.waitchans.Get(reqid)
		gopp.FalsePrint(ok, "key not found, timeouted???", reqid)
		if !ok {
		} else {
			// me.waitchans.Remove(reqid)
		}
		// log.Println("respto ch", reqid)
		ch <- sprsp
	}
	log.Println("done", time.Since(nowt))
}

func (me *Cfd1WSSqlpxy) readmsg(reqid string, tmo time.Duration) (*SqlpxyResponse, error) {
	var rdbuf = bytes.NewBuffer(nil)
	ctx, cancelfn := context.WithTimeout(context.TODO(), tmo)
	defer cancelfn()
	var btime = time.Now()
	err := me.c2.ReadMessage(ctx, rdbuf)
	gopp.ErrPrint(err, me.statstr(), time.Since(btime))
	// log.Println(rdbuf.Len(), len(rdbuf.Bytes()), string(rdbuf.Bytes()))
	if err != nil {
		if gopp.ErrHave(err, "use of closed network connection") {
			// good
		}
		// ws.ErrProtocolMaskUnexpected
		if gopp.ErrHave(err, "frames from server to client must be not masked") {
			// maybe server closed
		}
		return nil, err
	}
	me.lastrecvts = time.Now()

	var sprsp = &SqlpxyResponse{}
	err = json.Unmarshal(rdbuf.Bytes(), sprsp)
	gopp.ErrPrint(err)
	if reqid != sprsp.Reqid {
		// wtfffff
		log.Println("wtf reqid not same,", reqid, sprsp.Reqid)
	}
	return sprsp, err
}

// 突然想起来，长时间的goroutine调度可能会延迟，还不能这么搞
func (me *Cfd1WSSqlpxy) pingprocddd() {
	me.pingprocst = 1
	defer func() { me.pingprocst = 2 }()
	var iotimeoutcnt = 0
	for {
		gopp.SleepMs(9000)
		var sql = "select * from keyvals where id=-1 limit 1"
		var req = &SqlpxyParam{}
		req.Sql = sql
		req.Sqlty = "raw"
		resp, err := me.Exec(req)
		gopp.ErrPrint(err, me.statstr(), "timeoc", iotimeoutcnt, sql)
		if err != nil {
			if gopp.ErrHave(err, "failed to write message: use of closed network connection") {
				gopp.TruePrint(true, "reconn cfd1 ...", me.statstr())
				err = me.Reconnect()
				gopp.ErrPrint(err, me.statstr(), sql)
			} else if gopp.ErrHave(err, "i/o timeout") {
				iotimeoutcnt++
			} else if gopp.ErrHave(err, "Too many API requests by single worker invocation") {
				// what to do
			}
		} else {
			iotimeoutcnt = 0
			if resp != nil {
				if resp.Code != 0 {
					err = fmt.Errorf(resp.Errmsg)
					gopp.ErrPrint(err)
					if gopp.ErrHave(err, "Too many API requests by single worker invocation") {

					}
				}
			}
		}
	}
}

func (me *Cfd1WSSqlpxy) checkreconnerr(err error) bool {
	return gopp.ErrHave(err, "use of closed network connection") ||
		gopp.ErrHave(err, "write: broken pipe") ||
		gopp.ErrHave(err, "Too many API requests by single worker invocation")
}
func (me *Cfd1WSSqlpxy) Exec(req *SqlpxyParam) (*SqlpxyResponse, error) {
	if false {
		resp, err := me.implExecOverWebsocket(req)
		if err != nil && me.checkreconnerr(err) {
			// write: connection reset by peer
			gopp.SleepMs(233 + mrand.Int()%233)
			err = me.Reconnect()
			gopp.ErrPrint(err, "reconn", me.reconcnt)
			if err == nil {
				// 重试一次
				resp, err = me.implExecOverWebsocket(req)
			}
		}
		return resp, err
	} else {
		resp, err := me.implExecOverHttp(req)
		if err != nil && me.checkreconnerr(err) {
			// write: connection reset by peer
			gopp.SleepMs(233 + mrand.Int()%233)
			// err = me.Reconnect()
			gopp.ErrPrint(err, "retry", me.reconcnt)
			if err == nil {
				// 重试一次
				resp, err = me.implExecOverHttp(req)
			}
		}
		return resp, err
	}
}
func (me *Cfd1WSSqlpxy) implExecOverWebsocket(req *SqlpxyParam) (*SqlpxyResponse, error) {
	if req.Sqlty == SQLTY_PREPARE && len(req.Binds) == 0 {
		log.Println("maybe invalid", req.Sqlty, len(req.Binds))
	}
	me.lastsql = req.Sqlty + " " + req.Sql

	if req.Reqid == "" {
		req.Reqid = fedcom.RandUuidShort()
	}
	var bdata, err = json.Marshal(req)
	gopp.ErrPrint(err)
	// log.Println(string(bdata))

	err = me.c2.WriteMessage(context.TODO(), bdata)
	gopp.ErrPrint(err)
	if err != nil {
		return nil, err
	}
	var tmo = 5 * time.Second
	resp, err := me.readmsg(req.Reqid, tmo)
	gopp.ErrPrint(err, req.Sqlty, req.Sql)
	if err != nil {
		return nil, err
	}
	return resp, err
}

// http protocol
func (me *Cfd1WSSqlpxy) implExecOverHttp(req *SqlpxyParam) (*SqlpxyResponse, error) {
	if req.Sqlty == SQLTY_PREPARE && len(req.Binds) == 0 {
		log.Println("maybe invalid", req.Sqlty, len(req.Binds))
	}
	me.lastsql = req.Sqlty + " " + req.Sql

	if req.Reqid == "" {
		req.Reqid = fedcom.RandUuidShort()
	}
	// var bdata, err = json.Marshal(req)
	// gopp.ErrPrint(err)
	// log.Println(string(bdata))

	var hturl = cfd1hturl
	// var tmo = 5 * time.Second
	bcc, err := fedcom.HttpPostJson(hturl, nil, req)
	gopp.ErrPrint(err)
	if err != nil {
		return nil, err
	}

	var resp = &SqlpxyResponse{}
	err = json.Unmarshal(bcc, resp)
	gopp.ErrPrint(err, req.Sqlty, req.Sql)
	if err != nil {
		return nil, err
	}
	return resp, err
}

func (me *Cfd1WSSqlpxy) Execddd(req *SqlpxyParam) (*SqlpxyResponse, error) {
	if req.Sqlty == SQLTY_PREPARE && len(req.Binds) == 0 {
		log.Println("maybe invalid", req.Sqlty, len(req.Binds))
	}
	me.lastsql = req.Sqlty + " " + req.Sql

	if req.Reqid == "" {
		req.Reqid = fedcom.RandUuidShort()
	}
	var bdata, err = json.Marshal(req)
	gopp.ErrPrint(err)
	// log.Println(string(bdata))

	var ch = make(chan *SqlpxyResponse, 1)
	me.waitchans.Set(req.Reqid, ch)
	defer me.waitchans.Remove(req.Reqid)

	err = me.c2.WriteMessage(context.TODO(), bdata)
	gopp.ErrPrint(err)
	if err != nil {
		return nil, err
	}

	select {
	case resp, ok := <-ch:
		// log.Println("got resp", req.Reqid, resp)
		if !ok {
			log.Println("wtf, rcv faild", req.Reqid)
			return nil, net.ErrClosed
		}
		if resp.Reqid != req.Reqid {
			log.Println("wtf reqid not same", resp.Reqid, req.Reqid)
		}
		return resp, err

	case <-time.After(5 * time.Second):
	}
	log.Println("Closed", me.Closed())
	return nil, fedcom.ErrTimeout
}

////////////////

// http protocol impl
// sqlite syntax
type Cfd1Sqlpxy struct {
	hturl string

	lastconnts time.Time
	lastrecvts time.Time
	lastsql    string
}

// func NewSqlpxyParam()

func NewCfd1Sqlpxy(hturl string) *Cfd1Sqlpxy {
	me := &Cfd1Sqlpxy{}
	me.hturl = hturl
	return me
}

func (me *Cfd1Sqlpxy) statstr() string {
	return fmt.Sprintf("lastrecv %v, lastconn %v, lastsql %v", time.Since(me.lastrecvts), time.Since(me.lastconnts), me.lastsql)
}

func (me *Cfd1Sqlpxy) checkreconnerr(err error) bool {
	return gopp.ErrHave(err, "use of closed network connection") ||
		gopp.ErrHave(err, "write: broken pipe") ||
		gopp.ErrHave(err, "Too many API requests by single worker invocation")
}
func (me *Cfd1Sqlpxy) Exec(req *SqlpxyParam) (*SqlpxyResponse, error) {

	resp, err := me.implExecOverHttp(req)
	gopp.ErrPrint(err, req)
	if err != nil && me.checkreconnerr(err) {
		gopp.SleepMs(233 + mrand.Int()%233)
		// 重试一次
		resp, err = me.implExecOverHttp(req)
	}
	return resp, err

}

// http protocol
func (me *Cfd1Sqlpxy) implExecOverHttp(req *SqlpxyParam) (*SqlpxyResponse, error) {
	if req.Sqlty == SQLTY_PREPARE && len(req.Binds) == 0 {
		log.Println("maybe invalid", req.Sqlty, len(req.Binds))
	}
	me.lastsql = req.Sqlty + " " + req.Sql

	if req.Reqid == "" {
		req.Reqid = fedcom.RandUuidShort()
	}
	// var bdata, err = json.Marshal(req)
	// gopp.ErrPrint(err)
	// log.Println(string(bdata))

	var hturl = cfd1hturl
	// var tmo = 5 * time.Second
	bcc, err := fedcom.HttpPostJson(hturl, nil, req)
	gopp.ErrPrint(err)
	if err != nil {
		return nil, err
	}

	var resp = &SqlpxyResponse{}
	err = json.Unmarshal(bcc, resp)
	gopp.ErrPrint(err, req.Sqlty, req.Sql)
	if err != nil {
		return nil, err
	}
	return resp, err
}

var (
	cfd1wsurl = "wss://fedints.yatseni.workers.dev/wsapi/sqlpxy"
	// cfd1wsurl = "wss://localhost:8787/wsapi/sqlpxy"
	cfd1hturl = "https://fedints.yatseni.workers.dev/api/sqlpxy"
)

// /////////////
var cfd1inst *Cfd1Sqlpxy
var cfd1instonce sync.Once
var cfkvinst *Cfdbkv
var cfkvinstonce sync.Once
var jobqinst *JobQueued1
var jobqinstonce sync.Once

func Cfdb() *Cfd1Sqlpxy {
	cfd1instonce.Do(func() {
		var cfd1 = NewCfd1Sqlpxy(cfd1hturl)
		cfd1inst = cfd1
	})
	return cfd1inst
}

func Cfkv() *Cfdbkv {
	cfkvinstonce.Do(func() {
		var q = &Cfdbkv{}
		var cfd1 = Cfdb()
		gopp.NilPrint(cfd1, cfd1wsurl)
		if cfd1 == nil {
		}
		if cfd1 != nil {
			q.cfd1 = cfd1
			cfkvinst = q
		}
	})
	return cfkvinst
}

func (me *Cfdbkv) Put(key string, value string, expirems time.Duration) error {
	var sql = "insert into keyvals (deleted, nowretry, succstop, name, value, subchan, expirems, maxretry, ctimems, mtimems) values (0, 0, 1, ?1,?2, ?3,?4,?5,?6,?7)"
	// var ruid = fedcom.RandUuidShort()
	var nowt = time.Now()
	var sqlreq = &SqlpxyParam{}
	sqlreq.Sql = sql
	sqlreq.Sqlty = "prepare"
	// sqlreq.Reqid = ruid
	sqlreq.Binds = []any{key, value, KVSUBCHAN, expirems.Milliseconds(), 0, nowt.UnixMilli(), nowt.UnixMilli()}
	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	if err != nil {
		return err
	}
	gopp.NilPrint(resp, sql, time.Since(nowt))
	if resp == nil {
		return fmt.Errorf("unkown error Exec resp nil, maybe timeout %v", time.Since(nowt))
	}

	// log.Println(resp)
	if resp.Code != 0 {
		err = fmt.Errorf(resp.Errmsg)
	}
	gopp.ErrPrint(err, sql, sqlreq.Binds)
	return err
}

// todo wip
func (me *Cfdbkv) PutMany(kvs map[string]string, expirems time.Duration) error {
	var sql = "todoinsert into keyvals (deleted, nowretry, succstop, name, value, subchan, expirems, maxretry, ctimems, mtimems) values (0, 0, 1, ?1,?2, ?3,?4,?5,?6,?7)"
	// var ruid = fedcom.RandUuidShort()
	// var nowt = time.Now()
	var sqlreq = &SqlpxyParam{}
	sqlreq.Sql = sql
	sqlreq.Sqlty = "prepare" // sqlfile
	// sqlreq.Reqid = ruid
	// sqlreq.Binds = []any{key, value, KVSUBCHAN, expirems.Milliseconds(), 0, nowt.UnixMilli(), nowt.UnixMilli()}
	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	if err != nil {
		return err
	}
	// log.Println(resp)
	if resp.Code != 0 {
		err = fmt.Errorf(resp.Errmsg)
	}
	gopp.ErrPrint(err, sql, sqlreq.Binds)
	return err
}

func (me *Cfdbkv) Get(key string) (string, error) {
	results, err := me.GetMany(key)
	gopp.ErrPrint(err, key)
	// log.Println(resp)
	if err != nil {
		return "", err
	}
	if len(results) == 1 {
		return "", os.ErrNotExist
	}
	return results[key], nil
}
func (me *Cfdbkv) GetMany(keys ...string) (map[string]string, error) {
	// var ruid = fedcom.RandUuidShort()
	var sqlreq = &SqlpxyParam{}
	sqlreq.Sqlty = "raw"
	// sqlreq.Reqid = ruid
	var sql = "select * from keyvals where deleted=0 and name in ('%s') and subchan='%s'  order by mtimems desc limit %d"
	sql = fmt.Sprintf(sql, strings.Join(keys, "','"), KVSUBCHAN, len(keys))
	sqlreq.Sql = sql
	// log.Println(sql)

	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	// log.Println(resp)
	if err != nil {
		return nil, err
	}
	if resp.Rowcnt > len(keys) {
		bcc, _ := json.Marshal(resp)
		gopp.Warnp("rescnt not match", len(keys), resp.Rowcnt, sql, string(bcc))
	}
	var results = map[string]string{}
	for _, row := range resp.Rows {
		results[row["name"].(string)] = row["value"].(string)
	}
	return results, nil
}
func (me *Cfdbkv) Delete(keys ...string) error {
	var sql = "update keyvals set deleted=1 where name in ('%s') and subchan='%s' order by mtimems desc limit %d"
	sql = fmt.Sprintf(sql, strings.Join(keys, "','"), KVSUBCHAN, len(keys))
	var sqlreq = &SqlpxyParam{}
	sqlreq.Sql = sql
	sqlreq.Sqlty = "raw"
	// sqlreq.Reqid = fedcom.RandUuidShort()
	// sqlreq.Binds = nil
	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	// log.Println(resp)
	if err != nil {
		return err
	}
	if err == nil && resp.Rowcnt > len(keys) {
		gopp.Warnp("why upcnt nomatch", resp.Rowcnt, len(keys), sql)
	}

	return err
}

/////

func JobQ() *JobQueued1 {
	jobqinstonce.Do(func() {
		var q = &JobQueued1{}
		var cfd1 = Cfdb()
		gopp.NilPrint(cfd1, cfd1hturl)
		if cfd1 == nil {
		}
		if cfd1 != nil {
			q.cfd1 = cfd1
			jobqinst = q
		}
	})
	return jobqinst
}

type Cfdbkv struct {
	cfd1    *Cfd1Sqlpxy
	subchan string
}

type JobQueued1 struct {
	cfd1    *Cfd1Sqlpxy
	subchan string
}

type JobQueueItem struct {
	Id       int64  `json:"id"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Subchan  string `json:"subchan"`
	Expirems int64  `json:"expirems"`
	Deleted  int    `json:"deleted"`
	Succstop int    `json:"succstop"`
	Maxretry int    `json:"maxretry"`
	Nowretry int    `json:"nowretry"`
	Ctimems  int64  `json:"ctimems"`
	Mtimems  int64  `json:"mtimems"`
	Lockid   string `json:"loclid"`
	Results  string `json:"results"`
}

const (
	JQSTATE_INIT   = 0
	JQSTATE_FINISH = 1
	JQSTATE_INPROC = 2

	JQSUBCHAN = "jobqueue"
	KVSUBCHAN = "idmapkv"
)

// deleted 0 init, 1 finished, 2 inproc
func (me *JobQueued1) Enqueuex(key string, valuex any, expirems time.Duration, maxretry int) error {
	// clinfo := GetCallerInfo(2)

	bdata, err := json.Marshal(valuex)
	gopp.ErrPrint(err, valuex)
	var value = string(bdata)
	return me.Enqueue(key, value, expirems, maxretry)
}
func (me *JobQueued1) Enqueue(key string, value string, expirems time.Duration, maxretry int) error {
	var sql = "insert into keyvals (deleted, nowretry, succstop, name, value, subchan, expirems, maxretry, ctimems, mtimems) values (0, 0, 1, ?1,?2, ?3,?4,?5,?6,?7)"
	var ruid = fedcom.RandUuidShort()
	var nowt = time.Now()
	var sqlreq = &SqlpxyParam{}
	sqlreq.Sql = sql
	sqlreq.Sqlty = "prepare"
	sqlreq.Reqid = ruid
	sqlreq.Binds = []any{key, value, JQSUBCHAN, expirems.Milliseconds(), maxretry, nowt.UnixMilli(), nowt.UnixMilli()}
	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	// log.Println(resp)
	if err != nil {
		return err
	}
	if resp.Code != 0 {
		err = fmt.Errorf(resp.Errmsg)
	}
	gopp.ErrPrint(err, sql, sqlreq.Binds)
	return err
}

// todo, if modify ctimems,nowretry,results
func (me *JobQueued1) Requeue(id int64) error {
	var nowt = time.Now()
	var sql = "update keyvals set deleted=0, nowretry=0, mtimems=%d where id=%d and subchan='%s' and (deleted=0 or deleted=2 or deleted=1 or deleted IS NULL) order by mtimems asc limit 3"
	sql = fmt.Sprintf(sql, nowt.UnixMilli(), id, JQSUBCHAN)
	var sqlreq = &SqlpxyParam{}
	sqlreq.Sql = sql
	sqlreq.Sqlty = "raw"
	sqlreq.Reqid = fedcom.RandUuidShort()
	// sqlreq.Binds = nil
	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	if err != nil {
		return err
	}
	// log.Println(resp)
	if resp.Rowcnt != 1 {
		log.Println("why upcnt", resp.Rowcnt, sql)
	}

	return err
}

func (me *JobQueued1) AddRetry(id int64) error {
	var nowt = time.Now()
	var sql = "update keyvals set nowretry=nowretry+1, mtimems=%d where id=%d and subchan='%s' and (deleted=0 or deleted=2 or deleted=1 or deleted IS NULL) order by mtimems asc limit 3"
	sql = fmt.Sprintf(sql, nowt.UnixMilli(), id, JQSUBCHAN)
	var sqlreq = &SqlpxyParam{}
	sqlreq.Sql = sql
	sqlreq.Sqlty = "raw"
	sqlreq.Reqid = fedcom.RandUuidShort()
	// sqlreq.Binds = nil
	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	// log.Println(resp)
	if err != nil {
		return err
	}
	if resp.Rowcnt != 1 {
		log.Println("why upcnt", resp.Rowcnt, sql)
	}

	return err
}

// reason: or results
func (me *JobQueued1) Dequeue(id int64, reason string) error {
	var nowt = time.Now()
	var sql = "update keyvals set deleted=1, mtimems=%d, results=?1 where id=%d and subchan='%s' and (deleted=0 or deleted=2 or deleted=1 or deleted IS NULL) order by mtimems asc limit 3"
	sql = fmt.Sprintf(sql, nowt.UnixMilli(), id, JQSUBCHAN)
	var sqlreq = &SqlpxyParam{}
	sqlreq.Reqid = fedcom.RandUuidShort()
	sqlreq.Sql = sql
	sqlreq.Sqlty = "prepare"
	sqlreq.Binds = []any{reason}
	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	// log.Println(resp)
	if err != nil {
		return err
	}
	if resp.Rowcnt != 1 {
		err = fmt.Errorf("why update 0 row %d", id)
	}

	return err
}
func (me *JobQueued1) Remove(id int64) error {
	var sql = "delete from keyvals where id=%d and subchan='%s' and (deleted=0 or deleted=2 or deleted=1 or deleted IS NULL) order by mtimems asc limit 3"
	sql = fmt.Sprintf(sql, id, JQSUBCHAN)
	var sqlreq = &SqlpxyParam{}
	sqlreq.Sql = sql
	sqlreq.Sqlty = "raw"
	sqlreq.Reqid = fedcom.RandUuidShort()
	// sqlreq.Binds = nil
	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	// log.Println(resp)
	if err == nil && resp.Rowcnt != 1 {
		log.Println("why upcnt", resp.Rowcnt, sql)
	}

	return err
}
func (me *JobQueued1) Getone() (*JobQueueItem, error) {
	var ruid = fedcom.RandUuidShort()
	var nowt = time.Now()
	var sql = "update keyvals set lockid='%s', deleted=2, mtimems=%d where deleted=0 and subchan='%s' and (expirems=0 or expirems+ctimems>%d) order by mtimems asc, nowretry asc limit 1"
	sql = fmt.Sprintf(sql, ruid, nowt.UnixMilli(), JQSUBCHAN, nowt.UnixMilli())
	var sqlreq = &SqlpxyParam{}
	sqlreq.Sql = sql
	sqlreq.Sqlty = "raw"
	sqlreq.Reqid = ruid
	// sqlreq.Binds = nil

	// log.Println(sqlreq)
	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	// log.Println(resp)
	if err != nil {
		return nil, err
	}
	// log.Println(resp)
	if resp.Code != 0 {
		return nil, fmt.Errorf(resp.Errmsg)
	}

	sql = "select * from keyvals where deleted=2 and lockid='%s' and subchan='%s'  order by mtimems asc limit 1"
	sql = fmt.Sprintf(sql, ruid, JQSUBCHAN)
	sqlreq.Sql = sql
	// log.Println(sql)

	resp, err = me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	// log.Println(resp)
	if err != nil {
		return nil, err
	}
	if resp.Rowcnt == 0 {
		return jqitembymap(nil), err
	}

	return jqitembymap(resp.Rows[0]), err
}

func jqitembymap(row map[string]any) *JobQueueItem {
	if row == nil {
		return nil
	}
	jqi := &JobQueueItem{}

	bdata, err := json.Marshal(row)
	gopp.ErrPrint(err, row)

	err = json.Unmarshal(bdata, jqi)
	gopp.ErrPrint(err, string(bdata))

	return jqi
}

// forever block if none
func (me *JobQueued1) Waitone() (*JobQueueItem, error) {
	var nowt = time.Now()
	for i := 0; ; i++ {
		item, err := me.Getone()
		gopp.ErrPrint(err, i, time.Since(nowt))
		if err != nil {
			return nil, err
		}
		if item != nil {
			return item, nil
		}
		gopp.SleepSec(2)
	}
	// return 0, nil
}

func (me *JobQueued1) List(pageno int, count int) ([]*JobQueueItem, error) {
	var sql = "select * from keyvals where 1=1 and subchan='%s' order by id desc limit %d offset %d"
	sql = fmt.Sprintf(sql, JQSUBCHAN, count, pageno*count)
	var sqlreq = &SqlpxyParam{}
	sqlreq.Reqid = fedcom.RandUuidShort()
	sqlreq.Sql = sql
	sqlreq.Sqlty = "raw"

	// log.Println(sql)
	resp, err := me.cfd1.Exec(sqlreq)
	gopp.ErrPrint(err, sql)
	// log.Println(resp)
	if err != nil {
		return nil, err
	}
	var res = []*JobQueueItem{}
	for _, row := range resp.Rows {
		item := jqitembymap(row)
		res = append(res, item)
	}

	return res, err
}

func (me *JobQueueItem) Valid() bool {
	if me == nil {
		return false
	}
	return me.Id > 0 && me.Name != "" && me.Value != ""
}
func (me *JobQueueItem) DbgStrs() string {
	if me == nil {
		return "nil"
	}
	return fmt.Sprintf("id=%d name=%v value=%v del=%v", me.Id, me.Name, fedcom.SubstrUTF(me.Value, 45), me.Deleted)
}

/*
CREATE TABLE [keyvals] ("id" integer PRIMARY KEY,
	"name" text,
	"value" text,
	"deleted" integer default 0,
	"mtimems" integer,
	"ctimems" integer,
	"subchan" text,
	"maxretry" integer,
	"nowretry" integer,
	"succstop" integer,
	"results" text,
	expirems integer default 0,
	lockid text);

alter table keyvals add column lockid text;
create index subchan_idx on keyvals (subchan);
create index ctimems_idx on keyvals (ctimems);
create index mtimems_idx on keyvals (mtimems);
create index name_idx on keyvals (name);
create unique index lockid_uniqidx on keyvals (lockid);
create index deleted_idx on keyvals (deleted);
create index succstop_idx on keyvals (succstop);
create index expirems_idx on keyvals (expirems);
*/
