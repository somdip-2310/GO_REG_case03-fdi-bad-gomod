package fedcom

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc64"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math/rand"
	_ "net"
	"net/http"
	"net/url"
	"os"
	"path"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"time"
	_ "unsafe"
	"errors"
	"runtime/debug" // for commit hash/date, go 1.18

	"github.com/google/uuid"
	nixlsbdt "github.com/dekobon/distro-detect/linux"

	"github.com/kitech/gopp"
)

var Oldmp = runtime.GOMAXPROCS(0)
var Newmp = Oldmp

var ZeroTime time.Time

var (
	// 这可以导出包里的私有变量, fix 1.25+
	// go build -ldflags=-checklinkname=0
	// todo
	////go:linkname ErrTimeout net.errTimeout
	// ErrTimeout error
	ErrTimeout = errors.New("i/o timeout")
	////go:linkname CanceledError net.canceledError
	//	CanceledError error
	CanceledError = errors.New("operation was canceled")
)

const (
	KB = gopp.KB
	MB = gopp.MB
	GB = gopp.GB
	TB = gopp.TB
	PB = gopp.TB
)

// 这可以导出包里的私有函数
// https://github.com/alangpierce/go-forceexport

func TryImproveRunEnv() {
	if Oldmp < 3 {
		runtime.GOMAXPROCS(6)
		Newmp = runtime.GOMAXPROCS(0)
	}
}

func ForEver() {
	for {
		time.Sleep(1 * time.Second)
	}
}

func TimeRfc3389ms(t time.Time) string {
	return t.Format(Rfc3339DatemsFmtStr)
}
func TimeRfc7231(t time.Time) string {
	return t.Format(Rfc7231DateFmtStr)
}
func TimeDav(t time.Time) string {
	return t.Format(DateFmtDavStr)
}

// support bool, string, *int*, uintptr, unsafe.Pointer, float*
func Toint(vx any) int {
	var rv int
	switch v := vx.(type) {
	case bool:
		if v {
			rv = 1
		} else {
			rv = 0
		}

	default:
		log.Println("not support", reflect.TypeOf(vx), vx)
	}
	return rv
}

func jsonMarshalStr(v any) (string, error) {
	bdata, err := json.Marshal(v)
	return string(bdata), err
}

func IsBloatContent(s string) bool {
	strs := []string{
		"[no preview available]",
	}
	return slices.Contains(strs, s)
}

func PackArgs(args ...any) string {
	sb := strings.Builder{}
	for i, arg := range args {
		if i > 0 {
			sb.WriteString(" ")
		}
		sb.WriteString(fmt.Sprintf("%v", arg))
	}
	return sb.String()
}

func GetImageSize(filename string) (int, int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()

	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return 0, 0, err
	}

	return config.Width, config.Height, nil
}

func FileSize(filename string) (int64, error) {
	info, err := os.Stat(filename)
	if err != nil && os.IsNotExist(err) {
		return 0, err
	}
	return info.Size(), nil
}

func Md5File(file string) (string, error) {
	var md5h = md5.New()
	var fileo, err = os.Open(file)
	if err != nil {
		return "", err
	}
	defer fileo.Close()
	var buf = make([]byte, 8192)
	for {
		var n, err = fileo.Read(buf)
		if err != nil {
			break
		}
		md5h.Write(buf[:n])
	}
	res := md5h.Sum(nil)
	var dst = make([]byte, len(res)*2)
	hex.Encode(dst, res[:])
	return string(dst), nil
}

func Md5str(s string) string {
	var res = md5.Sum([]byte(s))
	var dst = make([]byte, len(res)*2)
	hex.Encode(dst, res[:])
	return string(dst)
}

// todo gopp.Crc64Str
var crc64htiso *crc64.Table // = crc64.MakeTable(crc64.ISO)
func getcrc64ht() *crc64.Table {
	if crc64htiso == nil {
		crc64htiso = crc64.MakeTable(crc64.ISO)
	}
	return crc64htiso
}
func Crc64Str(s string) uint64 {
	return crc64.Checksum([]byte(s), getcrc64ht())
}

func RandUuid() string {
	if true {
		id, err := uuid.NewRandom()
		gopp.ErrPrint(err) // cannot be error?
		if err == nil {
			return id.String()
		}
	}
	var v = rand.Float64()
	var s = fmt.Sprintf("x%v", v)
	var b = md5.Sum([]byte(s))
	return string(b[:])
}
func RandUuidShort() string {

	uuid.NewString()
	id, err := uuid.NewRandom()
	gopp.ErrPrint(err) // cannot be error?
	if err == nil {
		return strings.ReplaceAll(id.String(), "-", "")
	}

	return "wtfuuid"
}

func GetCallerInfo(skip int) (info string) {

	pc, file, lineNo, ok := runtime.Caller(skip)
	if !ok {
		info = "runtime.Caller() failed"
		return
	}
	funcName := runtime.FuncForPC(pc).Name()
	if strings.Count(funcName, "/") > 2 {
		pos := strings.LastIndex(funcName, "/")
		pos = strings.LastIndex(funcName[:pos], "/")
		funcName = funcName[pos+1:]
	}
	fileName := path.Base(file) // The Base function returns the last element of the path
	// FuncName,FileLine
	return fmt.Sprintf("%s, %s:%d ", funcName, fileName, lineNo)
}

func SubstrNospace(s string, n int) string {
	res := gopp.SubStr(s, n)
	res = strings.ReplaceAll(res, "\n", " ")
	res = strings.ReplaceAll(res, "\r", " ")
	return res
}

// todo not done
// todo 这个函数不安全，有可能 out of index panic
func SubstrUTF(s string, slen int) string {
	if slen == 0 {
		return ""
	} else if slen > 0 {
		by := []byte(s)

		if int(by[slen-1]) >= 224 {
			slen += 2
		} else if int(by[slen-1]) >= 192 && int(by[slen-1]) < 224 {
			slen += 1
		}

		return s[0:slen]
	} else {
		slen = len(s) + slen
		ns := SubstrUTF(s, slen)
		log.Println(len(ns), ns)
		slen = len(s) - len(ns)

		return s[slen:]
	}
}

func SubstrGoldlenNospace(s string) string {
	var n = gopp.IfElseInt(rand.Int()%2 == 1, 64, 52)
	res := gopp.SubStr(s, n)
	res = strings.ReplaceAll(res, "\n", " ")
	res = strings.ReplaceAll(res, "\r", " ")
	return res
}

const (
	PDOPRM_INT  = 1
	PDOPRM_STR  = 2
	PDOPRM_BOOL = 5
)

// type  map[string]interface{}, or panic
func GetPdoBindtys(bindsx any) map[string]int {
	var binds = bindsx.(map[string]any)
	var bindtys = map[string]int{}
	for name, value := range binds {
		refty := reflect.TypeOf(value)
		switch refty.Kind() {
		case reflect.String:
			bindtys[name] = PDOPRM_STR
		case reflect.Float32, reflect.Float64:
			// https://www.php.net/manual/en/pdo.constants.php#129168
			bindtys[name] = PDOPRM_STR
			// bindtys[name] = PDOPRM_FLOAT // not exist
		case reflect.Int, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			bindtys[name] = PDOPRM_INT
		case reflect.Bool:
			bindtys[name] = PDOPRM_BOOL
		default:
			log.Println("not support", name, refty)
		}
	}
	return bindtys
}

func SendCommHttpRespHeader(w http.ResponseWriter, hthdr http.Header) {
	for k, v := range hthdr {
		w.Header().Set(k, v[0])
	}
}
func MakeCommHttpRespHeader(r *http.Request) http.Header {
	var hthdr = http.Header{}
	// only online
	if mineip == "" && len(os.Getenv("USER")) != 5 &&
		!strings.HasPrefix(os.Getenv("HOME"), "/Users") &&
		!strings.HasPrefix(os.Getenv("HOME"), "/home/g") {
		var data, err = HttpGetText("https://ifconfig.me", nil, "", nil)
		if err != nil {
			mineip = err.Error()
		} else {
			mineip = data
		}
		// log.Println("got mineip", mineip)
	} else {
		mineip = "1.0.0.1"
	}
	hthdr.Set("mineip", mineip)
	hthdr.Set("InitLoaded", fmt.Sprintf("%v", false))

	var nowt = time.Now()
	var minfolder = fmt.Sprintf("maxprocs-%d/%d; ncpu=%d; bgcnter-%d; procpid-%d",
		runtime.GOMAXPROCS(0), Oldmp, runtime.NumCPU(), bgcnter, os.Getpid())
	hthdr.Set("multival", minfolder)
	hthdr.Set("starttime", TimeRfc3389ms(gopp.StartTime))
	hthdr.Set("uptime", nowt.Sub(gopp.StartTime).String())
	hthdr.Set("exepath", exepath)
	hthdr.Set("commithash", Commit + "RRR")
	info, ok := debug.ReadBuildInfo()
	if ok { // no debug msg no info
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				fmt.Println("Revision:", setting.Value)
				hthdr.Set("commithash", setting.Value + "VVV")
			case "vcs.time":
				fmt.Println("Date:", setting.Value)
				hthdr.Set("commitdate", setting.Value + "DDD")
			}
		}
	}

	var wdir, err = os.Getwd()
	if err != nil {
		log.Println(err)
	}
	hthdr.Set("workdir", wdir)

	hthdr.Set("peerip", Getrequestip(r))
	hthdr.Set("uphost", r.Host)
	hthdr.Set("bizname", "") // vercel/render

	distro := nixlsbdt.DiscoverDistro()
	hthdr.Set("lsbname", distro.Name)
	hthdr.Set("lsbversion", distro.Version)

	return hthdr
}
func MinPlatformHeader(r *http.Request) http.Header {
	var minhdrs = http.Header{}
	for key, val := range r.Header {
		if strings.Contains(strings.ToLower(key), "vercel") ||
			slices.Contains([]string{"Cf-Ray", "Cf-Visitor", "Rndr-Id", "Forwarded", "Cdn-Loop", "X-Forwarded-Proto", "Cf-Ew-Via", "X-Request-Start", "Accept-Encoding"}, key) ||
			strings.HasPrefix(key, "Amz-") ||
			strings.HasPrefix(key, "X-Amz-") ||
			strings.Contains(strings.ToLower(key), "ttl") {
		} else if len(val) > 0 {
			minhdrs.Add(key, val[0])
		}
	}
	return minhdrs
}

func GetMineExtip() string {
	if mineip != "" {
		return mineip
	}
	var data, err = HttpGetText("https://ifconfig.me", nil, "", nil)
	if err != nil {
		// mineip = err.Error()
	} else {
		mineip = data
	}
	return mineip
}
func Getrequestip(r *http.Request) string {
	// 获取客户端的IP地址
	ip := r.RemoteAddr

	// 如果经过了代理服务器
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// 获取第一个IP地址
		ip = strings.Split(xff, ", ")[0]
	} else if xrip := r.Header.Get("X-Real-IP"); xrip != "" {
		// 获取X-Real-IP字段的值
		ip = xrip
	}
	return ip
}

func MapFirst(m any) any {
	refval := reflect.ValueOf(m)
	iter := refval.MapRange()
	for iter.Next() {
		valx := iter.Value().Interface()
		return valx
	}
	return nil
}
func MapFirst2(m any) (any, any) {
	refval := reflect.ValueOf(m)
	iter := refval.MapRange()
	for iter.Next() {
		keyx := iter.Key().Interface()
		valx := iter.Value().Interface()
		return keyx, valx
	}
	return nil, nil
}
func MapFirstStr(m any) string {
	val := MapFirst(m)
	if val != nil {
		return val.(string)
	}
	return ""
}
func MapFirstStr2(m any) (string, string) {
	keyx, valx := MapFirst2(m)
	if valx != nil {
		return keyx.(string), valx.(string)
	}
	return "", ""
}

/*
func HttpBuildQuery(queryData url.Values) string {
	return queryData.Encode()
}
*/
// any => support string, int,float
func HttpBuildQuery(args any /*map[string]any*/) string {
	var qrystr string
	argsval := reflect.ValueOf(args)
	if argsval.Kind() != reflect.Map {
		return qrystr
	}
	iter := argsval.MapRange()
	for iter.Next() {
		keyx := iter.Key()
		valx := iter.Value()

		if keyx.Kind() != reflect.String {
			return qrystr
		}
		if !IsGotypeKindIFS(valx.Kind()) {
			return qrystr
		}

		safekey := url.QueryEscape(fmt.Sprintf("%v", keyx.Interface()))
		safeval := url.QueryEscape(fmt.Sprintf("%v", valx.Interface()))
		qrystr += fmt.Sprintf("%s=%s&", safekey, safeval)

	}
	if strings.HasSuffix(qrystr, "&") {
		qrystr = qrystr[:len(qrystr)-1]
	}
	return qrystr
}

func IsGotypeKindInteger(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return true
	}
	return false
}
func IsGotypeKindFloat(k reflect.Kind) bool {
	return k == reflect.Float32 || k == reflect.Float64
}
func IsGotypeKindString(k reflect.Kind) bool {
	return k == reflect.String
}

func IsGotypeKindIFS(k reflect.Kind) bool {
	return IsGotypeKindInteger(k) || IsGotypeKindFloat(k) || IsGotypeKindString(k)
}

// content://
func IsdroidFile(mp string) bool {
	return strings.HasPrefix(mp, "content://")
}

var droidhosts = []string{"com.android.providers.media.documents", "com.android.externalstorage.documents"}

const modpfx = "/sdcard" // /storage/emulated/0 ???

func DroidFile2Unix(mp string) string {
	uo, err := url.Parse(mp)
	gopp.ErrPrint(err, mp)
	log.Println(gopp.ToStrs(uo.RawPath, uo.Path, mp))

	var unpath = path.Join(modpfx, uo.Path)

	var pfxs = []string{"/document/primary:"}
	if strings.HasPrefix(uo.Path, pfxs[0]) {
		unpath = path.Join(modpfx, uo.Path[len(pfxs[0]):])
	}

	return unpath
}
