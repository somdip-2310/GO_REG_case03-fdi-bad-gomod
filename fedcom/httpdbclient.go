package fedcom

import (
	"context"
	"fmt"
	"log"
	mrand "math/rand"
	"net/url"
	"time"

	spjson "github.com/bitly/go-simplejson"
	"github.com/kitech/gopp"

	"github.com/jackc/puddle/v2"

	"github.com/juju/ratelimit"
	_ "github.com/juju/ratelimit"
)

// current dryrun mode
var ccpghtdbpool = newSfdbPool() // *puddle.Pool[*sfhtdbvirtconn]

type ccpghtdbvirtconn struct {
	Concurrentpoolbase

	// session data
	lastsqlty  string
	lastsql    string
	lastbinds  map[string]any
	lastcbdata map[string]any
}

func newSfdbPool() *puddle.Pool[*ccpghtdbvirtconn] {
	var cfg = &puddle.Config[*ccpghtdbvirtconn]{}
	cfg.MaxSize = 3
	var cnter = 10000
	cfg.Constructor = func(ctx context.Context) (res *ccpghtdbvirtconn, err error) {
		cnter++
		res = &ccpghtdbvirtconn{}
		res.Seqno = cnter
		res.Name = fmt.Sprintf("sfdbvirtconn%d", cnter)
		res.Ctime = time.Now()
		return res, nil
	}
	cfg.Destructor = func(res *ccpghtdbvirtconn) {
		log.Println("dtor", res.Name, time.Since(res.Btime))
	}
	pool, err := puddle.NewPool[*ccpghtdbvirtconn](cfg)
	gopp.ErrPrint(err)
	if err != nil {
	}

	return pool
}

// /////////////////
const Sfhtdburl = "https://nullget.sourceforge.io/sqlpxy.php"

type DBQueryRet struct {
	Err          error
	Rowcnt       int
	Lastinsertid int64
	Rows         *spjson.Json
	Cbdata       *spjson.Json
}

func NewDBQueryRet() *DBQueryRet {
	r := &DBQueryRet{}
	r.Rows = spjson.New()
	r.Rows = spjson.New() // avoid nil panic
	return r
}

func HttpDBQueryArgs(ezauth string, sqltpl string, args ...any) (*spjson.Json, error) {
	sql := fmt.Sprintf(sqltpl, args...)
	return HttpDBQuery(ezauth, sql)
}

// sql no any args
func HttpDBQuery(ezauth string, sql string) (*spjson.Json, error) {
	return HttpDBExecFull("raw", sql, nil, nil, ezauth)
}

// //
var sfhtdbrl = ratelimit.NewBucket(35*time.Millisecond, 5)

/*
ins:
sqlty: raw, prepare
binds: byname
cbdata:

outs:
jso.rows, table for select,
jso.lastinsertid
jso.rowcnt
jso.cbdata
*/
//
func HttpDBExecFull(sqlty string, sql string, binds map[string]any, cbdata map[string]any, ezauth string) (*spjson.Json, error) {
	var nowt = time.Now()
	if err := ccpghtdbpool.CreateResource(context.TODO()); err != nil {
		log.Println(err, "sfhtdb virtconn full", *ccpghtdbpool.Stat(), "/")
	}
	vcon, err := ccpghtdbpool.TryAcquire(context.TODO())
	gopp.ErrPrint(err, "sfhtdb virtconn full", *ccpghtdbpool.Stat(), "/")
	if err == nil {
		vcon.Value().Btime = nowt
		vcon.Value().lastsql = sql
		vcon.Value().lastbinds = binds
		defer vcon.Release()
	}
	/////
	wtok := sfhtdbrl.WaitMaxDuration(1, time.Duration(123+mrand.Int()%233)*time.Millisecond)
	gopp.FalsePrint(wtok, "cannot get sfhtdb request virt conn", vcon != nil)

	//////////
	var extra = gopp.GetCallerInfo(2)
	// var extra = GetCallerInfo(2) // "file:line funcname"
	var saveurl = Sfhtdburl // "https://nullget.sourceforge.io/sqlpxy.php"
	var data = map[string]any{
		"nowt":   gopp.TimeToFmt1(nowt),
		"sqlty":  sqlty, // "prepare",
		"sql":    sql,
		"binds":  binds,
		"cbdata": nil,
	}
	// data["bindtys"] = GetPdoBindtys(binds)
	var incbdata = map[string]any{
		"timems":  nowt.UnixMilli(),
		"inextra": extra,
	}
	for k, v := range cbdata {
		incbdata[k] = v
	}
	data["cbdata"] = incbdata

	var headers = url.Values{
		// "content-type": []string{HttpContentTypeJson},
		"content-type": []string{gopp.HttpCTJson},
		"ezauth":       []string{ezauth}, //     []string{envvars.sqlpxyezauth},
	}

	var ret = &DBQueryRet{} // new result struct, dryrun now
	bdata, err := HttpPostJson(saveurl, headers, data)
	gopp.ErrPrint(err, len(bdata), "save http dblog error", sql, cbdata)
	if err != nil {
		return nil, err
	} else {
		// log.Println(err, data, string(bdata))
	}

	jso, err := spjson.NewJson(bdata)
	gopp.ErrPrint(err, gopp.SubStr(string(bdata), 128))
	if err != nil {
		return nil, err
	}

	ret.Rows = jso.Get("rows")
	ret.Cbdata = jso.Get("cbdata")
	ret.Lastinsertid = gopp.MustInt64(jso.Get("lastinsertid").MustString())
	ret.Rowcnt = jso.Get("rowcnt").MustInt()
	errno := jso.Get("errno").MustInt()
	if errno != 0 {
		ret.Err = fmt.Errorf("htdberr %v %v", errno, jso.Get("errmsg").Interface())
		return nil, ret.Err
	}

	return jso, err
}
