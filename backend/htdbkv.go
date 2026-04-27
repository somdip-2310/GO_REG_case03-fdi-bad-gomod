package backend

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"
	"time"

	spjson "github.com/bitly/go-simplejson"
	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

// ////////////
// 当作队列使用，还需要支持重试次数
func Htkvset(key string, valuex any, expire time.Duration) error {
	return Htkvpub(key, valuex, expire, "")
}
func Htkvpub(key string, valuex any, expire time.Duration, subchan string) error {
	var nowt = time.Now()
	var sql = "insert into keyvals (name, value, subchan, expirems, ctimems, mtimems, deleted) values (:name, :value, :subchan, :expirems, :ctimems, :mtimems, 0)"
	value, err := json.Marshal(valuex)
	gopp.ErrPrint(err, valuex)
	var binds = map[string]any{
		":name": key, ":value": string(value),
		":expirems": expire.Milliseconds(),
		":ctimems":  nowt.UnixMilli(),
		":mtimems":  nowt.UnixMilli(),
		":subchan":  subchan,
	}
	var bindtys = fedcom.GetPdoBindtys(binds)
	rowcnt, err := Htdbrunfull("prepare", sql, binds, bindtys, nil)
	if err != nil {
		log.Println(err, rowcnt, sql)
	}
	return err
}
func Htkvget(key string) (string, error) {
	// var nowt = time.Now()
	var sql = "select * from keyvals where name=:name and deleted=0"
	var binds = map[string]any{":name": key}
	var bindtys = fedcom.GetPdoBindtys(binds)
	rowcnt, err := Htdbrunfull("prepare", sql, binds, bindtys, nil)
	if err != nil {
		log.Println(err, rowcnt, sql)
	}
	return "", err
}
func Htkvgetq() (*spjson.Json, error) {
	return Htkvgetqc("")
}
func Htkvgetqc(subchan string) (*spjson.Json, error) {
	var nowt = time.Now()
	var sql = "select * from keyvals where deleted=0 and subchan=:subchan and :nowt-ctimems<=expirems order by ctimems asc limit 1"
	var binds = map[string]any{":nowt": nowt.UnixMilli(), ":subchan": subchan}
	var bindtys = fedcom.GetPdoBindtys(binds)
	rows, err := Htdbrunfull("prepare", sql, binds, bindtys, nil)
	if err != nil {
		log.Println(err, rows, sql)
	}
	return rows, err
}
func Htkvundel(key string) error {
	var nowt = time.Now()
	var sql = "update keyvals set deleted=0, mtimems=:mtimems where name=:name and deleted=1"
	var binds = map[string]any{":name": key, ":mtimems": nowt.UnixMilli()}
	var bindtys = fedcom.GetPdoBindtys(binds)
	rowcnt, err := Htdbrunfull("prepare", sql, binds, bindtys, nil)
	gopp.ErrPrint(err, rowcnt, sql)

	return err
}
func Htkvdel(key string) error {
	var nowt = time.Now()
	var sql = "update keyvals set deleted=1, mtimems=:mtimems where name=:name and deleted=0"
	var binds = map[string]any{":name": key, ":mtimems": nowt.UnixMilli()}
	var bindtys = fedcom.GetPdoBindtys(binds)
	rowcnt, err := Htdbrunfull("prepare", sql, binds, bindtys, nil)
	gopp.ErrPrint(err, rowcnt, sql)

	return err
}
func Htkvdelmulti(keys []string) error {
	gopp.ZeroPrint(len(keys), "wtf", keys)

	var nowt = time.Now()
	var sql = "update keyvals set deleted=1, mtimems=:mtimems where name in (\"%s\") and deleted=0"
	sql = fmt.Sprintf(sql, strings.Join(keys, "\",\""))
	var binds = map[string]any{":mtimems": nowt.UnixMilli()}
	var bindtys = fedcom.GetPdoBindtys(binds)
	rowcnt, err := Htdbrunfull("prepare", sql, binds, bindtys, nil)
	gopp.ErrPrint(err, rowcnt, sql)

	return err
}

func Htdbrun(sql string) (*spjson.Json, error) {
	return Htdbrunfull("raw", sql, nil, nil, nil)
}

// return rows array for select
// return lastid,rowcnt for else
func Htdbrunfull(sqlty string, sql string, binds map[string]any, bindtys map[string]int, cbdata map[string]any) (*spjson.Json, error) {
	var nowt = time.Now()

	/*
		for name, value := range binds {
			refty := reflect.TypeOf(value)
			switch refty.Kind() {
			case reflect.String:
				bindtys[name] = PDOPRM_STR
			case reflect.Int, reflect.Int16, reflect.Int32, reflect.Int64,
				reflect.Uint, reflect.Uint16, reflect.Uint32, reflect.Uint64:
				bindtys[name] = PDOPRM_INT
			default:
				log.Println("not support", refty, name)
			}
		}
	*/
	var data = map[string]any{
		"nowt":    nowt.String(),
		"sqlty":   sqlty, // "row","prepare"
		"sql":     sql,
		"binds":   map[string]any{},
		"bindtys": map[string]int{},
		"cbdata": map[string]any{
			"timems": nowt.UnixMilli(),
		},
	}

	if binds != nil {
		data["binds"] = binds
	}
	if bindtys != nil {
		data["bindtys"] = bindtys
	}
	if binds != nil {
		data["bindtys"] = fedcom.GetPdoBindtys(data["binds"])
	}
	if cbdata != nil {
		cbdata["timems"] = nowt.UnixMilli()
		data["cbdata"] = cbdata
	}

	var headers = url.Values{
		"content-type": []string{"application/json"},
		"ezauth":       []string{envcfg.Sqlpxyezauth},
	}

	var bdata, err = fedcom.HttpPostJson(Sfhtdburl, headers, data)
	gopp.ErrPrint(err, len(bdata), "savedb error", data)
	var errx = err
	if err != nil {
		// senddblog(err, len(bdata), "savedb error", data, string(bdata))
	} else {
		var jso, err = spjson.NewJson(bdata)
		err = htdbCheckResp(err, jso)
		gopp.ErrPrint(err)
		errx = err
		if err != nil {
			// log.Println(err, string(bdata))
		} else {
			lastidstr := jso.Get("lastinsertid").MustString()
			lastid, _ := strconv.ParseInt(lastidstr, 10, 64)
			rowcnt := jso.Get("rowcnt").MustInt()
			selrows := jso.Get("rows")
			noselres, _ := spjson.NewJson([]byte(fmt.Sprintf("{\"lastid\":%d, \"rowcnt\": %d}", lastid, rowcnt)))
			log.Println("lastid", lastidstr, lastid, "rowcnt", rowcnt)
			if jso.Get("errno").MustInt() != 0 {
				// senddblog(err, len(bdata), "save http dblog error", data, string(bdata))
				errx = fmt.Errorf("httpdb error %v", jso.Get("errmsg").MustString())
				log.Println(errx)
			} else {
				// log.Println(sql, binds, jso.Get("rows"), jso.Get("errmsg"))
				if strings.HasPrefix(sql, "select") {
					return selrows, nil
				}
				return noselres, nil
			}
		}
	}
	return nil, errx
}

func htdbCheckResp(err1 error, jso *spjson.Json) error {
	var err = err1
	if err != nil {
		return err
	}
	// var err error
	if jso == nil {
		err = fmt.Errorf("nilresp")
	} else {
		if jso.Get("errno").MustInt() != 0 {
			err = fmt.Errorf("code %d %v", jso.Get("errno").MustInt(), jso.Get("errmsg").MustString())
		}
	}
	return err
}
