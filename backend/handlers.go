package backend

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

const (
	// handler paths
	HPDBReplica      = "/dbreplicacond"
	HPNostrSendEvent = "/nostr/sendevent"
)

// get
// feditype=,
// fedisite=,
// fediuniqid=,
// return json
func FediGetNoteHandler(userlogintoken string, mskytoken string, ezauth string, w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	feditype := r.Form.Get("feditype")
	fedisite := r.Form.Get("fedisite")
	uniqid := r.Form.Get("uniqid")
	room := r.Form.Get("room")

	var resp string
	var err error
	switch feditype {
	case fedcom.FediTypeMatrix:
		resp, err = MatrixGetEvent(userlogintoken, room, uniqid)
	case fedcom.FediTypeMisskey:
		resp, err = MisskeyGetNote(fedisite, mskytoken, uniqid)
	case fedcom.FediTypeNostr:
		resp, err = NostrGetEvent(uniqid)
	case fedcom.FediTypeJoplin:
		resp, err = JoplinGetNote(ezauth, uniqid)
	default:
		log.Println("not impl feditype", feditype, r.Method, r.URL.String())
		err = fmt.Errorf("not impl feditype %s", feditype)
	}

	if err != nil {
		HttpRespText(w, 500, err.Error(), gopp.HttpCTText)
		return
	}
	HttpRespText(w, 200, resp, gopp.HttpCTJson)
}

// /api/nostr/sendevent/
func NostrSendEventRestApi(w http.ResponseWriter, r *http.Request) {
	// body is event json
	var nowt = time.Now()
	defer r.Body.Close()
	evdata, err := io.ReadAll(r.Body)
	gopp.ErrPrint(err, r.Method, r.URL.String())

	evo := &NostrEvent{}
	err = json.Unmarshal(evdata, evo)
	gopp.ErrPrint(err, r.Method, r.URL.String(), len(evdata))
	okrelays, err := NostrBroadcastEvent(evo, true)
	gopp.ErrPrint(err, r.Method, r.URL.String(), len(evdata))

	err = HttpRespJson(w, 200, okrelays)
	// w.Header().Set("content-type", gopp.HttpCTJson)
	// data, err := json.Marshal(okrelays)
	// gopp.ErrPrint(err, okrelays)
	// _, err = w.Write(data)
	gopp.ErrPrint(err, r.Method, r.URL.String(), len(evdata), okrelays)

	// todo, okrelays savedb

	log.Println("done", r.Method, r.URL.String(), time.Since(nowt))
}
