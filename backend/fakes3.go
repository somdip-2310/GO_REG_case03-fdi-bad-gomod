package backend

import (
	// "crypto/rand"

	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"

	"github.com/johannesboyne/gofakes3/backend/s3mem"

	fks3 "github.com/johannesboyne/gofakes3"
)

var _ = s3mem.New
var _ = fks3.DefaultSkewLimit

// todo webhook

/*
base path is /s3api/

GET /s3api/dftbkt/info.json

HEAD /s3api/dftbkt/

DELETE /s3api/dftbkt/locks/2_2_039d22bd10594e58805cde180c8aa73c.json

*/

// local test
var s3disk = os.Getenv("HOME") + "/aprog/s3disk"

// now if only for joplin
// local test url: http://localhost:80/s3api/?any
func Fakes3Handler(w http.ResponseWriter, r *http.Request, ezauth string) {
	// log.Println("======================= ooo hereee")
	// sto := &s3store{s3storefields{w: w, r: r}}
	sto := &s3httpdb{s3storefields{w: w, r: r, ezauth: ezauth}}
	sto.run()
	r.Body.Close()
}

func NowUTC() time.Time {
	return time.Now().UTC()
}

type s3httpdb struct {
	s3storefields
}

type s3store struct {
	s3storefields
}
type s3storefields struct {
	ezauth   string
	w        http.ResponseWriter
	r        *http.Request
	body     []byte
	cclen    int
	reqmth   string
	bucket   string
	fullpath string // /s3api/bucket/{thispart}
	file     string // /s3api/bucket/dirpfx/{thispart}

	// delimiter=%2F&list-type=2&prefix=
	delimiter string
	listtype  string // list-type
	prefix    string

	xid string // x-id
}

// ///////////
// some like webdav, or onedrive, or other, or even fediverse network
type s3replica interface {
	listdir()
	getfile()
	putfile()
	delfile()
}

const s3storedftbkt = "dftbkt"

// ////////////////////////
func (s3 *s3httpdb) run() {
	var r = s3.r

	// initial vars
	s3.reqmth = r.Method
	fields := strings.Split(r.URL.Path[1:], "/")
	// log.Println(len(fields), fields, r.URL.Path)
	s3.bucket = fields[1]
	s3.fullpath = strings.Join(fields[2:], "/")

	s3.delimiter = r.Form.Get("delimiter")
	s3.prefix = r.Form.Get("prefix")
	s3.listtype = r.Form.Get("list-type")
	s3.xid = r.Form.Get("x-id")

	if !s3.isdir() {
		pos := strings.LastIndex(s3.fullpath, "/")
		s3.prefix = s3.fullpath[:pos+1]
		s3.file = s3.fullpath[pos+1:]
	}

	switch s3.reqmth {
	case http.MethodHead:
		s3.dohead()
	case http.MethodGet:
		s3.doget()
	case http.MethodPut:
		s3.doput()
	case http.MethodPost:
		s3.dopost()
	case http.MethodDelete:
		s3.dodelete()
	default:
		HttpRespJson(s3.w, 500, map[string]any{})
	}
}

// getfile GET /s3api/dftbkt/info.json?
// getdir GET /s3api/dftbkt/?delimiter=%2F&list-type=2&prefix=locks%2F

func (s3 *s3httpdb) dogetfile() {
	var sql = "select * from s3store where deleted=0 and bucket=:bucket and prefix=:prefix and path=:path  limit 3"
	var binds = map[string]any{":path": s3.file, ":prefix": s3.prefix, ":bucket": s3.bucket}
	resp, err := HttpDBExecFull("prepare", sql, binds, nil, s3.ezauth)
	gopp.ErrPrint(err, sql, binds)
	if err != nil {
		HttpRespJson(s3.w, gopp.IfElseInt(gopp.ErrHave(err, "status code: 429"), 429, 500), err.Error())
		return
	}

	gopp.ZeroPrint(resp.Get("rowcnt").MustInt(), sql, resp, binds)
	if resp.Get("rowcnt").MustInt() == 0 {
		HttpRespJson(s3.w, 404, nil)
		return
	}
	if resp.Get("rowcnt").MustInt() != 1 {
		// httpRespJson(s3.w, 404, nil)
		log.Println("wtf", s3.prefix, s3.file, resp)
	}

	var rows = resp.Get("rows")
	var row = rows.GetIndex(0)
	bdata := row.Get("content").MustString()
	log.Println("Got File", row.Get("size").MustInt(), s3.prefix, s3.file, fedcom.SubstrNospace(bdata, 64))

	s3.w.Header().Set("content-length", fmt.Sprintf("%v", len(bdata)))
	HttpRespText(s3.w, 200, bdata, gopp.HttpCTText)
	// httpRespJson(s3.w, 500, nil)
}
func (s3 *s3httpdb) dogetdir() {
	var sql = "select id,path,ctimems,mtimems,size from s3store where deleted=0 and bucket=:bucket and prefix=:prefix limit 50000000"
	var binds = map[string]any{
		":bucket": s3.bucket, ":prefix": s3.prefix,
	}
	resp, err := HttpDBExecFull("prepare", sql, binds, nil, s3.ezauth)
	gopp.ErrPrint(err, sql, binds)
	// log.Println(resp)
	if err != nil {
		HttpRespJson(s3.w, 500, err.Error())
		return
	}

	if resp.Get("rowcnt").MustInt() == 0 {
		// httpRespJson(s3.w, 404, nil)
	}

	// todo checksum and etag, let client know more
	var cctmpl = `<Contents>
	<ChecksumAlgorithm></ChecksumAlgorithm>
	<ETag></ETag>
	<Key>%s</Key>
	<LastModified>%v</LastModified>
	<Owner>
	   <DisplayName></DisplayName>
	   <ID></ID>
	</Owner>
	<RestoreStatus>
	   <IsRestoreInProgress>false</IsRestoreInProgress>
	   <RestoreExpiryDate>0</RestoreExpiryDate>
	</RestoreStatus>
	<Size>%v</Size>
	<StorageClass></StorageClass>
 </Contents>`

	var ccarr []string
	rows := resp.Get("rows")

	for i := 0; i < len(rows.MustArray()); i++ {
		row := rows.GetIndex(i)
		file := row.Get("prefix").MustString() + "/" + row.Get("path").MustString()
		timems := time.UnixMilli(row.Get("mtimems").MustInt64())
		fsize := row.Get("size").MustInt64()
		ccarr = append(ccarr, fmt.Sprintf(cctmpl, file, fedcom.TimeRfc3389ms(timems), fsize))
		// log.Println(i, row.Get("prefix").MustString(), row.Get("path").MustString(), TimeRfc3389ms(timems), fsize)
	}
	var ccbody = strings.Join(ccarr, "\n")

	var restr = `<?xml version="1.0" encoding="UTF-8"?>
		<ListBucketResult>
		   <IsTruncated>false</IsTruncated>
		  %s
		<Name>%s</Name>
		<Prefix>%s</Prefix>
		<Delimiter>%s</Delimiter>
		<MaxKeys>0</MaxKeys>
		<CommonPrefixes>
			<Prefix></Prefix>
		</CommonPrefixes>
		<EncodingType></EncodingType>
		<KeyCount>0</KeyCount>
		<ContinuationToken></ContinuationToken>
		<NextContinuationToken></NextContinuationToken>
		<StartAfter></StartAfter>
		</ListBucketResult>`
	restr = fmt.Sprintf(restr, ccbody, s3.bucket, s3.prefix, s3.delimiter)

	log.Println("Got entry", len(rows.MustArray()), len(restr), "bytes", s3.bucket, "pfx", s3.prefix, "file", s3.file)

	s3.w.Header().Set("x-amz-request-charged", "RequestCharged") // x-amz-request-charged: RequestCharged
	HttpRespText(s3.w, 200, restr, gopp.HttpCTXml)
	return

	HttpRespJson(s3.w, 500, nil)
}
func (s3 *s3httpdb) doget() {
	if s3.isdir() {
		s3.dogetdir()
	} else {
		s3.dogetfile()
	}
}

func (s3 *s3httpdb) ospath() string {
	fpath := s3disk + "/" + s3.bucket + "/" + s3.file

	if s3.prefix != "" {
		fpath += "/" + s3.prefix
	}
	// log.Println(s3.listtype, s3.prefix, s3.file, fpath)

	return fpath
}
func (s3 *s3httpdb) basedir() string {
	return filepath.Dir(s3.ospath())
}
func (s3 *s3httpdb) isdir() bool {
	// for obsidian
	if s3.prefix == "" && s3.fullpath == "" {
		return true
	}
	// for joplin
	if s3.listtype != "" && s3.delimiter != "" {
		return true
	}
	return false
}
func (s3 *s3httpdb) emkdir(dir string) error {
	if gopp.FileExist2(dir) {
		return nil
	}
	err := os.MkdirAll(dir, 0755)
	gopp.ErrPrint(err, dir)
	return err
}

// PUT /s3api/dftbkt/locks/2_1_4abf3dc9493442619a07dc5878770532.json

func (s3 *s3httpdb) doput() {
	defer s3.r.Body.Close()
	bdata, err := io.ReadAll(s3.r.Body)
	gopp.ErrPrint(err, s3.fullpath, s3.r.URL)
	s3.cclen = len(bdata)
	s3.body = bdata
	log.Println("Puting file", s3.cclen, s3.prefix, s3.file, s3.fullpath)

	// s3htdbdoput(s3)
	err = s3httpdbput(s3.ezauth, s3.body, s3.bucket, s3.prefix, s3.file)

	if err != nil {
		HttpRespJson(s3.w, 500, err.Error())
		return
	}

	/////

	if err == nil {
		/*
			HTTP/1.1 200
			x-amz-expiration: Expiration
			ETag: ETag
			x-amz-checksum-crc32: ChecksumCRC32
			x-amz-checksum-crc32c: ChecksumCRC32C
			x-amz-checksum-sha1: ChecksumSHA1
			x-amz-checksum-sha256: ChecksumSHA256
			x-amz-server-side-encryption: ServerSideEncryption
			x-amz-version-id: VersionId
			x-amz-server-side-encryption-customer-algorithm: SSECustomerAlgorithm
			x-amz-server-side-encryption-customer-key-MD5: SSECustomerKeyMD5
			x-amz-server-side-encryption-aws-kms-key-id: SSEKMSKeyId
			x-amz-server-side-encryption-context: SSEKMSEncryptionContext
			x-amz-server-side-encryption-bucket-key-enabled: BucketKeyEnabled
			x-amz-request-charged: RequestCharged
		*/

		var restr = `
		x-amz-expiration: %v
		ETag: %v
		x-amz-checksum-crc32: 
		x-amz-checksum-crc32c: 
		x-amz-checksum-sha1: 
		x-amz-checksum-sha256: 
		x-amz-server-side-encryption: 
		x-amz-version-id: 0
		x-amz-server-side-encryption-customer-algorithm:
		x-amz-server-side-encryption-customer-key-MD5:
		x-amz-server-side-encryption-aws-kms-key-id:
		x-amz-server-side-encryption-context:
		x-amz-server-side-encryption-bucket-key-enabled: false
		x-amz-request-charged: RequestCharged`
		restr = fmt.Sprintf(restr, "", "")
		_ = restr

		s3.w.Header().Set("x-amz-version-id", "0")
		s3.w.Header().Set("x-amz-request-charged", "RequestCharged")
		HttpRespJson(s3.w, 200, map[string]any{})
		return
	}
	HttpRespJson(s3.w, 500, map[string]any{})
}

// 解决内容太长输出log的问题
func bindsnocontent(binds map[string]any) map[string]any {
	res := map[string]any{}
	for k, v := range binds {
		if reflect.TypeOf(v).Kind() == reflect.String {
			if len(v.(string)) > 128 {
				res[k] = gopp.SubStr(v.(string), 128)
				continue
			}
		}
		res[k] = v
	}
	return res
}

// todo http 413 error
func s3httpdbput(ezauth string, bdata []byte, bucket, prefix string, file string) error {
	// var nowt = NowUTC()
	var nowt = time.Now()

	stpfx := prefix
	stfile := file

	md5val := gopp.Md5AsStr(bdata)
	sha1val := gopp.Sha1AsStr(bdata)
	sha256val := gopp.Sha256AsStr(bdata)

	var sql = "insert into s3store (bucket,prefix,path,ctimems,mtimems,content,size,md5val,sha1val,sha256val) values (:bucket,:prefix,:path,:ctimems,:mtimems,:content,:size,:md5val,:sha1val,:sha256val) on DUPLICATE KEY UPDATE ctimems=:ctimems2,mtimems=:mtimems2,content=:content2,size=:size2,md5val=:md5val2,sha1val=:sha1val2,sha256val=:sha256val2"
	var binds = map[string]any{
		":bucket": bucket, ":prefix": stpfx, // s3.prefix,
		":path":    stfile, // s3.file,
		":content": string(bdata), ":size": len(bdata),
		":ctimems": nowt.UnixMilli(), ":mtimems": nowt.UnixMilli(),
		":md5val": md5val, ":sha1val": sha1val, ":sha256val": sha256val,
		":content2": string(bdata), ":size2": len(bdata),
		":ctimems2": nowt.UnixMilli(), ":mtimems2": nowt.UnixMilli(),
		":md5val2": md5val, ":sha1val2": sha1val, ":sha256val2": sha256val,
	}
	resp, err := HttpDBExecFull("prepare", sql, binds, nil, ezauth)
	gopp.ErrPrint(err, sql, bindsnocontent(binds))
	if resp != nil {
		gopp.ZeroPrint(resp.Get("rowcnt").MustInt(), sql, bindsnocontent(binds))
	}
	if err != nil && gopp.ErrHave(err, "Duplicate entry") {

	}

	go NlyPostJsonProc("/dbreplicacond", map[string]any{"table": "s3store", "cond": fmt.Sprintf("bucket='%s' and prefix='%s' and path='%s'", bucket, prefix, file)}, url.Values{"ezauth": []string{ezauth}})

	if true {
		// dryrun now, params not enough
		cond := fmt.Sprintf("bucket='%s' and prefix='%s' and path='%s'", bucket, prefix, file)
		name := "s3httpdb.put./dbreplicacond"
		value := map[string]any{"table": "s3store", "cond": cond}
		err = JobQ().Enqueuex(name, value, fedcom.HookxpItemExpire, rand.Int()%7+1)
	}
	return err
}

func (s3 *s3httpdb) dopost() {
	HttpRespJson(s3.w, 500, map[string]any{})
}

// DELETE /s3api/dftbkt/locks/2_1_4abf3dc9493442619a07dc5878770532.json

func (s3 *s3httpdb) dodelete() {
	var err = s3httpdbdelete(s3.ezauth, s3.bucket, s3.prefix, s3.file)
	if err == nil {
		s3.w.Header().Set("x-amz-request-charged", "RequestCharged")
		HttpRespJson(s3.w, 200, map[string]any{})
		return
	}

	HttpRespJson(s3.w, 500, map[string]any{})
}
func s3httpdbdelete(ezauth string, bucket string, prefix string, filename string) error {
	var nowt = time.Now()

	if false {
		var sql = "update s3store set deleted=1,mtimems=:mtimems where bucket=:bucket and prefix=:prefix and path=:path limit 3"
		var binds = map[string]any{
			":bucket":  bucket,
			":prefix":  prefix,
			":path":    filename,
			":mtimems": nowt.UnixMilli(),
		}
		resp, err := HttpDBExecFull("prepare", sql, binds, nil, ezauth)
		gopp.ErrPrint(err, sql, binds)
		gopp.ZeroPrint(resp.Get("rowcnt").MustInt(), "update 0 line", resp, sql, binds)
		return err
	} else {
		var sql = "delete from s3store where bucket=:bucket and prefix=:prefix and path=:path limit 3"
		var binds = map[string]any{
			":bucket": bucket,
			":prefix": prefix,
			":path":   filename,
		}
		resp, err := HttpDBExecFull("prepare", sql, binds, nil, ezauth)
		gopp.ErrPrint(err, sql, binds)
		gopp.ZeroPrint(resp.Get("rowcnt").MustInt(), "delete 0 line", resp, sql, binds)

		///// hook like codes
		go NlyPostJsonProc("/dbreplicacond", map[string]any{"table": "s3store", "cond": fmt.Sprintf("bucket='%s' and prefix='%s' and \"path\"='%s'", bucket, prefix, filename)}, url.Values{"ezauth": []string{ezauth}})

		if true {
			// dryrun now, params not enough
			cond := fmt.Sprintf("bucket='%s' and prefix='%s' and path='%s'", bucket, prefix, filename)
			name := "s3httpdb.delete./dbreplicacond"
			value := map[string]any{"table": "s3store", "cond": cond}
			err = JobQ().Enqueuex(name, value, fedcom.HookxpItemExpire, rand.Int()%7+1)
			gopp.ErrPrint(err, name, value)
		}
		return err
	}

}

// todo 合并 dohead 和 dogetfile的实现，一种取内容，一种不取内容
func (s3 *s3httpdb) dohead() {

	// todo, head method dont get content
	var sql = "select * from s3store where deleted=0 and bucket=:bucket and prefix=:prefix and path=:path  limit 3"
	var binds = map[string]any{":path": s3.file, ":prefix": s3.prefix, ":bucket": s3.bucket}
	resp, err := HttpDBExecFull("prepare", sql, binds, nil, s3.ezauth)
	gopp.ErrPrint(err, sql, binds)
	gopp.ZeroPrint(resp.Get("rowcnt").MustInt(), sql, resp, binds)
	if err != nil {
		HttpRespJson(s3.w, 500, err.Error())
		return
	}

	if resp.Get("rowcnt").MustInt() == 0 {
		HttpRespJson(s3.w, 404, nil)
		return
	}
	if resp.Get("rowcnt").MustInt() != 1 {
		// httpRespJson(s3.w, 404, nil)
		log.Println("wtf", s3.prefix, s3.file, resp)
	}

	var rows = resp.Get("rows")
	var row = rows.GetIndex(0)
	bdata := row.Get("content").MustString()
	sha1val := gopp.Sha1Str(bdata)
	sha256val := gopp.Sha256AsStr([]byte(bdata))
	log.Println("Got File", row.Get("size").MustInt(), s3.prefix, s3.file, fedcom.SubstrNospace(bdata, 64))

	s3.w.Header().Set("x-amz-checksum-sha1", sha1val)
	s3.w.Header().Set("x-amz-checksum-sha256", sha256val)
	s3.w.Header().Set("content-length", fmt.Sprintf("%v", len(bdata)))
	// 这一行最重要
	s3.w.Header().Set("Last-Modified", fedcom.TimeRfc7231(time.UnixMilli(row.Get("mtimems").MustInt64())))

	// log.Println(s3.w.Header())
	HttpRespText(s3.w, 200, "", gopp.HttpCTText)
	// httpRespText(s3.w, 200, bdata, gopp.HttpCTText)

	// httpRespJson(s3.w, http.StatusOK, map[string]any{})
}

//////////////////////////

func (s3 *s3store) run() {
	var r = s3.r

	// initial vars
	s3.reqmth = r.Method
	fields := strings.Split(r.URL.Path[1:], "/")
	// log.Println(len(fields), fields, r.URL.Path)
	s3.bucket = fields[1]
	s3.file = strings.Join(fields[2:], "/")

	s3.delimiter = r.Form.Get("delimiter")
	s3.prefix = r.Form.Get("prefix")
	s3.listtype = r.Form.Get("list-type")
	s3.xid = r.Form.Get("x-id")

	switch s3.reqmth {
	case http.MethodHead:
		s3.dohead()
	case http.MethodGet:
		s3.doget()
	case http.MethodPut:
		s3.doput()
	case http.MethodPost:
		s3.dopost()
	case http.MethodDelete:
		s3.dodelete()
	default:
		HttpRespJson(s3.w, 500, map[string]any{})
	}
}

func (s3 *s3store) doget() {
	var r = s3.r

	fpath := s3disk + "/" + s3.bucket + "/" + s3.file

	// list-type
	pfx := r.Form.Get("prefix")
	delimiter := r.Form.Get("delimiter")

	if pfx != "" {
		fpath += "/" + pfx
	}
	// log.Println(lsty, pfx, s3.file, fpath)

	if r.Form.Has("list-type") {

		if !gopp.FileExist2(fpath) {
			err := os.MkdirAll(fpath, 0755)
			gopp.ErrPrint(err)
		}

	}

	if gopp.IsDir(fpath) {

		fes, err := os.ReadDir(fpath)
		gopp.ErrPrint(err, fpath)

		var ccarr []string

		var cctmpl = `<Contents>
		<ChecksumAlgorithm></ChecksumAlgorithm>
		<ETag></ETag>
		<Key>%s</Key>
		<LastModified>%v</LastModified>
		<Owner>
		   <DisplayName></DisplayName>
		   <ID></ID>
		</Owner>
		<RestoreStatus>
		   <IsRestoreInProgress>false</IsRestoreInProgress>
		   <RestoreExpiryDate>0</RestoreExpiryDate>
		</RestoreStatus>
		<Size>%v</Size>
		<StorageClass></StorageClass>
	 </Contents>`

		for _, fe := range fes {
			fi, err := fe.Info()
			gopp.ErrPrint(err, fe)
			ccarr = append(ccarr, fmt.Sprintf(cctmpl, fe.Name(), fedcom.TimeRfc3389ms(fi.ModTime()), fi.Size()))
		}
		var ccbody = strings.Join(ccarr, "\n")

		var restr = `<?xml version="1.0" encoding="UTF-8"?>
		<ListBucketResult>
		   <IsTruncated>false</IsTruncated>
		  %s
		<Name>%s</Name>
		<Prefix>%s</Prefix>
		<Delimiter>%s</Delimiter>
		<MaxKeys>0</MaxKeys>
		<CommonPrefixes>
			<Prefix></Prefix>
		</CommonPrefixes>
		<EncodingType></EncodingType>
		<KeyCount>0</KeyCount>
		<ContinuationToken></ContinuationToken>
		<NextContinuationToken></NextContinuationToken>
		<StartAfter></StartAfter>
		</ListBucketResult>`
		restr = fmt.Sprintf(restr, ccbody, s3.bucket, pfx, delimiter)

		s3.w.Header().Set("x-amz-request-charged", "RequestCharged") // x-amz-request-charged: RequestCharged
		HttpRespText(s3.w, 200, restr, gopp.HttpCTXml)
		return
	} else {

	}

	fok := gopp.FileExist2(fpath)
	if fok {
		bdata, err := os.ReadFile(fpath)
		gopp.ErrPrint(err, fpath)
		if err != nil {
			HttpRespJson(s3.w, 500, nil)
		} else {
			s3.w.Header().Set("content-length", fmt.Sprintf("%v", len(bdata)))
			HttpRespText(s3.w, 200, string(bdata), "")
		}
	} else {
		HttpRespJson(s3.w, 404, nil)
	}
}

func (s3 *s3store) ospath() string {
	fpath := s3disk + "/" + s3.bucket + "/" + s3.file

	if s3.prefix != "" {
		fpath += "/" + s3.prefix
	}
	// log.Println(s3.listtype, s3.prefix, s3.file, fpath)

	return fpath
}
func (s3 *s3store) basedir() string {
	return filepath.Dir(s3.ospath())
}
func (s3 *s3store) isdir() bool {
	if s3.listtype != "" {
		return true
	}
	return false
}
func (s3 *s3store) emkdir(dir string) error {
	if gopp.FileExist2(dir) {
		return nil
	}
	err := os.MkdirAll(dir, 0755)
	gopp.ErrPrint(err, dir)
	return err
}

func (s3 *s3store) doput() {

	fdir := s3.basedir()
	err := s3.emkdir(fdir)
	gopp.ErrPrint(err, fdir)

	fpath := s3.ospath()
	bdata, err := io.ReadAll(s3.r.Body)
	gopp.ErrPrint(err, fpath, s3.r.URL)
	s3.cclen = len(bdata)
	s3.body = bdata

	err = gopp.SafeWriteFile(fpath, bdata, 0644)
	gopp.ErrPrint(err, fpath, len(bdata), gopp.SubStr(string(bdata), 64))

	if err == nil {
		/*
			HTTP/1.1 200
			x-amz-expiration: Expiration
			ETag: ETag
			x-amz-checksum-crc32: ChecksumCRC32
			x-amz-checksum-crc32c: ChecksumCRC32C
			x-amz-checksum-sha1: ChecksumSHA1
			x-amz-checksum-sha256: ChecksumSHA256
			x-amz-server-side-encryption: ServerSideEncryption
			x-amz-version-id: VersionId
			x-amz-server-side-encryption-customer-algorithm: SSECustomerAlgorithm
			x-amz-server-side-encryption-customer-key-MD5: SSECustomerKeyMD5
			x-amz-server-side-encryption-aws-kms-key-id: SSEKMSKeyId
			x-amz-server-side-encryption-context: SSEKMSEncryptionContext
			x-amz-server-side-encryption-bucket-key-enabled: BucketKeyEnabled
			x-amz-request-charged: RequestCharged
		*/

		var restr = `
		x-amz-expiration: %v
		ETag: %v
		x-amz-checksum-crc32: 
		x-amz-checksum-crc32c: 
		x-amz-checksum-sha1: 
		x-amz-checksum-sha256: 
		x-amz-server-side-encryption: 
		x-amz-version-id: 0
		x-amz-server-side-encryption-customer-algorithm:
		x-amz-server-side-encryption-customer-key-MD5:
		x-amz-server-side-encryption-aws-kms-key-id:
		x-amz-server-side-encryption-context:
		x-amz-server-side-encryption-bucket-key-enabled: false
		x-amz-request-charged: RequestCharged`
		restr = fmt.Sprintf(restr, "", "")
		_ = restr

		s3.w.Header().Set("x-amz-version-id", "0")
		s3.w.Header().Set("x-amz-request-charged", "RequestCharged")
		HttpRespJson(s3.w, 200, map[string]any{})
		return
	}
	HttpRespJson(s3.w, 500, map[string]any{})

}

func (s3 *s3store) dopost() {
	HttpRespJson(s3.w, 500, map[string]any{})
}

func (s3 *s3store) dodelete() {
	var err error
	fpath := s3.ospath()
	if s3.isdir() {
		err = os.Remove(fpath)
	} else {
		err = os.Remove(fpath)
	}
	gopp.ErrPrint(err, fpath)
	if err == nil {
		s3.w.Header().Set("x-amz-request-charged", "RequestCharged")
		HttpRespJson(s3.w, 200, map[string]any{})
		return
	}
	if err == os.ErrNotExist || gopp.ErrHave(err, "no such file or directory") {
		s3.w.Header().Set("x-amz-request-charged", "RequestCharged")
		HttpRespJson(s3.w, 204, map[string]any{})
		return
	}
	HttpRespJson(s3.w, 500, map[string]any{})
}

func (s3 *s3store) dohead() {
	// fmt.Fprintf(s3.w, "{}")
	HttpRespJson(s3.w, http.StatusOK, map[string]any{})
}
