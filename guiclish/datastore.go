package guiclish

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	// "github.com/Kasita-Inc/gadget/log"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
	"github.com/kitech/gopp/sqlu"
	_ "github.com/kitech/gopp/sqlu"
	_ "github.com/mattn/go-sqlite3"
	// _ "gorm.io/gorm"
	// dbmdl "github.com/envsh/fedind/guiclish/dao/model"
	// dbqry "github.com/envsh/fedind/guiclish/dao/query"
	// dbmdl "guiclish/dao/model"
	// dbqry "guiclish/dao/query"
)

// type FediUser = dbmdl.User

// func (me *Localstore) AddUser() {
// 	_ = dbqry.Query{}
// }

// workdir
var sqlitedbfile = "fedyui.db3?cache=shared&mode=rwc&_journal_mode=WAL"
var locsto *Localstore
var _ sqlu.SqlRow

func Locdb() *Localstore {
	if locsto == nil {
		locsto = NewLocalstore()
	}
	return locsto
}

type Localstore struct {
	db *sql.DB

	st *storestats
}

type storestats struct {
	Execcnt int64
	Qrycnt  int64
	Totdur  time.Duration
	E404cnt int64
}

func resolvesqlitedbfile() {
	if qdev().IsMobile() {
		// not need special
		// sqlitedbfile = qapp().Storage().RootURI().String() + sqlitedbfile[2:]
		// sqlitedbfile = "???" // not change is ok
		// if gopp.FileExist2("???") {
		// 	os.Rename("???", sqlitedbfile)
		// }
	}
}

func NewLocalstore() *Localstore {
	resolvesqlitedbfile()
	sto := &Localstore{}
	sto.st = &storestats{}

	exist := gopp.FileExist2(sqlitedbfile)
	//db, err := sql.Open("sqlite3", "file:locked.sqlite?cache=shared")
	db, err := sql.Open("sqlite3", sqlitedbfile)
	gopp.ErrPrint(err, sqlitedbfile)

	// log.Println("dbexist", exist, sqlitedbfile)
	if !exist || true {
		lines := strings.Split(string(resourceDbstructSql.StaticContent), "\n")
		for _, line := range lines {
			if line == "" || line == "\n" || strings.HasPrefix(line, "-- ") {
				continue
			}
			res, err := db.Exec(line)
			if gopp.ErrHave(err, "already exists") ||
				gopp.ErrHave(err, "UNIQUE constraint failed") ||
				gopp.ErrHave(err, "duplicate column name") {
				// we known
			} else {
				gopp.ErrPrint(err, res, line)
			}
		}
	}

	sto.db = db
	locsto = sto

	return sto
}

func (me *Localstore) exec(q string, args ...any) (sql.Result, error) {
	atomic.AddInt64(&me.st.Execcnt, 1)
	btime := time.Now()
	res, err := me.db.Exec(q, args...)
	dur := time.Since(btime)
	atomic.AddInt64((*int64)(&me.st.Totdur), int64(dur))

	return res, err
}
func (me *Localstore) exec2(stmt *sql.Stmt, args ...any) (sql.Result, error) {
	atomic.AddInt64(&me.st.Execcnt, 1)
	btime := time.Now()
	res, err := stmt.Exec(args...)
	dur := time.Since(btime)
	atomic.AddInt64((*int64)(&me.st.Totdur), int64(dur))

	return res, err
}

func (me *Localstore) query(q string, args ...any) (*sql.Rows, error) {
	atomic.AddInt64(&me.st.Qrycnt, 1)
	btime := time.Now()
	res, err := me.db.Query(q, args...)
	dur := time.Since(btime)
	atomic.AddInt64((*int64)(&me.st.Totdur), int64(dur))

	return res, err
}

// /// configs table
func (me *Localstore) Delcfg(name string, caty string) error {
	//DELETE FROM table WHERE rowid = (SELECT rowid FROM table WHERE condition LIMIT 1 )
	var sql = "delete from configs where rowid=(select rowid from configs where name='%s' and appname='%s' limit 1)"
	sql = fmt.Sprintf(sql, name, caty)
	res, err := me.exec(sql)
	gopp.ErrPrint(err, sql)
	if false {
		log.Println(res)
	}
	return err
}
func (me *Localstore) Addcfg(name string, value string, caty string) error {
	var sql = "insert into configs (name, value, appname, disabled, ctimems, mtimems) values ('%s', ?,  \"%s\", 0, %d, %d)"
	ts := time.Now().UnixMilli()
	sql = fmt.Sprintf(sql, name, caty, ts, ts)
	stmt, err := me.db.Prepare(sql)
	gopp.ErrPrint(err, sql, value)
	defer stmt.Close()

	res, err := me.exec2(stmt, value)
	gopp.ErrPrint(err, sql, value)
	if err != nil {
		return err
	}
	lastid, err := res.LastInsertId()
	gopp.ErrPrint(err, lastid)
	// log.Println("lastid", gopp.Retn(res.LastInsertId()), "affrow", gopp.Retn(res.RowsAffected()))
	return err
}

func (me *Localstore) Addsetcfg(name string, value string, caty string) error {
	var sql = "insert into configs (name, value, appname, disabled, ctimems, mtimems) values ('%s', ?,  '%s', 0, %d, %d) ON CONFLICT(name) DO UPDATE SET value=?,mtimems=%d"
	ts := time.Now().UnixMilli()
	sql = fmt.Sprintf(sql, name, caty, ts, ts, ts)
	stmt, err := me.db.Prepare(sql)
	gopp.ErrPrint(err, sql, value)
	defer stmt.Close()

	res, err := me.exec2(stmt, value, value)
	gopp.ErrPrint(err, sql, value)
	lastid, err := res.LastInsertId()
	gopp.ErrPrint(err, lastid)
	// log.Println("lastid", gopp.Retn(res.LastInsertId()), "affrow", gopp.Retn(res.RowsAffected()))
	return err
}

// 现在与db的命名方式的映射，就是只把首字母大小，其他不变
type configstable struct {
	Name     string
	Value    string
	Appname  string
	Dftvalue string
	Edited   int
	Disabled int
	Ctimems  int64
	Mtimems  int64
}

func (me *configstable) Keys() []string { return []string{"name", "appname"} }
func (me *configstable) Table() string  { return "configs" }

func (me *Localstore) Getcfg(name string, caty string) (string, error) {
	rowo := &configstable{}
	rowo.Name = name
	rowo.Appname = caty

	_, wheres, binds, err := UpsqlFields(false, rowo, "name", "appname")
	gopp.ErrPrint(err, caty)
	if err != nil {
		return "", err
	}

	var sql = fmt.Sprintf("select * from configs where %v", wheres)
	// log.Println(sql, len(binds), binds)
	res, err1 := me.query(sql, binds...)
	err = err1
	gopp.ErrPrint(err, sql)
	defer res.Close()

	var value string
	err = sqlu.Rows2Each(res, func(rc int, row map[string]any) {
		value = row["value"].(string)
	})
	if gopp.Empty(value) {
		err = os.ErrNotExist
	}
	return value, err
}

func (me *Localstore) Listcfg(caty string) (values []string, err error) {
	_, values, err = me.Listcfg2(caty)
	return
}
func (me *Localstore) Listcfg2(caty string) (names, values []string, err error) {

	rowo := &configstable{}
	rowo.Appname = caty

	_, wheres, binds, err1 := UpsqlFields(false, rowo, "appname")
	err = err1
	gopp.ErrPrint(err, caty)
	if err != nil {
		return
	}

	var sql = fmt.Sprintf("select * from configs where %v", wheres)
	res, err1 := me.query(sql, binds...)
	err = err1
	gopp.ErrPrint(err, sql)
	defer res.Close()

	sqlu.Rows2Each(res, func(rc int, row map[string]any) {
		values = append(values, row["value"].(string))
		names = append(names, row["name"].(string))
	})

	if gopp.Empty(values) {
		err = os.ErrNotExist
	}

	return
}

// ////
func (me *Localstore) DelMsgByKey(keyid string, feditype string) error {
	if true {

	}
	var sql = "update messages set disabled=1 where rowid=(select rowid from messages where eventid='%s' and feditype='%s' limit 2)"
	sql = fmt.Sprintf(sql, keyid, feditype)
	res, err := me.db.Exec(sql)
	gopp.ErrPrint(err)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	gopp.ErrPrint(err)
	if err != nil {
		return err
	}
	if n == 0 {
		return os.ErrNotExist
	} else if n > 1 {
		return fmt.Errorf("wtf del > 1, %d ???", n)
	}
	return nil
}

// todo 直接用 *Hookinfost 不太好吧
func (me *Localstore) Addmsg(hki *Hookinfost) error {
	rowo := hookinfost2messagetable(hki)
	return me.Addmsg2(rowo)
}

// todo implit
func (me *Localstore) Addmsg2(msgo *Messagestable) error {
	if false {
		return me._Addmsg2new(msgo)
	}
	if false {
		if msgo.Me == "" && runtime.GOOS != "android" {
			panic(msgo.Eventid)
		}
	}
	_, err := DBAddrowez(me.db, "messages", true, msgo, "eventid", "feditype")
	return err
}
func (me *Localstore) _Addmsg2new(msgo *Messagestable) error {
	sets, wheres, binds, err := UpsqlFields(true, msgo)
	gopp.ErrPrint(err, wheres)
	if err != nil {
		return err
	}

	var sql = fmt.Sprintf("insert into messages (%v) values (%v)", sets, wheres)
	// log.Println(sql, len(binds), binds)
	stmt, err := me.db.Prepare(sql)
	gopp.ErrPrint(err, sql, len(binds), binds)
	if err != nil {
		return err
	}
	defer stmt.Close()

	res, err := stmt.Exec(binds...)
	if gopp.ErrHave(err, "UNIQUE constraint failed") {
		return nil
	}
	gopp.ErrPrint(err, sql, res == nil)
	// log.Println("lastid", gopp.Retn(res.LastInsertId()), "affrow", gopp.Retn(res.RowsAffected()))
	return err
}

// 编辑历史消息
// 如果数据库查找不到报错返回，不会新添加
func (me *Localstore) Upmsg(msgo *Messagestable) error {
	_, err := DBUprowez(me.db, msgo.Table(), msgo, msgo.Keys()...)
	return err
}
func (me *Localstore) Upmsg1(evid string, newmsg string, title string, tags string, sendty int) error {
	nowt := time.Now()
	_, tmzone := nowt.Zone()

	msgo := &Messagestable{}
	msgo.Eventid = evid
	msgo.Content = newmsg
	msgo.Title = title
	msgo.Tags = tags
	msgo.Sendty = sendty
	msgo.Mtimems = nowt.UnixMilli()
	msgo.Tmzone = tmzone

	return me.Upmsg(msgo)
}
func (me *Localstore) Upmsg2(evid string, sendty int) error {
	nowt := time.Now()
	_, tmzone := nowt.Zone()

	msgo := &Messagestable{}
	msgo.Eventid = evid
	msgo.Sendty = sendty
	msgo.Mtimems = nowt.UnixMilli()
	msgo.Tmzone = tmzone
	return me.Upmsg(msgo)
}
func (me *Localstore) Upmsg3(evid string, newid string, sendty int) error {
	nowt := time.Now()
	_, tmzone := nowt.Zone()

	// 修改主键或者索引不适用
	msgo := &Messagestable{}
	msgo.Eventid = evid
	msgo.Sendty = sendty
	msgo.Mtimems = nowt.UnixMilli()
	msgo.Tmzone = tmzone
	return me.Upmsg(msgo)
}

// 现在与db的命名方式的映射，就是只把首字母大小，其他不变
type Messagestable struct {
	Id        int64
	Me        string
	Feditype  string
	Fedisite  string
	Eventid   string
	Roomid    string
	Roomname  string
	Sender    string
	Username  string
	Content   string
	Title     string
	Tags      string
	Msgtype   string
	Msgfmt    string
	Syncbatch string
	Disabled  int
	Ctimems   int64
	Mtimems   int64
	Sendty    int // is me sendout msg
	Tmzone    int

	Picurls string // but really []string
}

const (
	SendtyNone    = iota
	SendtySending = 1
	SendtySent    = 2
	SendtyError   = 3
)
const (
	MsgoptyNone    = iota
	MsgoptyNew     = 1
	MsgoptyEdit    = 2
	MsgoptyNewEdit = 3
)

func (me *Messagestable) Datadeppp(name string) any {
	var rv any

	// log.Println(me)
	var vx = reflect.ValueOf(me)
	fieldx := vx.Elem().FieldByName(name)
	// log.Println(name, fieldx)
	if !fieldx.IsValid() {
		switch name {
		case "Dtime":
			rv = "0s0ms"
		case "Mtimemsui":
			rv = TimemsToHhmm(me.Mtimems)
		case "Mtimemsuitip":
			rv = gopp.TimeToFmt1(time.UnixMilli(me.Mtimems))

		case "Msgtopline":
			rv = fmt.Sprintf("<span>%s</span><span>%s</span><span>%s</span><span>%s</span>", me.Sender, me.Roomname, me.Roomid, TimemsToHhmm(me.Mtimems))
		case "Msgbtmline":
			rv = fmt.Sprintf("<span>%s</span><span>%s</span><span>%s</span>", "fedisite link", me.Eventid, "0s0ms")

		// case "Msgmd2html":

		default:
			rv = name + " mtnf404"
		}
	} else {
		// log.Println(fieldx)
		rv = fieldx.Interface()
	}

	return rv
}
func (me *Messagestable) DedupKeydeppp() string {
	return me.Eventid
}
func (me *Messagestable) OrderKeydeppp() int64 {
	return me.Mtimems
}
func (hki *Messagestable) ExtractRoomItem() *RoomsTable {
	romrec := &RoomsTable{}
	romrec.Feditype = hki.Feditype
	romrec.Fedisite = hki.Fedisite
	romrec.Roomid = hki.Roomid
	romrec.Roomname = hki.Roomname
	romrec.Ctimems = hki.Ctimems
	romrec.Mtimems = hki.Mtimems
	romrec.Creator = hki.Sender
	return romrec
}

// 用于where
func (me *Messagestable) Keys() []string { return gopp.Sliceof("eventid", "feditype") }
func (me *Messagestable) Table() string  { return "messages" }

// cond with order part
func (me *Localstore) Loadmsgs(condsql string) ([]*Messagestable, error) {
	var sql = "select * from messages where 1=1 and " + condsql
	res, err := me.query(sql)
	gopp.ErrPrint(err, sql)
	defer res.Close()
	if err != nil {
		return nil, err
	}

	// msgs, err := me.msgrows2structs(res)
	msgs, err := sqlu.Rows2Struct[Messagestable](res)
	return msgs, err

}

// func (me *Localstore) msgrows2structs(res *sql.Rows) (msgs []*Messagestable, err error) {
// 	for res.Next() {
// 		msg := Messagestable{}
// 		err := res.Scan(&msg.Id, &msg.Me, &msg.Feditype, &msg.Fedisite, &msg.Eventid, &msg.Roomid, &msg.Roomname, &msg.Sender, &msg.Content, &msg.Msgtype, &msg.Msgfmt, &msg.Syncbatch, &msg.Disabled, &msg.Ctimems, &msg.Mtimems, &msg.Sendty, &msg.Username, &msg.Tmzone, &msg.Picurls)
// 		gopp.ErrPrint(err)
// 		if err != nil {
// 			return nil, err
// 		}
// 		msgs = append(msgs, &msg)
// 	}
// 	return msgs, nil
// }

func (me *Localstore) Ftsearch(keyword string, pno, pcnt int) ([]*Messagestable, error) {
	var sql = "select * from messages where 1=1 and content like '%%%s%%' order by rowid desc limit %d offset %d"
	sql = fmt.Sprintf(sql, keyword, pcnt, pcnt*pno)
	res, err := me.query(sql)
	gopp.ErrPrint(err, sql)
	defer res.Close()
	if err != nil {
		return nil, err
	}

	// msgs, err := me.msgrows2structs(res)
	msgs, err := sqlu.Rows2Struct[Messagestable](res)
	return msgs, err
}

// ///
// 现在与db的命名方式的映射，就是只把首字母大小，其他不变
type RoomsTable struct {
	Id       int64
	Roomid   string
	Roomname string
	Roomdesc string
	Roomico  string
	Creator  string
	Feditype string
	Fedisite string
	Ctimems  int64
	Mtimems  int64
	Roomver  int
}

// 用于where
func (me *RoomsTable) Keys() []string { return gopp.Sliceof("Roomid", "feditype") }
func (me *RoomsTable) Table() string  { return "rooms" }

func (me *RoomsTable) HasName() bool {
	return me != nil && me.Roomname != "" && me.Roomname != me.Roomid
}

func (me *RoomsTable) Data(name string) any {
	switch name {
	case "Id":
		return me.Id
	case "Roomid":
		if me.Feditype == fedcom.FediTypeNostr {
			encpk := NostrEncEventid(me.Roomid, true)
			rv := encpk
			rv = gopp.StrElideMid(encpk, 16)
			return rv
		}
		return me.Roomid
	case "Roomname":
		if me.Feditype == fedcom.FediTypeNostr && len(me.Roomname) == 64 {
			encpk := NostrEncEventid(me.Roomname, true)
			rv := encpk
			rv = gopp.StrElideMid(encpk, 16)
			return rv
		}
		return me.Roomname
	case "Roomico":
		return me.Roomico
	case "Roomdesc":
		return me.Roomdesc
	case "Creator":
		return me.Creator
	case "Feditype":
		return me.Feditype
	case "Fedisite":
		return me.Fedisite
	case "Roomver":
		return me.Roomver

	case "Ctimems":
		return me.Ctimems - 0 + uitmzone
	case "Ctimemsui":
		return gopp.TimeToFmt1(time.UnixMilli(me.Ctimems - 0*1000 + uitmzone))
	case "Mtimems":
		return me.Mtimems - 0 + uitmzone
	case "Mtimemsui":
		return gopp.TimeToFmt1(time.UnixMilli(me.Mtimems - 0*1000 + uitmzone))
	case "Mtimemsuitip":
		return gopp.TimeToFmt1(time.UnixMilli(me.Mtimems - 0*1000 + uitmzone))

	}
	return fmt.Sprintf("%s rtnf404", name)
}
func (me *RoomsTable) DedupKey() string {
	return me.Roomid //  fmt.Sprintf("%d", me.Ctimems)
}
func (me *RoomsTable) OrderKey() int64 {
	return -1 // me.Mtimems // me.Ctimems
}

func (me *Localstore) Addroom0(rowo *RoomsTable) error {
	if true {
		nowt := time.Now()
		if rowo.Ctimems == 0 || rowo.Mtimems == 0 {
			rowo.Ctimems, rowo.Mtimems = nowt.UnixMilli(), nowt.UnixMilli()
		}
		_, err := DBAddrowez(me.db, "rooms", true, rowo, rowo.Keys()...)
		return err
	}

	sets, wheres, binds, err := UpsqlFields(true, rowo)
	gopp.ErrPrint(err, wheres)
	if err != nil {
		return err
	}
	var sql = fmt.Sprintf("insert into rooms (%v) values (%v)", sets, wheres)
	stmt, err := me.db.Prepare(sql)
	gopp.ErrPrint(err, sql, len(binds), binds)
	if err != nil {
		return err
	}
	defer stmt.Close()

	res, err := me.exec2(stmt, binds...)
	if gopp.ErrHave(err, "UNIQUE constraint failed") {
		// update???
		return nil
	}
	gopp.ErrPrint(err, sql, res == nil)
	// log.Println("lastid", gopp.Retn(res.LastInsertId()), "affrow", gopp.Retn(res.RowsAffected()))
	return err
}

func (me *Localstore) Addroom(roomid string, roomname string, feditype string, fedisite string) error {
	var nowt = time.Now()

	rowo := &RoomsTable{}
	rowo.Roomid = roomid
	rowo.Roomname = roomname
	rowo.Feditype = feditype
	rowo.Fedisite = fedisite
	rowo.Ctimems = nowt.UnixMilli()
	rowo.Mtimems = rowo.Ctimems
	return me.Addroom0(rowo)
}

func (me *Localstore) Loadrooms(condsql string) ([]*RoomsTable, error) {
	var sql = "select * from rooms where 1=1 and " + condsql
	res, err := me.query(sql)
	gopp.ErrPrint(err, sql)
	defer res.Close()

	var msgs []*RoomsTable
	msgs, err = sqlu.Rows2Struct[RoomsTable](res)
	// for res.Next() {
	// 	msg := RoomsTable{}
	// 	err = res.Scan(&msg.Id, &msg.Roomid, &msg.Roomname, &msg.Roomdesc, &msg.Roomico, &msg.Creator, &msg.Feditype, &msg.Fedisite, &msg.Ctimems, &msg.Mtimems)
	// 	gopp.ErrPrint(err)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	msgs = append(msgs, &msg)
	// 	// log.Println(msg)
	// }
	return msgs, nil
}

func (me *Localstore) Loadroom(ro *RoomsTable) (rr *RoomsTable, err error) {

	wheres, binds, err := SelsqlFields(ro, "roomid", "feditype")
	if err != nil {
		return
	}
	var sql = fmt.Sprintf("select * from rooms where %v limit 2", wheres)
	stmt, err := me.db.Prepare(sql)
	gopp.ErrPrint(err, sql)
	defer stmt.Close()

	res, err := stmt.Query(binds...)
	gopp.ErrPrint(err, res == nil, sql, wheres, len(binds), binds)
	defer res.Close()

	rows, err := sqlu.Rows2Struct[RoomsTable](res)
	gopp.ErrPrint(err, sql)
	if err != nil {
		return
	}
	gopp.TruePrint(len(rows) != 1, len(rows), sql, binds)
	rr = gopp.FirstofGv(rows)
	if len(rows) == 0 {
		err = os.ErrNotExist
	}

	// for res.Next() {
	// 	rr = &RoomsTable{}
	// 	err = res.Scan(&rr.Id, &rr.Roomid, &rr.Roomname, &rr.Roomdesc, &rr.Roomico, &rr.Creator, &rr.Feditype, &rr.Fedisite, &rr.Ctimems, &rr.Mtimems)
	// 	gopp.ErrPrint(err)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	break
	// 	// log.Println(msg)
	// }

	return // nil, os.ErrNotExist
}

func (me *Localstore) UpRoom(uc *RoomsTable) error {
	_, err := DBUprowez(me.db, "rooms", uc, uc.Keys()...)
	return err
}

// ///////////////
// users
// 现在与db的命名方式的映射，就是只把首字母大小，其他不变
type FediUser struct {
	Ident    string
	Feditype string
	Fedisite string
	Name     string
	Icon     string
	Desc     string
	Ctimems  int64
	Mtimems  int64
	Lastseen int64 // lastmsgts if cannot known on/off line state
	Online   int   // now state
}

// 用于where
func (me *FediUser) Keys() []string { return gopp.Sliceof("ident", "feditype") }
func (me *FediUser) Table() string  { return "users" }

func (me *FediUser) HasName() bool {
	return me != nil && me.Name != "" && me.Name != me.Ident
}

func (me *Localstore) Adduser0(rowo *FediUser) error {

	nowt := time.Now()
	if rowo.Ctimems == 0 || rowo.Mtimems == 0 {
		rowo.Ctimems, rowo.Mtimems = nowt.UnixMilli(), nowt.UnixMilli()
	}
	_, err := DBAddrowez(me.db, "users", true, rowo, rowo.Keys()...)
	return err
}

func (me *Localstore) AddUser(u *FediUser) error {
	rowo := u
	return me.Adduser0(rowo)
}

func (me *Localstore) AddUser2(u *fedcom.FediAccountst) error {
	rowo := tmpusrobjpool2.Get().(*FediUser)
	defer tmpusrobjpool2.Put(gopp.ZeroStfields(rowo))

	// rowo := &FediUser{}
	rowo.Ident = u.Ident
	rowo.Name = u.Nick
	rowo.Desc = u.Desc
	rowo.Feditype = u.Type
	rowo.Fedisite = u.Site
	rowo.Icon = u.Iconurl
	rowo.Ctimems = u.Ctimems
	rowo.Mtimems = u.Ctimems

	err := me.Adduser0(rowo)

	return err
}

// https://stackoverflow.com/questions/58941114/insert-or-replace-multiple-rows-but-there-is-no-unique-or-primary-keys
// insert multiple rows in batch mode
func (me *Localstore) AddUsers(us []*fedcom.FediAccountst) error {
	if len(us) == 0 {
		return nil
	}
	droptbl := func() {
		sql := "DROP TABLE users_bitmp;"
		res, err := DBExec(me.db, sql)
		gopp.ErrPrint(err, sql, res != nil)
	}

	sql1 := `CREATE TEMP TABLE users_bitmp(ident text primary key, feditype text, fedisite text, name text, icon text, desc text, ctimems int, mtimems int, lastseen int default 0, online int default 0);`
	sql1 = `create temp table users_bitmp as select * from users limit 0;`
	res, err := DBExec(me.db, sql1)
	gopp.ErrPrint(err, "sql.up.users.111")
	if err != nil && strings.Contains(err.Error(), "already exists") {
		droptbl()
		res, err = DBExec(me.db, sql1)
		gopp.ErrPrint(err, sql1)
	}
	// defer droptbl()

	bdvals := []any{}
	sql2 := "INSERT INTO users_bitmp (ident, feditype, fedisite, name, icon, desc) VALUES "
	for idx, uo := range us {
		sql2 += "(?,?,?,?,?,?)"
		sql2 += gopp.IfElseStr(idx == len(us)-1, ";", ",")
		bdvals = append(bdvals, uo.Ident, uo.Type, uo.Site, uo.Name, uo.Iconurl, uo.Desc)
	}
	res, err = DBExec(me.db, sql2, bdvals...)
	gopp.ErrPrint(err, "sql.up.users.222")

	sql3 := `UPDATE users
   	SET (icon,desc) = (SELECT x.icon, x.desc
                                FROM users_bitmp AS x
                               WHERE x.ident=users.ident)
 	WHERE ident in (select ident from users_bitmp);`

	res, err = DBExec(me.db, sql3)
	gopp.ErrPrint(err, "sql.up.users.333")

	sql4 := `INSERT INTO users (ident, feditype, fedisite, name, icon, desc)
	SELECT data.ident, data.feditype, data.fedisite, data.name, data.icon, data.desc
	FROM users_bitmp as data LEFT JOIN users
     ON data.ident == users.ident
	WHERE users.ident IS NULL;`

	res, err = DBExec(me.db, sql4)
	gopp.ErrPrint(err, "sql.up.users.444")

	_ = res
	return err
}

// todo move to sqlu
// 现在与db的命名方式的映射，就是只把首字母大写，其他不变
// todo 结构体字段名和数据库字段名不一样的情况
// todo 带tag的结构体
// 可用于update/select/delete
// 如果是insert, wheres is values
// keys 只对非 insert 生效
// vx 支持结构体指针或者非指针
func UpsqlFields(isinsert bool, vx any, keys ...string) (sets string, wheres string, binds []any, err error) {
	sets, wheres, binds, err = sqlu.UpsqlFields(isinsert, vx, keys...)
	return
}

// SelsqlFields 和 UpsqlFields 还能合并吗，处理方式着实不同
func SelsqlFields(vx any, keys ...string) (wheres string, binds []any, err error) {
	wheres, binds, err = sqlu.SelsqlFields(vx, keys...)
	return
}

// todo how update mtimems only
// 由于结构体名字不规范，需要传递tbl名字
// 使用ez后续是没有考虑更复杂的sql的情况，后续可能有更完整的实现，像。。。
func DBAddrowez(db *sql.DB, tbl string, dup2up bool, vx any, keys ...string) (sql.Result, error) {
	return sqlu.DBAddrowez(db, tbl, dup2up, vx, keys...)
}

// 由于结构体名字不规范，需要传递tbl名字
func DBDelrowez(db *sql.DB, tbl string, vx any, keys ...string) (sql.Result, error) {
	return sqlu.DBDelrowez(db, tbl, vx, keys...)
}

// todo 现在还不能update keys 中的字段
// 由于结构体名字不规范，需要传递tbl名字
func DBUprowez(db *sql.DB, tbl string, vx any, keys ...string) (sql.Result, error) {
	return sqlu.DBUprowez(db, tbl, vx, keys...)
}

// todo return affect rows, insertid
func DBExec(db *sql.DB, sql string, binds ...any) (sql.Result, error) {
	return sqlu.DBExec(db, sql, binds...)
}
func DBExec2(sql string, binds ...any) (sql.Result, error) {
	return sqlu.DBExec(Locdb().db, sql, binds...)
}

func (me *Localstore) UpUser(uc *FediUser) error {
	_, err := DBUprowez(me.db, "users", uc, uc.Keys()...)
	return err
}

func (me *Localstore) LoadUser(uc *FediUser) (ur *FediUser, err error) {

	sets, wheres, binds, err := UpsqlFields(false, uc, "ident", "feditype")
	gopp.ErrPrint(err, uc, sets, wheres, binds)
	if err != nil {
		return
	}

	var sql = fmt.Sprintf("select * from users where %v limit 2", wheres)
	stmt, err := me.db.Prepare(sql)
	gopp.ErrPrint(err, sql)
	defer stmt.Close()

	res, err := stmt.Query(binds...)
	gopp.ErrPrint(err, res != nil)
	defer res.Close()

	rows, err := sqlu.Rows2Struct[FediUser](res)
	gopp.ErrPrint(err, sql)
	if err != nil {
		return
	}
	gopp.TruePrint(len(rows) != 1, len(rows), sql, binds)
	ur = gopp.FirstofGv(rows)
	if len(rows) == 0 {
		err = os.ErrNotExist
	}

	// for res.Next() {
	// 	ur = &FediUser{}
	// 	err = res.Scan(&ur.Ident, &ur.Feditype, &ur.Fedisite, &ur.Name, &ur.Iconurl, &ur.Desc, &ur.Ctimems, &ur.Mtimems)
	// 	gopp.ErrPrint(err)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	break
	// 	// log.Println(msg)
	// }

	return
}

// //////////////
// list value table
const (
	LVNone = iota
	LVFavorit
	LVBlackuid
	LVBlackword
	LVFollowed
	LVFollowme
	LVSearch
	LVEmoji
	LVReplyTmpl
	LVUserLabel
	// LVFriend
)

// 现在与db的命名方式的映射，就是只把首字母大小，其他不变
// 应该叫属性表？
type ListValue struct {
	Keyid    string // maybe uid, roomid, msgid
	Value    string
	Lvtype   int // keyid + value + lvtype = unique
	Disabled int

	Ctimems int64
	Mtimems int64
}

func (me *ListValue) Keys() []string { return []string{"keyid", "lvtype"} }
func (me *ListValue) Table() string  { return "listvalues" }

func (me *Localstore) AddListValue0(rowo *ListValue) error {
	_, err := DBAddrowez(me.db, "listvalues", false, rowo, rowo.Keys()...)
	if sqlu.IsDupkey(err) {
		rowo.Value = ""
		rowo.Ctimems = 0
		_, err = DBUprowez(me.db, rowo.Table(), rowo, rowo.Keys()...)
	}
	return err
}

func (me *Localstore) AddListValue(keyid string, value string, lvtype int) (err error) {
	var nowt = time.Now()
	rowo := &ListValue{}
	rowo.Keyid = keyid
	rowo.Value = value
	rowo.Lvtype = lvtype
	rowo.Ctimems = nowt.UnixMilli()
	rowo.Mtimems = nowt.UnixMilli()

	return me.AddListValue0(rowo)
}

func (me *Localstore) GetListValues(keyid string, lvtype int) (lvs []*ListValue, err error) {
	var sql = "select * from listvalues where 1=1 and keyid=%v and lvtype=%d"
	res, err := me.query(sql)
	gopp.ErrPrint(err, sql)
	defer res.Close()

	lvs, err = sqlu.Rows2Struct[ListValue](res)

	return
}

func (me *Localstore) Dellv(lvtype int, keyid string) error {
	lvo := &ListValue{}
	lvo.Lvtype = lvtype
	lvo.Keyid = keyid
	_, err := DBDelrowez(me.db, lvo.Table(), lvo, lvo.Keys()...)
	return err
}

// like used emoji, searchs
// add first, then remote oldest
func (me *Localstore) AddlvLimited(keyid string, value string, lvtype int, limit int) error {
	err := me.AddListValue(keyid, value, lvtype)
	gopp.ErrPrint(err, keyid, value, lvtype)
	if err != nil {
		return err
	}

	res, err := me.lvkeepn(keyid, lvtype, limit)
	gopp.ErrPrint(err, res == nil)

	return err
}

func (me *Localstore) lvkeepn(keyid string, lvtype int, limit int) (sql.Result, error) {
	var sql = "delete from listvalues where oid in (select oid from listvalues where keyid=? and lvtype=? order by mtimems desc limit 99 offset ?)"
	var binds = []any{keyid, lvtype, limit}

	res, err := DBExec(me.db, sql, binds...)
	gopp.ErrPrint(err, res == nil, sql, len(binds), binds)

	log.Println(gopp.ToStr(res, 1), sql, binds)
	return res, err
}
