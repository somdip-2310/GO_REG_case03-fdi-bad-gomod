package backend

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"

	"github.com/beevik/etree"

	ftimes "github.com/djherbis/times"
)

// 哪些平台支持webdav呢，有网关卡请求方法
// vercel, 支持， propfind 200, copy 200, delete 200
// onrender, propfind 405, copy 405, delete 200
// netlify, propfind 200/405, copy 200/405, mkcol 200, delete 200
// cloudflare, 支持，

var davurlpfx = "/api/dav" // todo, 不同平台的值不同
func initdavurlpfx() {
	// todo
	node := envcfg.Mynode
	switch node {
	case envcfg.FediNodeLocal:
	case envcfg.FediNodeOnrender:
	case envcfg.FediNodeVercel:
	case envcfg.FediNodeNetlify:
	case envcfg.FediNodeCloudflare:
	case envcfg.FediNodeWebappio:
	default:
	}

}
func init() { initdavurlpfx() }

// todo
// 所有方法全部转换成PUT/POST/GET
// GET,PUT不变，
// MKCOL => POST
// PROPFIND => POST
// COPY => POST
// DELETE => POST
// OPTIONS => POST
// HEAD => POST
// 不使用webdav特定的propfind,copy,delete方法
// sofuck
func WebdavProxyHandler(w http.ResponseWriter, r *http.Request) {

}

////////////

func getdavinst() WebDav {
	if false {
		var davo = &DiskDavStore{fsroot: davfsroot}

		return davo
	} else {
		var davo = newFakes3DavStore()

		return davo
	}
}

// /api/v1?dav=1&path=
// already r.Form.Parse()
func WebdavHandler(w http.ResponseWriter, r *http.Request) {

	var reqmth = r.Method
	defer r.Body.Close()

	var davctx = parsedavcontext(w, r) // &davcontext{w: w}
	// log.Println(davctx)
	davo := getdavinst()
	davo.SetCtx(davctx)

	// todo Newreq GET /api/dav/qTox1.7.3.dmg map[Authorization:[Basic ZnVzZXI6ZnBhc3M=] Connection:[Keep-Alive] Range:[bytes=19435138-29152706] User-Agent:[Cyberduck/8.8.2.41344 (Mac OS X/11.5.1) (x86_64)]]
	// get 要支持range
	if reqmth == http.MethodGet {
		err := davo.Get()
		gopp.ErrPrint(err, davctx.frpath)
		if err == nil {
		} else if err == os.ErrNotExist {
			// w.WriteHeader(204)
			w.WriteHeader(404)
		} else {
			log.Println("wtf", davctx.frpath, err)
			w.WriteHeader(500)
		}
	} else if reqmth == "PROPFIND" {
		err := davo.Propfind()
		gopp.ErrPrint(err, davctx.frpath)
		if err == nil {
			// w.Write(bcc)
		} else if err == os.ErrNotExist {
			// w.WriteHeader(204)
			w.WriteHeader(404)
		} else {
			log.Println("wtf", davctx.frpath, err)
			w.WriteHeader(500)
		}
	} else if reqmth == http.MethodPut {
		// w.WriteHeader(500)
		bcc, err := io.ReadAll(r.Body)
		gopp.ErrPrint(err, davctx.frpath)
		err = davo.Put(bcc)
		gopp.ErrPrint(err, davctx.frpath)
		if err != nil {
			w.WriteHeader(500)
		}
	} else if reqmth == http.MethodDelete {
		err := davo.Del()
		gopp.ErrPrint(err, r.URL.String())
		if err != nil {
			w.WriteHeader(500)
		}
	} else if reqmth == "MKCOL" {
		// log.Println("hereee?????")
		err := davo.Mkcol()
		gopp.ErrPrint(err)
		if err != nil {
			HttpRespText(w, 500, err.Error(), gopp.HttpCTText)
			// w.WriteHeader(500)
		} else {
			HttpRespText(w, 201, r.URL.String(), gopp.HttpCTText)
		}
	} else if reqmth == "HEAD" {
		data, err := davo.Head()
		gopp.ErrPrint(err, davctx.frpath)
		w.Header().Set("content-type", fedcom.HttpContentTypeXml)
		w.Header().Set("content-length", gopp.ToStr(len(data)))
		log.Println(w.Header())
		w.WriteHeader(207) // 200?
		// w.Write([]byte(data))
		// log.Println(len(data), data)
		// w.WriteHeader(500)
	} else if reqmth == "COPY" {
		// Newreq COPY /api/dav/qTox1.7.3.dmg Destination:[http://localhost/api/dav/qTox1.7.3%20%282024.5.7%2C%2020.02%29.dmg] Overwrite:[F]
		err := davo.Copy()
		gopp.ErrPrint(err)
		if err != nil {
			HttpRespText(w, 500, err.Error(), "")
		} else {
			HttpRespText(w, 200, "", "")
		}
	} else {
		log.Println("wtf", reqmth, r.URL.String())
		w.WriteHeader(500)
	}

	// log.Println(w.Header())

	if false {
		var logstr = fmt.Sprintf("hhhhhh %s %s", reqmth, r.URL.String())
		w.Write([]byte(logstr))
	}
}

// //// davutils
func xmlwalksetns(xmle *etree.Element, xmlns string) {
	xmle.Space = xmlns
	for _, e := range xmle.ChildElements() {
		xmlwalksetns(e, xmlns)
	}
}

// /////////
type DavFileInfo struct {
	FI  fs.FileInfo
	FTS ftimes.Timespec

	name  string
	size  int64
	isdir bool
	ctime time.Time
	mtime time.Time
	mode  fs.FileMode

	// some extras
	etag string
}

var _ fs.FileInfo = (*DavFileInfo)(nil)
var _ ftimes.Timespec = (*DavFileInfo)(nil)

func (me *DavFileInfo) Name() string       { return me.name }
func (me *DavFileInfo) ModTime() time.Time { return me.mtime }
func (me *DavFileInfo) IsDir() bool        { return me.isdir }
func (me *DavFileInfo) Mode() fs.FileMode  { return me.mode }
func (me *DavFileInfo) Size() int64        { return me.size }
func (me *DavFileInfo) Sys() any           { return nil }

// //
// func (me *DavFileInfo) ModTime() time.Time
func (me *DavFileInfo) AccessTime() time.Time { return time.Now() }
func (me *DavFileInfo) ChangeTime() time.Time { return me.mtime }
func (me *DavFileInfo) BirthTime() time.Time  { return me.ctime }
func (me *DavFileInfo) HasChangeTime() bool   { return me.mtime != gopp.ZeroTime }
func (me *DavFileInfo) HasBirthTime() bool    { return me.ctime != gopp.ZeroTime }

/////

/// 下载文件时会先propfind
/// 2024/05/07 20:05:20 webdav.go:152: fdopendir /tmp/davtst/qTox1.7.3.dmg: not a directory /tmp/davtst/qTox1.7.3.dmg

func pfgetinfoimpl(davo WebDav) ([]*DavFileInfo, error) {
	ctx := davo.GetCtx()
	me := davo

	var err error
	var davfis []*DavFileInfo
	var davfi *DavFileInfo
	switch ctx.pfdepth {
	case "1":
		davfis, err = me.list()
	case "0":
		davfi, err = me.stat()
		davfis = append(davfis, davfi)
	default:
		err = fmt.Errorf("invalid dav depth %v: %v", ctx.frpath, ctx.pfdepth)
	}
	gopp.ErrPrint(err, ctx.frpath)
	if err != nil {
		return nil, err
	}

	return davfis, nil
}

func gendavrespxml(ctx *davcontext, davfis []*DavFileInfo) *etree.Element {
	var xmles []*etree.Element
	for _, dfi := range davfis {
		fsfile := ctx.frpath
		f := fsfile + "/" + dfi.FI.Name()
		fi := dfi.FI
		fts := dfi.FTS
		e := davoneresource(ctx, f, fi.IsDir(), fi.Size(), fts.BirthTime(), fts.ModTime())
		xmles = append(xmles, e)
	}

	// log.Println(fsfile, ctx.xmlns, props)
	var mse = etree.NewElement("multistatus")
	nsattrkey := gopp.IfElseStr(ctx.xmlns == "", "xmlns", "xmlns:"+ctx.xmlns)
	mse.Attr = append(mse.Attr, etree.Attr{Key: nsattrkey, Value: "DAV:"})
	for _, xmle := range xmles {
		mse.AddChild(xmle)
	}
	// log.Println(fsfile, ctx.xmlns, props)
	// format

	return mse
}

// 通用版本
func davoneresource(ctx *davcontext, fsfile string, isdir bool, fsize int64, fctime, fmtime time.Time) *etree.Element {
	// log.Println(fsfile)
	fbname := filepath.Base(fsfile)
	fbname = url.PathEscape(fbname)
	//fbname = ctx.fbname
	// log.Println(filepath.Dir(ctx.frpath), ctx.frpath, fsfile)

	hrefx := fmt.Sprintf("%s://%s%s%s", ctx.scheme, ctx.host, davurlpfx, ctx.frpath)
	hrefx += gopp.IfElseStr(strings.HasSuffix(hrefx, "/"), "", "/")
	hrefx += fbname

	fmtdstrx := fedcom.TimeDav(fmtime) // time.Now().String()
	fctimestr := fedcom.TimeDav(fctime)
	restypelem := etree.NewElement(gopp.IfElseStr(isdir, "collection", "document"))

	mmtype := mime.TypeByExtension(filepath.Ext(fsfile))
	mmtype = strings.Split(mmtype, ";")[0]

	var respelem = etree.NewElement("response")
	respelem.CreateElement("href").SetText(hrefx)
	var propstatelem = respelem.CreateElement("propstat")
	var propselems = propstatelem.CreateElement("prop")

	var props = ctx.props
	for _, name := range props {
		var propelem = etree.NewElement(fmt.Sprintf("%s", name))
		switch name {
		case "resourcetype":
			propelem.AddChild(restypelem)
		case "creationdate":
			propelem.SetText(fctimestr)
		case "getlastmodified", "lastmodified", "lastmodified_server":
			propelem.SetText(fmtdstrx)
		case "s:lastmodified":
			propelem.SetText(fmtdstrx)
		case "displayname":
			propelem.SetText(fbname)
		case "getcontenttype":
			propelem.SetText(mmtype)
		case "getcontentlength":
			propelem.SetText(gopp.ToStr(fsize))
		case "lockdiscovery":
			propelem.SetText("vvv123")
		case "supportedlock":
			propelem.SetText("false")
		case "getetag": // etag表示文件是否有修改。在macos里显示为checksum???
			etag := gopp.Md5Str(fmtdstrx + gopp.ToStr(fsize))
			propelem.SetText(etag)

		case "uota-available-bytes":
			propelem.SetText(gopp.ToStr(500 * gopp.MB))
		case "uota-used-bytes":
			propelem.SetText(gopp.ToStr(50 * gopp.MB))
		default:
			log.Println("norecgo", name, fsfile)
		}

		propselems.AddChild(propelem)
	}

	respelem.CreateElement("status").SetText("HTTP/1.1 200 OK")
	tdoc := etree.NewDocument()
	tdoc.SetRoot(respelem)
	tdoc.Indent(2)

	if false {
		log.Println("xmlgenseg", gopp.Retn(tdoc.WriteToString()))
	}

	return respelem
}

///////////

type davcontext struct {
	w      http.ResponseWriter
	r      *http.Request
	scheme string
	host   string

	xmlns   string // xmlns:d:DAV:, xmlns:D:DAV:
	pfdepth string
	isdir   bool
	frpath  string // 不带davurlpfx的部分
	fbname  string
	props   []string

	desturl    string // for COPY, fullurl with scheme, host
	destfrpath string // for COPY,  与 frpath 说明一致
	overwrite  string // F, from header, for COPY

	reqdata []byte

	range_bpos int64
	range_epos int64
	range_len  int64

	/////
	resdoc  *etree.Document
	resroot *etree.Element
}

func parsedavcontext(w http.ResponseWriter, r *http.Request) *davcontext {
	ctx := &davcontext{w: w, r: r}
	ctx.scheme = gopp.IfElseStr(r.URL.Scheme == "", "http", r.URL.Scheme) // why empty
	ctx.host = r.Host
	ctx.pfdepth = r.Header.Get("depth") // 0,1,""
	ctx.pfdepth = gopp.IfElseStr(ctx.pfdepth == "", "0", ctx.pfdepth)
	// needle := fmt.Sprintf("%s%s", ctx.host, davurlpfx)

	{ // parse path
		fields := strings.Split(r.URL.String(), davurlpfx)
		// log.Println(len(fields), fields, r.URL.String(), davurlpfx)
		var fspath = fields[1]
		fspath, err := url.PathUnescape(fspath)
		gopp.ErrPrint(err, r.URL.String())
		ctx.frpath = fspath

		ctx.fbname = filepath.Base(fspath)
		// log.Println(ctx.frpath, ctx.fbname)
	}

	// parser props, xmlns, common for all webdav
	if r.Method == "PROPFIND" {
		// http://www.webdav.org/specs/rfc4331.html#quota-available-bytes
		bcc, err := io.ReadAll(r.Body)
		gopp.ErrPrint(err, ctx.frpath)
		var scc = string(bcc)
		// log.Println(string(bcc)) // quota-available-bytes, quota-used-bytes
		gopp.ZeroPrint(len(bcc), "why cclen0", r.Header)
		// what's mean propfind without body

		// var props = map[string]string{}
		var props = []string{"getcontentlength", "resourcetype", "getcontenttype", "displayname", "getlastmodified"} // defaults

		if len(bcc) != 0 {
			xmlr := etree.NewDocument()
			err = xmlr.ReadFromString(scc)
			gopp.ErrPrint(err)
			root := xmlr.Root()
			// log.Println(root, root.Tag, root.Space)
			ctx.xmlns = gopp.IfElseStr(root.Space == "", "", root.Space)

			// log.Println(string(bcc)) // <propfind xmlns="DAV:"><allprop/></propfind>
			allprop := root.FindElement("allprop")
			lstprop := root.FindElement("prop")
			if allprop != nil && lstprop == nil {
			} else {
				elems := lstprop.ChildElements()
				// log.Println(elems)
				for _, elem := range elems {
					// log.Println(elem.Index(), elem.Tag, elem.Space, elem.Text())
					if !slices.Contains(props, elem.Tag) {
						props = append(props, elem.Tag)
					}
				}
			}
		} else {
		}
		// ctx.xmlns = gopp.IfElseStr(ctx.xmlns == "", "d", ctx.xmlns) // test
		ctx.props = props
	}

	{ // parse range
		getrange := r.Header.Get("range")
		if getrange != "" {
			fromto := getrange[strings.Index(getrange, "=")+1:]
			ctx.range_bpos = gopp.MustInt64(strings.Split(fromto, "-")[0])
			ctx.range_epos = gopp.MustInt64(strings.Split(fromto, "-")[1])
			ctx.range_len = ctx.range_epos - ctx.range_bpos + 1
			log.Println(ctx.range_bpos, "=>", ctx.range_epos, ctx.range_len)
		}
	}

	// COPY, parse dest
	if r.Method == "COPY" {
		desturl := r.Header.Get("Destination") // full http url
		sestr := fmt.Sprintf("%s%s", r.Host, davurlpfx)
		pos := strings.Index(desturl, sestr)
		gopp.TruePrint(pos == -1, pos, desturl, sestr)
		destfrpath := desturl[pos+len(sestr):]
		destfrpath2, err := url.PathUnescape(destfrpath)
		gopp.ErrPrint(err, destfrpath)
		ctx.desturl = desturl
		ctx.destfrpath = destfrpath2
	}

	ctx.resdoc = etree.NewDocument()
	// e := etree.NewElement("rooot")
	// ctx.resdoc.SetRoot(e)
	return ctx
}

func (me *davcontext) selfhref() string {
	ctx := me
	hrefx := fmt.Sprintf("%s://%s%s%s", ctx.scheme, ctx.host, davurlpfx, ctx.frpath)
	return hrefx
}
func (me *davcontext) childhref(fbname string) string {
	ctx := me
	hrefx := fmt.Sprintf("%s://%s%s%s", ctx.scheme, ctx.host, davurlpfx, ctx.frpath)
	hrefx += gopp.IfElseStr(strings.HasSuffix(hrefx, "/"), "", "/")
	hrefx += fbname
	return hrefx
}

// ///////////
type WebDav interface {
	Propfind() error
	Get() error
	Put(bcc []byte) error
	Del() error
	Mkcol() error
	Copy() error
	Head() (string, error)

	SetCtx(*davcontext)
	GetCtx() *davcontext

	stat() (*DavFileInfo, error)
	list() ([]*DavFileInfo, error)
}

// //////
var _ WebDav = (*Fakes3DavStore)(nil)

type Fakes3DavStore struct {
	ctx *davcontext

	s3req  *http.Request
	s3req2 *http.Request
	s3db   *s3httpdb

	urlpfx string

	bucket string
	prefix string
	// frpath string => ctx.frpath
}

func newFakes3DavStore() *Fakes3DavStore {
	davo := &Fakes3DavStore{urlpfx: "/s3api/"}
	davo.bucket = s3storedftbkt
	return davo
}

func (me *Fakes3DavStore) SetCtx(ctx *davcontext) {
	me.ctx = ctx
	me.makes3request()
}
func (me *Fakes3DavStore) GetCtx() *davcontext {
	return me.ctx
}
func (me *Fakes3DavStore) isdir() bool {
	return me.ctx.pfdepth == "1"
}

func debughtreq(req *http.Request) {
	log.Println(req.Method, req.URL.Scheme, req.Host, req.URL.String(), req.URL.Path)
}

type httpmemresponse struct {
	h    http.Header
	code int
	buf  bytes.Buffer
	dlen int64
}

var _ http.ResponseWriter = (*httpmemresponse)(nil)

func newhttpmemresponse() *httpmemresponse {
	w := &httpmemresponse{}
	w.h = http.Header{}
	return w
}
func (w *httpmemresponse) Header() http.Header {
	return w.h
}
func (w *httpmemresponse) Write(data []byte) (int, error) {
	w.dlen += int64(len(data))
	return w.buf.Write(data)
}
func (w *httpmemresponse) WriteHeader(code int) {
	w.code = gopp.IfElseInt(code == 0, 200, code)
	return
}

func (me *Fakes3DavStore) makes3request() *http.Request {
	ctx := me.ctx
	r := ctx.r
	req := &http.Request{}
	req.Header = http.Header{}
	req.Host = r.Host
	for k, _ := range r.Header {
		// log.Println(k, v)
		req.Header.Set(k, r.Header.Get(k))
	}

	switch r.Method {
	case "PROPFIND":
		if ctx.pfdepth == "1" {
			// list
			req.Method = http.MethodGet
			var hturl = fmt.Sprintf("http://localhost%s%s?delimiter=/&prefix=%s&list-type=2&x-id=listObjects", me.urlpfx, me.bucket, ctx.frpath)
			uo, err := url.Parse(hturl)
			gopp.ErrPrint(err, hturl)
			req.URL = uo
		} else {
			// file or dir
		}
	case "GET":
		req.Method = http.MethodGet
		var hturl = fmt.Sprintf("http://localhost%s%s%s?delimiter=/&prefix=%s&x-id=getObject", me.urlpfx, me.bucket, ctx.frpath, ctx.frpath)
		uo, err := url.Parse(hturl)
		gopp.ErrPrint(err, hturl)
		req.URL = uo

	case "PUT":
		req.Method = r.Method
		var hturl = fmt.Sprintf("http://localhost%s%s%s?delimiter=/&prefix=%s&x-id=putObject", me.urlpfx, me.bucket, ctx.frpath, ctx.frpath)
		uo, err := url.Parse(hturl)
		gopp.ErrPrint(err, hturl)
		req.URL = uo
		req.Body = r.Body

		if false {
			bcc, err := io.ReadAll(req.Body)
			gopp.ErrPrint(err)
			log.Println(string(bcc))
		}

	case "COPY":
		req.Method = http.MethodGet
		var hturl = fmt.Sprintf("http://localhost%s%s%s?delimiter=/&prefix=%s&x-id=getObject", me.urlpfx, me.bucket, ctx.frpath, ctx.frpath)
		uo, err := url.Parse(hturl)
		gopp.ErrPrint(err, hturl)
		req.URL = uo

		{
			var req = &http.Request{}
			req.Host = r.Host

			req.Method = http.MethodPut
			var hturl = fmt.Sprintf("http://localhost%s%s%s?delimiter=/&prefix=%s&x-id=putObject", me.urlpfx, me.bucket, ctx.destfrpath, ctx.destfrpath)
			uo, err := url.Parse(hturl)
			gopp.ErrPrint(err, hturl)
			req.URL = uo
			req.Body = r.Body
			me.s3req2 = req
		}

	case "DELETE":
		req.Method = r.Method
		var hturl = fmt.Sprintf("http://localhost%s%s%s?delimiter=/&prefix=%s&x-id=deleteObject", me.urlpfx, me.bucket, ctx.frpath, ctx.frpath)
		uo, err := url.Parse(hturl)
		gopp.ErrPrint(err, hturl)
		req.URL = uo

	case "HEAD":
		req.Method = r.Method
		var hturl = fmt.Sprintf("http://localhost%s%s%s?delimiter=/&prefix=%s&x-id=deleteObject", me.urlpfx, me.bucket, ctx.frpath, ctx.frpath)
		uo, err := url.Parse(hturl)
		gopp.ErrPrint(err, hturl)
		req.URL = uo
	default:
	}

	// debughtreq(req)
	me.s3req = req

	return req
}

func (me *Fakes3DavStore) Propfind() error {
	ctx := me.ctx

	w := newhttpmemresponse()
	sto := &s3store{s3storefields{w: w, r: me.s3req}}
	sto.run()
	log.Println(w.code, w.buf.Len(), w.Header())

	var davfis []*DavFileInfo

	tdoc := etree.NewDocument()
	err := tdoc.ReadFromBytes(w.buf.Bytes())
	gopp.ErrPrint(err)
	re := tdoc.Root()
	for _, ce := range re.ChildElements() {
		log.Println(ce.GetPath())
		davfi := &DavFileInfo{}
		davfi.FI = davfi
		davfi.FTS = davfi

		if ce.Tag == "Contents" {
			for _, pe := range ce.ChildElements() {
				log.Println(pe.GetPath())
				switch pe.Tag {
				case "ETag":
					davfi.etag = pe.Text()
				case "Key":
					davfi.name = pe.Text()
				case "LastModified":
					mtime, err := time.Parse(fedcom.Rfc3339DateFmtStr, pe.Text())
					gopp.ErrPrint(err, pe.Text())
					davfi.mtime = mtime
					davfi.ctime = mtime
				case "Size":
					davfi.size = gopp.MustInt64(pe.Text())
				}
			}
			davfis = append(davfis, davfi)
			log.Printf("%+v\n", davfi)
		}
	}
	log.Println(davfis)

	xmle := gendavrespxml(ctx, davfis)
	data, err := etree.NewDocumentWithRoot(xmle).WriteToString()
	gopp.ErrPrint(err)
	log.Println(data)

	ctx.w.Write([]byte(data))

	return nil
}

func (me *Fakes3DavStore) stat() (*DavFileInfo, error) {

	return nil, nil
}
func (me *Fakes3DavStore) list() ([]*DavFileInfo, error) {
	return nil, nil
}

func (me *Fakes3DavStore) Get() error {
	ctx := me.ctx

	w := newhttpmemresponse()
	sto := &s3store{s3storefields{w: w, r: me.s3req}}
	sto.run()
	log.Println(w.code, w.buf.Len(), w.Header())
	if w.code == 0 || w.code == 200 {
		// ok
		wn, err := io.Copy(ctx.w, &w.buf)
		gopp.FalsePrint(wn == int64(w.dlen), w.buf.Len())
		gopp.ErrPrint(err, me.s3req, wn)
		//
	} else {
		ctx.w.WriteHeader(w.code)
	}
	return nil
}

func (me *Fakes3DavStore) Put(data []byte) error {
	ctx := me.ctx

	// todo put no copy
	me.s3req.Body = io.NopCloser(bytes.NewBuffer(data))
	w := newhttpmemresponse()
	sto := &s3store{s3storefields{w: w, r: me.s3req}}
	sto.run()
	log.Println(w.code, w.buf.Len(), w.Header())
	if w.code == 0 || w.code == 200 {
		// ok
		wn, err := io.Copy(ctx.w, &w.buf)
		gopp.FalsePrint(wn == int64(w.dlen), w.buf.Len())
		gopp.ErrPrint(err, me.s3req, wn)
		//
	} else {
		ctx.w.WriteHeader(w.code)
	}
	return nil
}

func (me *Fakes3DavStore) Del() error {
	ctx := me.ctx

	w := newhttpmemresponse()
	sto := &s3store{s3storefields{w: w, r: me.s3req}}
	sto.run()
	log.Println(w.code, w.buf.Len(), w.Header())
	if w.code == 0 || w.code == 200 {
		// ok
		wn, err := io.Copy(ctx.w, &w.buf)
		gopp.FalsePrint(wn == int64(w.dlen), w.buf.Len())
		gopp.ErrPrint(err, me.s3req, wn)
		//
	} else {
		ctx.w.WriteHeader(w.code)
	}
	return nil
}

func (me *Fakes3DavStore) Mkcol() error {
	// ctx := me.ctx
	return nil
}

// file ok
// dir wip
func (me *Fakes3DavStore) Copy() error {
	ctx := me.ctx
	log.Printf("COPY %v => %s\n", ctx.frpath, ctx.destfrpath)

	var err error
	w := newhttpmemresponse()
	sto := &s3store{s3storefields{w: w, r: me.s3req}}
	sto.run()
	log.Println(w.code, w.buf.Len(), w.Header())
	if w.code == 0 || w.code == 200 {
	} else {
		err = Httpcodetoerr(w.code)
	}

	if err == nil {
		me.s3req2.Body = io.NopCloser(&w.buf)
		w := newhttpmemresponse()
		sto := &s3store{s3storefields{w: w, r: me.s3req2}}
		sto.run()
		log.Println(w.code, w.buf.Len(), w.Header())
		if w.code == 0 || w.code == 200 {
		} else {
			err = Httpcodetoerr(w.code)
		}
	}
	return err
}

func Httpcodetoerr(code int) error {
	err := fmt.Errorf("%v %v", code, http.StatusText(code))
	return err
}

func (me *Fakes3DavStore) Head() (string, error) {
	// ctx := me.ctx

	w := newhttpmemresponse()
	sto := &s3store{s3storefields{w: w, r: me.s3req}}
	sto.run()
	var err error
	log.Println(w.code, w.buf.Len(), w.Header())
	// copy header?
	if w.code == 0 || w.code == 200 {
		// ok
		// wn, err := io.Copy(ctx.w, &w.buf)
		// gopp.FalsePrint(wn == int64(w.dlen), w.buf.Len())
		// gopp.ErrPrint(err, me.s3req, wn)
		//
	} else {
		err = fmt.Errorf("%v %v", w.code, http.StatusText(w.code))
		// ctx.w.WriteHeader(w.code)
	}

	return "", err
}

// //////
// var _ WebDav = (*MysqlDavStore)(nil)

// type MysqlDavStore struct {
// }

// func (me *MysqlDavStore) Propfind() error {

// 	return nil
// }

// func (me *MysqlDavStore) Get(fsfile string) error {

// 	return nil
// }

// func (me *MysqlDavStore) Put() error {

// 	return nil
// }

// func (me *MysqlDavStore) Del() error {

// 	return nil
// }

// ///////////
// var _ WebDav = (*SqliteDavStore)(nil)

// type SqliteDavStore struct {
// }

// func (me *SqliteDavStore) Propfind() error {

// 	return nil
// }

// func (me *SqliteDavStore) Get(fsfile string) error {

// 	return nil
// }

// func (me *SqliteDavStore) Put() error {

// 	return nil
// }

// func (me *SqliteDavStore) Del() error {

// 	return nil
// }

// /////
var davfsroot = "/tmp/davtst"
var _ WebDav = (*DiskDavStore)(nil)

type DiskDavStore struct {
	fsroot string
	ctx    *davcontext
}

func (me *DiskDavStore) SetCtx(ctx *davcontext) {
	me.ctx = ctx
}
func (me *DiskDavStore) GetCtx() *davcontext {
	return me.ctx
}

func (me *DiskDavStore) getfsfile() string {
	var fspath = me.ctx.frpath
	var fsfile = davfsroot + fspath
	return fsfile
}

func (me *DiskDavStore) Propfind() error {
	ctx := me.ctx
	w := ctx.w
	// fsfile := me.getfsfile()

	var props = ctx.props
	// ctx.xmlns = gopp.IfElseStr(ctx.xmlns == "", "d", ctx.xmlns) // test

	log.Println("props", props, ctx.xmlns)
	davfis, err := pfgetinfoimpl(me)
	gopp.ErrPrint(err, ctx.frpath)
	if err != nil {
		if err == os.ErrNotExist {
			HttpRespText(w, 404, err.Error(), gopp.HttpCTText)
			// w.WriteHeader(404)
		} else {
			HttpRespText(w, 500, err.Error(), gopp.HttpCTText)
			// w.WriteHeader(500)
		}
		return err
	}

	gopp.ErrPrint(err, ctx.frpath)
	xmle := gendavrespxml(ctx, davfis)
	// xmle, err := davpropfindrespfs(ctx, fsfile)
	// gopp.ErrPrint(err)
	//  else {
	{
		// w.WriteHeader(500)
		var tdoc = etree.NewDocument()
		tdoc.SetRoot(xmle)
		tdoc.Indent(2)
		data, err := tdoc.WriteToString()
		gopp.ErrPrint(err)
		// data = strings.ReplaceAll(data, davnspfx, ctx.xmlns)
		// log.Println(data)
		HttpRespText(w, 207, data, fedcom.HttpContentTypeXml)

		// log.Println(w.Header())
	}
	return nil
}

func (me *DiskDavStore) stat() (*DavFileInfo, error) {
	// ctx := me.ctx
	fsfile := me.getfsfile()
	log.Println(fsfile)

	fi, err := os.Stat(fsfile)
	gopp.ErrPrint(err, fsfile)
	if err != nil {
		return nil, err
	}
	fts := ftimes.Get(fi)

	davfi := &DavFileInfo{FI: fi, FTS: fts}
	return davfi, nil
}
func (me *DiskDavStore) list() ([]*DavFileInfo, error) {
	// ctx := me.ctx
	fsfile := me.getfsfile()
	log.Println(fsfile)

	ets, err := os.ReadDir(fsfile)
	gopp.ErrPrint(err, fsfile)
	if err != nil {
		return nil, err
	}

	var davfis []*DavFileInfo
	for _, et := range ets {
		fi, err := et.Info()
		gopp.ErrPrint(err, fsfile, et.Name())
		if err != nil {
			continue
		}
		fts := ftimes.Get(fi)

		davfi := &DavFileInfo{FI: fi, FTS: fts}
		davfis = append(davfis, davfi)
	}

	return davfis, nil
}

// get file
// get dir ?????
func (me *DiskDavStore) Get() error {
	fsfile := me.getfsfile()
	exist := gopp.FileExist2(fsfile)
	if !exist {
		// w.WriteHeader(404)
		return os.ErrNotExist
	}

	// check file or dir
	fts, err := os.Stat(fsfile)
	gopp.ErrPrint(err, fsfile)
	if fts.IsDir() {
		return me.GetDir()
	} else {
		err = me.GetFile()
		gopp.ErrPrint(err)
	}

	return err
}

// just like propfind, response xml
func (me *DiskDavStore) GetDir() error {
	fsfile := me.getfsfile()

	davfis, err := me.list()
	gopp.ErrPrint(err, fsfile)

	xmle := gendavrespxml(me.ctx, davfis)

	tdoc := etree.NewDocumentWithRoot(xmle)
	data, err := tdoc.WriteToString()
	gopp.ErrPrint(err, fsfile)

	me.ctx.w.Header().Set("content-type", fedcom.HttpContentTypeXml)
	me.ctx.w.Header().Set("content-length", gopp.ToStr(len(data)))
	me.ctx.w.Write([]byte(data))

	return nil
}

func (me *DiskDavStore) GetFile() error {
	ctx := me.ctx
	fsfile := me.getfsfile()
	if !gopp.FileExist2(fsfile) {
		// w.WriteHeader(404)
		return os.ErrNotExist
	}

	fp, err := os.Open(fsfile)
	gopp.ErrPrint(err, fsfile)
	defer fp.Close()
	fst, err := fp.Stat()
	gopp.ErrPrint(err)
	log.Println(fst.IsDir(), fst.Size(), fsfile)
	fp.Seek(ctx.range_bpos, io.SeekStart)
	if ctx.range_epos <= 0 {
		ctx.range_epos = fst.Size() - 1
		ctx.range_len = ctx.range_epos - ctx.range_bpos + 1
	}
	ctx.w.Header().Set("content-length", gopp.ToStr(ctx.range_len))
	// ctx.w.Header().Set("range", fmt.Sprintf("bytes=%v-%v", ctx.range_bpos, ctx.range_epos))
	// 原来响应的range格式和请求不一样。。。
	// Content-Range: bytes 42-1233/1234
	ctx.w.Header().Set("content-range", fmt.Sprintf("bytes %v-%v/%v", ctx.range_bpos, ctx.range_epos, fst.Size()))
	// ctx.w.Header().Set("content-type", HttpContentTypeStream)
	log.Println(ctx.w.Header())

	n, err := io.CopyN(ctx.w, fp, ctx.range_len)
	gopp.ErrPrint(err, fsfile, ctx.range_len)
	if gopp.ErrHave(err, "write: broken pipe") {
		log.Println("client close???", fsfile)
	}
	if n != ctx.range_len {
		log.Println("wtttt copy n not match", n, ctx.range_len)
	}
	if err == nil {
		log.Println("pipe len", n, fsfile)
		return nil
	} else {
		return err
	}

}

func (me *DiskDavStore) Put(bcc []byte) error {
	fsfile := me.getfsfile()
	log.Println(fsfile, len(bcc))
	err := gopp.SafeWriteFile(fsfile, bcc, 0644)
	gopp.ErrPrint(err, fsfile, len(bcc), string(bcc), gopp.SubStr(string(bcc), 68))
	return err
}

func (me *DiskDavStore) Del() error {
	fsfile := me.fsroot + me.ctx.frpath
	err := os.Remove(fsfile)
	gopp.ErrPrint(err, fsfile)
	return err
}

func (me *DiskDavStore) Mkcol() error {
	ctx := me.ctx
	fsfile := me.fsroot + ctx.frpath
	err := os.MkdirAll(fsfile, 0755)
	gopp.ErrPrint(err, fsfile, ctx.frpath)
	return err
}

// file ok
// dir wip
func (me *DiskDavStore) Copy() error {
	ctx := me.ctx
	log.Printf("COPY %v => %s\n", ctx.frpath, ctx.destfrpath)

	sfile := me.fsroot + ctx.frpath
	dfile := me.fsroot + ctx.destfrpath
	log.Printf("COPY %v => %s\n", sfile, dfile)

	err := gopp.CopyFile(sfile, dfile)
	gopp.ErrPrint(err, sfile, dfile)

	return err
}

func (me *DiskDavStore) Head() (string, error) {
	ctx := me.ctx
	r := me.ctx.r
	fsfile := me.getfsfile()
	defer r.Body.Close()
	bcc, err := io.ReadAll(r.Body)
	gopp.ErrPrint(err, fsfile, len(bcc))
	// log.Println(string(bcc))
	// xmle, err := davpropfindrespfs(ctx, fsfile)
	// gopp.ErrPrint(err)
	davfis, err := pfgetinfoimpl(me)
	gopp.ErrPrint(err)
	xmle := gendavrespxml(ctx, davfis)
	_ = xmle
	var tdoc = etree.NewDocument()
	tdoc.Indent(2)
	tdoc.SetRoot(xmle)
	data, err := tdoc.WriteToString()
	return data, err
}

// ///////
// var _ WebDav = (*OnedriveDavStore)(nil)

// type OnedriveDavStore struct {
// }

// func (me *OnedriveDavStore) Propfind() error {

// 	return nil
// }

// func (me *OnedriveDavStore) Get(fsfile string) error {

// 	return nil
// }

// func (me *OnedriveDavStore) Put() error {

// 	return nil
// }

// func (me *OnedriveDavStore) Del() error {

// 	return nil
// }

////////////
