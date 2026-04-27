package backend

import (
	"net/url"
	"reflect"
	"time"

	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

const Nlyfuncpfxshit = "/.netlify/functions/api"
const Nlyhostmy = "https://fedind.netlify.app"

func NlyRestApiUrl(sfx string) string {
	return Nlyhostmy + Nlyfuncpfxshit + sfx
}

// 类似rpc调用
// 一般在goroutine中执行
func NlyPostJsonProc(path string, data any, headers url.Values) (err error) {
	rter := gopp.NewRetryFn(func(ntimes int) error {
		err = implNlyPostJsonProc(ntimes, path, data, headers)
		return err
	}, 2)
	rter.Do(2)
	return
}
func implNlyPostJsonProc(rtyno int, path string, data any, headers url.Values) error {

	var nowt = time.Now()
	newpath := NlyRestApiUrl(path)
	// gopp.Debugp("Posting...", rtyno, path, newpath, reflect.TypeOf(data))

	rdata, err := fedcom.HttpPostJson(newpath, nil, data)
	gopp.ErrPrint(err, path, newpath, reflect.TypeOf(data), data == nil)
	// gopp.Debugp("Done", rtyno, path, newpath, len(rdata), time.Since(nowt))
	gopp.GOUNUSED(nowt, rdata)
	return err
}
