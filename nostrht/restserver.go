package nostrht

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"reflect"
	"time"

	"github.com/kitech/gopp"
	"github.com/nbd-wtf/go-nostr"
)

type Reqparam struct {
	Wsurl    string
	Reqid    string
	Error    string
	Conntime string
	Synctime string
	Filter   nostr.Filter
	// nostr.Filter // cannot json.Marshal???
	Events []*nostr.Event
}

// post /pathpfx/nostr/sync4ht
// param \see Reqparam
func ListEventHandler(w http.ResponseWriter, r *http.Request) {
	nowt := time.Now()
	prm := Reqparam{}

	bcc, err := io.ReadAll(r.Body)
	gopp.ErrPrint(err, r.URL.String())
	prm.Error = gopp.Errtostr(err)
	if err != nil {
		HttpRespJson(w, 500, prm, nil)
		return
	}
	defer r.Body.Close()

	err = json.Unmarshal(bcc, &prm)
	gopp.ErrPrint(err)
	prm.Error = gopp.Errtostr(err)
	if err != nil {
		HttpRespJson(w, 434, prm, nil)
		return
	}

	///// special infodoc request
	if gopp.FirstofGv(prm.Filter.Kinds) == -1 && prm.Filter.Search == "infodoc" {
		log.Println("notimplnow", prm)
		return
	}

	/////
	wsurl := prm.Wsurl
	con := nostr.NewRelay(context.TODO(), wsurl, nostr.WithNoticeHandler(func(notice string) {
		log.Println("nsnotice", notice)
	}), nostr.WithSignatureChecker(func(e nostr.Event) bool {
		log.Println(e)
		return true
	}))

	err = con.Connect(context.TODO())
	gopp.ErrPrint(err)
	prm.Error = gopp.Errtostr(err)
	prm.Conntime = time.Since(nowt).String()
	if err != nil {
		HttpRespJson(w, 555, prm, nil)
		return
	}
	defer con.Close()

	nowt = time.Now()
	var flt = prm.Filter
	evts, err := con.QuerySync(context.TODO(), flt)
	gopp.ErrPrint(err)
	prm.Error = gopp.Errtostr(err)
	prm.Synctime = time.Since(nowt).String()
	prm.Events = evts

	err = HttpRespJson(w, 200, prm, nil)
	gopp.ErrPrint(err)
}

// hotfix
func HttpRespJson(w http.ResponseWriter, code int, v any, headers map[string]string) error {

	jdata, err := json.Marshal(v)
	gopp.ErrPrint(err, reflect.TypeOf(v), v)
	// wn, err := w.Write(jdata)
	// ErrPrint(err, wn, code, reflect.TypeOf(v), len(jdata), SubStr(string(jdata), 64))

	return gopp.HttpRespRaw(w, code, jdata, gopp.HttpCTJson, headers)
}
