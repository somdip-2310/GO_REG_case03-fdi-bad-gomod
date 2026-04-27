package fedcom

import (
	"fmt"
	"net/http"
	"time"

	spjson "github.com/bitly/go-simplejson"
	"github.com/kitech/gopp"
)

type Concurrentpoolbase struct {
	Seqno  int
	Name   string
	Ctime  time.Time
	Acqcnt int
	Btime  time.Time
}

type Hooktaskqst struct {
	Data   []byte
	Err    error
	Jso    *spjson.Json
	Xmlo   any // todo
	Ctime  time.Time
	Req    *http.Request
	Hki    *FediRecord //  *hookinfost
	Cmdret Cmdrespst
}

type Cmdrespst struct {
	Err    error
	Code   int
	Errmsg string
	Rawtxt string
	Btime  time.Time
	Dtime  time.Duration

	Text          string
	Files1        []string
	Files2        []string // backup
	Files3        []string // backup
	Mimes         []string
	Sizes         []int
	Widthxheights []string
}

func HktFromSpjson(jso *spjson.Json) *Hooktaskqst {
	hki := &FediRecord{}
	hkt := &Hooktaskqst{Hki: hki}
	hkt.Data = []byte(jso.Get("rawdata").MustString())

	hki.Feditype = jso.Get("feditype").MustString()
	hki.Srcid = jso.Get(hki.Feditype + "id").MustString()
	hki.Eventid = hki.Srcid
	hki.Content = jso.Get("content").MustString()
	hki.Userident = jso.Get("user").MustString()
	hki.Seenuser = hki.Userident
	hki.Ctimems = gopp.MustInt64(jso.Get("ctime").MustString())
	hki.Mtimems = gopp.MustInt64(jso.Get("mtime").MustString())
	hki.Tmzone = jso.Get("tmzone").MustInt()

	hki.Channel = jso.Get("channel").MustString()
	hki.Channame = jso.Get("channame").MustString()
	hki.Title = jso.Get("title").MustString()
	hki.Visible = jso.Get("visible").MustString()
	hki.Msgfmt = jso.Get("ctformat").MustString()
	hki.Msgtype = jso.Get("msgtype").MustString()

	// todo dbtable msgtype field
	if hki.Msgtype == "" {
		rawdata := jso.Get("rawdata").MustString()
		jo, err := spjson.NewJson([]byte(rawdata))
		gopp.ErrPrint(err)
		hki.Msgtype = fmt.Sprintf("%v", jo.Get("kind").Interface())
	}

	// log.Println(gopp.SubStr(hki.Content, 32), hki.Feditype, hki.Msgtype, hki.Channame, hki.Channel)
	// todo how not hotfix
	// hotfix some
	if hki.Feditype == FediTypeNostr {
		if hki.Msgtype == "1" {
			if hki.Channame == "" && hki.Channel == "" {
				hki.Channame = "nostrml"
				hki.Channel = "nostrml.fd"
				// log.Println("fix channame", hki.Channame, hki.Msgtype, gopp.SubStr(hki.Content, 32))
			} else if hki.Channame == "" && hki.Channel != "" {
				// todo should be group, fetchroom
			}
		} else if hki.Msgtype == "5" {
			if hki.Channame == "" && hki.Channel == "" {
				hki.Channame = "nostr.trash"
				hki.Channel = "nostr.trash.fd"
			}
		}
	}

	return hkt
}
