package backend

import (
	"io"
	"net/http"
	"time"

	spjson "github.com/bitly/go-simplejson"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

// post json
// {"content":""}
func AiGptHandler(w http.ResponseWriter, r *http.Request) {
	var nowt = time.Now()
	defer r.Body.Close()
	bdata, err := io.ReadAll(r.Body)
	gopp.ErrPrint(err)

	jso, err := spjson.NewJson(bdata)
	gopp.ErrPrint(err, string(bdata))

	chatcc := jso.Get("content").MustString()

	model, provider, restxt, err := fedcom.OpenaiChatGpt(chatcc, false)
	gopp.ErrPrint(err, chatcc)

	var resobj = map[string]any{
		"model": model, "provider": provider, "content": restxt,
		"dtime": time.Since(nowt).String(),
	}

	HttpRespJson(w, 200, resobj)
}

// todo 兼容 openai 的 API
func AiGptRawHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	bdata, err := io.ReadAll(r.Body)
	gopp.ErrPrint(err)

	jso, err := spjson.NewJson(bdata)
	gopp.ErrPrint(err, string(bdata))

	chatcc := jso.Get("content").MustString()

	bdata, err = fedcom.OpenaiChatGptRaw(chatcc, false)
	gopp.ErrPrint(err, chatcc)

	HttpRespRaw(w, 200, bdata, gopp.HttpCTJson)
}

// post json
// {"content":""}
func AiGptcfHandler(w http.ResponseWriter, r *http.Request) {
	var nowt = time.Now()
	defer r.Body.Close()
	bdata, err := io.ReadAll(r.Body)
	gopp.ErrPrint(err)

	jso, err := spjson.NewJson(bdata)
	gopp.ErrPrint(err, string(bdata))

	chatcc := jso.Get("content").MustString()

	restxt, err := fedcom.ChatgptCloudflare(chatcc, false)
	gopp.ErrPrint(err, chatcc)

	var resobj = map[string]any{
		"model": "", "provider": "", "content": restxt,
		"dtime": time.Since(nowt).String(),
	}

	HttpRespJson(w, 200, resobj)
}

// 需要使用js xhr
func AiWebchatHandler(w http.ResponseWriter, r *http.Request) {

}
