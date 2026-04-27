package backend

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	spjson "github.com/bitly/go-simplejson"
	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"

	"github.com/jackc/puddle/v2"
)

// /////////////////////
// current dryrun mode
var crpgdbpool = newCrpgPool() // *puddle.Pool[*crpgdbvirtconn]

type crpgdbvirtconn struct {
	fedcom.Concurrentpoolbase

	// session data
	table   string
	condsql string
}

func newCrpgPool() *puddle.Pool[*crpgdbvirtconn] {
	var cfg = &puddle.Config[*crpgdbvirtconn]{}
	cfg.MaxSize = 3
	var cnter = 10000
	cfg.Constructor = func(ctx context.Context) (res *crpgdbvirtconn, err error) {
		cnter++
		res = &crpgdbvirtconn{}
		res.Seqno = cnter
		res.Name = fmt.Sprintf("crpgvirtconn%d", cnter)
		res.Ctime = time.Now()
		return res, nil
	}
	cfg.Destructor = func(res *crpgdbvirtconn) {
		log.Println("dtor", res.Name, time.Since(res.Btime))
	}
	pool, err := puddle.NewPool[*crpgdbvirtconn](cfg)
	gopp.ErrPrint(err)
	if err != nil {
	}

	return pool
}

///////////////////////

// 复制数据库，从源sfmysql到cockroachdb postgresql
// 有两种方式，
// 一种是单条复制，由主逻辑中触发
// 一种是不按照执行逻辑复制，整个数据表复制。这种怎么实现？？？

// POST JSON
// table: table name
// cond: sql condition, one or several row(s)
func DBReplicaCondHandler(ezauth string, pgconstr string, w http.ResponseWriter, r *http.Request) {
	log.Println("DBReplicaCondHandler", r.Method, r.URL.String())
	defer r.Body.Close()
	bdata, err := io.ReadAll(r.Body)
	gopp.ErrPrint(err, r.Method, r.URL.String(), string(bdata))
	if err != nil {
		return
	}
	jso, err := spjson.NewJson(bdata)
	gopp.ErrPrint(err, r.Method, r.URL.String(), string(bdata))

	table := jso.Get("table").MustString()
	condsql := jso.Get("cond").MustString()
	if table == "" || condsql == "" {
		HttpRespJson(w, 503, map[string]any{"errno": 503, "errmsg": "invalid params, cannot empty"})
		return
	}

	// dryrun acquire connection
	{
		if err := crpgdbpool.CreateResource(context.TODO()); err != nil {
			log.Println(err, "crpgdb virtconn full", *crpgdbpool.Stat(), "/")
		}
		vconn, err := crpgdbpool.TryAcquire(context.TODO())
		gopp.ErrPrint(err, "crpgdb virtconn full", *crpgdbpool.Stat(), "/")
		if err == nil {
			vconn.Value().Btime = time.Now()
			vconn.Value().table = table
			vconn.Value().condsql = condsql
			defer vconn.Release()
		}
	}

	btime := time.Now()
	rowcnt, err := dbreplicacondimpl(ezauth, pgconstr, table, condsql)
	gopp.ErrPrint(err, rowcnt)
	log.Println("Replica", rowcnt, table, condsql, time.Since(btime))

	jso.Set("rowcnt", rowcnt)
	jso.Set("errno", gopp.IfElseInt(err == nil, 0, 502))
	jso.Set("errmsg", gopp.IfElseStr(err == nil, "", fmt.Sprintf("%v", err)))
	err = HttpRespJson(w, 200, jso)
	gopp.ErrPrint(err, table, condsql)
}

// src and dest table with same column names and count
// return
// rowcnt: replica count
func dbreplicacondimpl(ezauth string, pgconstr string, table string, cond string) (int, error) {
	// mysql error: "path"='somevalue'
	var sql = fmt.Sprintf("select * from %s where 1=1 and %s limit 3", table, cond)
	jso, err := HttpDBQuery(ezauth, sql)
	gopp.ErrPrint(err, table, cond, sql, ezauth, pgconstr)
	if err != nil {
		return 0, err
	}
	rows := jso.Get("rows")
	gopp.ZeroPrint(len(rows.MustArray()), "zero", table, cond)
	if len(rows.MustArray()) == 0 {
		return 0, nil
	}
	var sqldel = fmt.Sprintf("delete from %s where %s limit 3 returning *", table, cond)
	res, err := PgsqlPxyCall(pgconstr, "raw", sqldel, nil)
	gopp.ErrPrint(err, sqldel, len(res))

	for _, rowx := range rows.MustArray() {
		row := rowx.(map[string]any)
		var fields []string
		var values []string
		var binds []any
		var upkvpairs []string
		var jter = 0
		for k, v := range row {
			jter++
			fields = append(fields, fmt.Sprintf("\"%s\"", k))
			values = append(values, fmt.Sprintf("$%d", jter))
			binds = append(binds, v)
			upkvpairs = append(upkvpairs, fmt.Sprintf("\"%s\"=$%d", k, jter))
		}

		// ON CONFLICT (id) DO UPDATE SET
		// 这种语句不容易通用，带个 conflict keyname...
		var sqlinsql = fmt.Sprintf("insert into %s (%s) values (%s)", table, strings.Join(fields, ", "), strings.Join(values, ", "))
		var sqlupsql = fmt.Sprintf("update %s set %s where %s limit 3 returning *", table, strings.Join(upkvpairs, ", "), cond)

		resp, err := PgsqlPxyCall(pgconstr, "prepare", sqlinsql, binds)
		gopp.ErrPrint(err, cond, sqlinsql, binds, len(resp))
		if err != nil {
			resp, err = PgsqlPxyCall(pgconstr, "prepare", sqlupsql, binds)
			gopp.ErrPrint(err, sqlupsql, binds)
		}
		if err != nil {
			return 0, err
		}
	}

	return len(rows.MustArray()), nil
}

func DBReplicaTickHandler(w http.ResponseWriter, r *http.Request) {

}

func dbreplicatickimpl() {

}

// just wrapper
func nlyPostJsonProcDbReplica(table string, cond string) error {
	err := NlyPostJsonProc("/dbreplicacond", map[string]any{"table": table, "cond": cond}, url.Values{"ezauth": []string{envcfg.Sqlpxyezauth}})
	gopp.ErrPrint(err, table, cond)
	return err
}
