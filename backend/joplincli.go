package backend

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Kasita-Inc/gadget/stringutil"
	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

// joplin数据库客户端API
// 向joplin的s3同步数据库直接写入数据
// note: 可能需要关闭joplin客户端的版本历史功能，在joplin客户端修改后可能会出错的，

const (
	JoplinTypeNote     = 1
	JoplinTypeNotebook = 2
	JoplinTypeImage    = 4
	JoplinTypePatch    = 13
)

// 32byte hex, like md5
func joplinnewid() string {
	id := fedcom.RandUuid()
	id = strings.ReplaceAll(id, "-", "")
	return id
}

// type_之后不能有换行
func JoplinNewNotebook(name string) (id string, body string) {
	body = `%s

id: %s
created_time: %s
updated_time: %s
user_created_time: %s
user_updated_time: %s
encryption_cipher_text: 
encryption_applied: 0
parent_id: 
is_shared: 0
share_id: 
master_key_id: 
icon: 
user_data: 
deleted_time: 0
type_: 2`

	id = joplinnewid()
	var nowtm = time.Now().UTC()
	var strtm = fedcom.TimeRfc3389ms(nowtm)
	body = fmt.Sprintf(body, name, id, strtm, strtm, strtm, strtm)

	return
}

func JoplinNewNote(content string, pid string, eid string, usertime time.Time) (id string, body string) {
	body = `%s

%s

id: %s
parent_id: %s
created_time: %s
updated_time: %s
is_conflict: 0
latitude: 0.00000000
longitude: 0.00000000
altitude: 0.0000
author: 
source_url: 
is_todo: 0
todo_due: 0
todo_completed: 0
source: joplin
source_application: net.cozic.joplin-mobile
application_data: 
order: %d
user_created_time: %s
user_updated_time: %s
encryption_cipher_text: 
encryption_applied: 0
markup_language: 1
is_shared: 0
share_id: 
conflict_original_id: 
master_key_id: 
user_data: 
deleted_time: 0
type_: 1`

	id = gopp.IfElseStr(eid != "", eid, joplinnewid())
	// var title = SubstrNospace(content, 32)
	var title = stringutil.SafeSubstring(content, 0, 54)
	var nowtm = time.Now().UTC()
	var strtm = fedcom.TimeRfc3389ms(nowtm)
	var inttm = nowtm.UnixMilli()
	var usertm = strtm
	// var userinttm = inttm
	if usertime != gopp.ZeroTime {
		usertm = fedcom.TimeRfc3389ms(usertime)
		// userinttm = usertime.UnixMilli()
	}
	body = fmt.Sprintf(body, title, content, id, pid, strtm, strtm, inttm, usertm, usertm)

	return
}

func JoplinNewImage(name string, fsize int, mime string, ext string, usertime time.Time) (id string, body string) {
	body = `%s

id: %s
mime: %s
filename: 
created_time: %s
updated_time: %s
user_created_time: %s
user_updated_time: %s
file_extension: %s
encryption_cipher_text: 
encryption_applied: 0
encryption_blob_encrypted: 0
size: %d
is_shared: 0
share_id: 
master_key_id: 
user_data: 
blob_updated_time: %d
ocr_text: 
ocr_details: 
ocr_status: 0
ocr_error: 
type_: 4`

	id = joplinnewid()
	var nowtm = time.Now().UTC()
	var strtm = fedcom.TimeRfc3389ms(nowtm)
	var inttm = nowtm.UnixMilli()
	// var mime = ""
	// var ext = ""
	// var fsize = 0
	body = fmt.Sprintf(body, name, id, mime, strtm, strtm, strtm, strtm, ext, fsize, inttm)

	return
}

// joplin format body
// with update/replace feature
func JoplinS3storePut(ezauth string, id string, body string) error {
	// var pid = ""
	var bucket = s3storedftbkt
	var pfx = ""
	var filename = fmt.Sprintf("%s.md", id)

	err := s3httpdbput(ezauth, []byte(body), bucket, pfx, filename)

	return err
}

func JoplinS3storeDelete(ezauth string, id string) error {

	var bucket = s3storedftbkt
	var pfx = ""
	var filename = fmt.Sprintf("%s.md", id)

	err := s3httpdbdelete(ezauth, bucket, pfx, filename)

	return err
}

// ////
func JoplinGetNote(ezauth string, noteid string) (string, error) {
	var sql = "select * from s3store where path='%s.md' limit 3"
	sql = fmt.Sprintf(sql, noteid)
	jso, err := HttpDBQuery(ezauth, sql)
	gopp.ErrPrint(err, ezauth, noteid, sql)
	if err != nil {
		return "", err
	}

	bdata, err := jso.MarshalJSON()
	gopp.ErrPrint(err, sql)

	return string(bdata), err
}

// ///
// should => FediRecord
type JoplinMeta struct {
	Parentid string
	Size     int
	Type_    int
	Ismd     bool //markup_language
	Istodo   bool
	Fileext  string
	Mime     string
	Filename string
}

// 反向遍历行，直到一个空行为止，是元数据
// 再往前是内容和标题
// 应该元数据之后没有空行。。。
func JoplinRawNoteParse(content string) *fedcom.FediRecord {
	lines := strings.Split(content, "\n")
	metas := map[string]string{}
	for i := len(lines) - 1; i >= 0; i-- {
		line := lines[i]
		if line == "" {
			// meta lines done
			// log.Println(i, "meta lines done")
			break
		}
		kv := strings.Fields(line)
		// log.Println(i, kv)
		value := strings.TrimSpace(line[len(kv[0])+1:])
		key := strings.Trim(kv[0], ": ")
		metas[key] = value
	}
	log.Println(metas)
	var jlmeta = &JoplinMeta{}
	var hki = &fedcom.FediRecord{}
	hki.Feditype = fedcom.FediTypeJoplin
	for k, v := range metas {
		switch k {
		case "id":
			hki.Srcid = v
		case "parent_id":
			hki.Channel = v
			hki.Channame = envcfg.JoplinChanmap[v]
		case "size":
			sz := gopp.MustInt(v)
			// sz = gopp.Minv(sz, len(content)).(int)
			sz = gopp.IfElseInt(sz > len(content), len(content), sz)
			hki.Content = content[:sz]
		case "type_":
			hki.Msgtype = v
		case "markup_language":
			hki.Msgfmt = gopp.IfElseStr(v == "1", "md", "text")

		case "user_created_time":
			ctimems := gopp.MustInt64(v)
			hki.Ctimems = ctimems
		case "user_updated_time":
			mtimems := gopp.MustInt64(v)
			hki.Ctimems = mtimems

		case "created_time":
		case "updated_time":
		case "is_todo":
			jlmeta.Istodo = v == "1"
		case "deleted_time":
			t := gopp.MustInt64(v)
			hki.Deleting = t != 0
		case "source_url":
			hki.Srcurl = v
		case "file_extension":
			jlmeta.Fileext = v
		case "mime":
			jlmeta.Mime = v
		case "filename":
			jlmeta.Filename = v
		}
	}

	log.Println(hki.DbgStrs(), hki, jlmeta)

	return hki
}
