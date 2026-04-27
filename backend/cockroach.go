package backend

import (
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	spjson "github.com/bitly/go-simplejson"
	"github.com/envsh/fedind/fedcom"
	"github.com/jackc/pgx/v4"
	"github.com/kitech/gopp"

	"github.com/jackc/puddle/v2"
)

func CheckEzauth(ezauth string, r *http.Request) bool {
	for k, v := range r.Header {
		if strings.ToLower(k) == "ezauth" {
			if len(v) > 0 && v[0] == ezauth {
				return true
			}
		}
	}
	return false
}

func PgsqlPxyHandler(ezauth string, pgconstr string, w http.ResponseWriter, r *http.Request) {
	if !CheckEzauth(ezauth, r) {
		HttpRespJson(w, 403, map[string]any{"errno": 403, "errmsg": "ezauth error"})
		return
	}

	defer r.Body.Close()
	bdata, err := io.ReadAll(r.Body)
	gopp.ErrPrint(err, r.Method, r.URL.String(), string(bdata))
	if err != nil {
		return
	}
	jso, err := spjson.NewJson(bdata)
	gopp.ErrPrint(err, r.Method, r.URL.String(), string(bdata))

	var sqlty = jso.Get("sqlty").MustString()
	var sql = jso.Get("sql").MustString()
	var binds = jso.Get("binds").MustArray()
	var cbdata = jso.Get("cbdata").Interface()

	var btime = time.Now()
	results, err := PgsqlPxyCall(pgconstr, sqlty, sql, binds)
	gopp.ErrPrint(err, r.Method, r.URL.String(), sqlty, sql, binds)
	results["dtime"] = time.Since(btime).String()
	results["cbdata"] = cbdata

	err = HttpRespJson(w, 200, results)
	gopp.ErrPrint(err, r.Method, r.URL.String(), sqlty, sql, binds)
}

// todo connection pool, so fork...
var pgsqlpxycon *pgx.Conn
var pgsqlpxyconpool *puddle.Pool[*pgx.Conn]

type pgsqlconnpool struct {
	fedcom.Concurrentpoolbase

	// session data
}

func pgxcachedconn(pgconstr string) (*pgx.Conn, error) {
	if pgsqlpxycon == nil ||
		(pgsqlpxycon != nil && pgsqlpxycon.IsClosed()) {
		pgsqlpxycon = &pgx.Conn{} // fake one
		conn, err := pgx.Connect(context.Background(), pgconstr)
		gopp.ErrPrint(err)
		if err != nil {
			pgsqlpxycon = nil
			return nil, err
		}
		pgsqlpxycon = conn
	} else {
		err := pgsqlpxycon.Ping(context.TODO())
		gopp.ErrPrint(err, pgsqlpxycon.IsClosed())
	}
	return pgsqlpxycon, nil
}

// pgsql的字符串值是单引号。。。
// pgsql的prepare是从$1开始，如，$1,$2
// pgsql的字段名最好用双引号括起来，似乎太多冲突的关键字，"user","path","size",
// sqlty, raw, prepare
// placeholder is $1, $2...
// return map[string]["rowcnt"]
// return map[string]["lastid"]
// return map[string]["rows"]
func PgsqlPxyCall(pgconstr string, sqlty string, sql string, binds []any) (map[string]any, error) {
	var results = map[string]any{"errno": 0, "errmsg": "", "lastinsertid": 0, "rowcnt": 0, "rows": nil}

	var btime = time.Now()
	// conn, err := pgx.Connect(context.Background(), pgconstr)
	conn, err := pgxcachedconn(pgconstr)
	gopp.ErrPrint(err, time.Since(btime))
	if err != nil {
		results["errno"] = 502
		results["errmsg"] = err.Error()
		return results, err
	}
	// defer conn.C\lose(context.Background())

	isinsert := strings.ToLower(strings.Fields(sql)[0]) == "insert"
	isselect := strings.ToLower(strings.Fields(sql)[0]) == "select"
	if isinsert {
		sql += " RETURNING *" // maybe not named id?????
	}
	var runexec = !isselect

	// Query cannot return error when insert/update/delete
	if sqlty == "raw" || sqlty == "prepare" {
	} else {
		results["errno"] = 402
		results["errmsg"] = "Invalid sqlty:" + sqlty
		return results, err
	}
	// 全部prepare
	var prepname = fedcom.Md5str(sql)
	sd, err := conn.Prepare(context.TODO(), prepname, sql)
	gopp.ErrPrint(err, sql, sd, prepname, binds)

	if runexec {
		// x := conn.QueryRow(context.TODO(), sql) // cannot return error when insert
		cmdtag, err := conn.Exec(context.TODO(), prepname, binds...)
		gopp.ErrPrint(err, sql, prepname, binds)
		if err != nil {
			results["errno"] = 502
			results["errmsg"] = err.Error()
			return results, err
		}
		results["rowcnt"] = cmdtag.RowsAffected()
		results["cmdtag"] = cmdtag.String()
	} else {
		rows, err := conn.Query(context.TODO(), prepname, binds...)
		gopp.ErrPrint(err, sql, prepname, binds)
		if err != nil {
			results["errno"] = 502
			results["errmsg"] = err.Error()
			return results, err
		}

		fdds := rows.FieldDescriptions()
		rowcnt := rows.CommandTag().RowsAffected()
		cmdtag := rows.CommandTag()

		var assocs = []map[string]any{}
		for rows.Next() {
			row, err := rows.Values()
			gopp.ErrPrint(err)
			if err != nil {
				return nil, err
			}
			var assoc = map[string]any{}
			for i := 0; i < len(row); i++ {
				assoc[string(fdds[i].Name)] = row[i]
			}
			assocs = append(assocs, assoc)
		}
		if len(assocs) == 0 {
			// log.Println(rows, "/", reflect.ValueOf(rows), "/", prepname, err == nil)
		}

		// var res = map[string]any{}
		results["rowcnt"] = rowcnt
		results["rows"] = assocs
		results["cmdtag"] = cmdtag.String()
	}

	return results, nil
}

func mainieiie() {
	db, err := gorm.Open(postgres.Open("<connection-string>"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	_ = db

}

func main555() {
	conn, err := pgx.Connect(context.Background(), "<connection-string>")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(context.Background())
	x, y := conn.Prepare(context.TODO(), "", "")
	_ = x
	_ = y

}
