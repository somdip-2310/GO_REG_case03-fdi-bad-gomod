package backend

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"

	"github.com/beevik/etree"
)

// /fedi/synctgrss
// 3 分钟抓取一次
func TgrssHandler(w http.ResponseWriter, r *http.Request) {
	ch := make(chan int, 1)
	go func() {
		tgrssimpl()
		ch <- 1
	}()
	select {
	case <-ch:
	case <-time.After(gopp.DurandMs(1234, 567)):
	}
	w.WriteHeader(200)
}

func tgrssimpl() {
	lst := envcfg.Tgroomrsses
	// cnt := len(lst)
	for name, hturl := range lst {
		hturl += "?limit=20"
		log.Println("fetchrss", name, hturl)

		resp, err := fedcom.HttpGetRaw(hturl, nil, gopp.HttpUAChromium, nil)
		gopp.ErrPrint(err, name, hturl)
		log.Println("resof", name, hturl, len(resp), gopp.SubStr(string(resp), 66))

		xd := etree.NewDocument()
		err = xd.ReadFromBytes(resp)
		elems := xd.Root().ChildElements()[0].ChildElements()
		log.Println(len(elems))
		for i, elem := range elems {
			log.Println(i, elem.Tag)
			if elem.Tag != "item" {
				continue
			}
			rec := &fedcom.FediRecord{}
			rec.Channel = name
			rec.Channame = name
			rec.Chandesc = name
			rec.Feditype = fedcom.FediTypeTelegram
			rec.Msgfmt = "html"
			rec.Seenuser = "anon"
			rec.Userident = "who@tg"

			te := elem.FindElement("title")
			gopp.NilPrint(te, i, name)
			if te != nil {
				rec.Title = te.Text()
			}
			te = elem.FindElement("description")
			gopp.NilPrint(te, i, name)
			if te != nil {
				rec.Content = te.Text()
			}
			te = elem.FindElement("pubDate")
			gopp.NilPrint(te, i, name)
			if te != nil {
				ctimestr := elem.FindElement("pubDate").Text()
				tmo, err := time.Parse(time.RFC1123Z, ctimestr)
				gopp.ErrPrint(err, ctimestr)
				rec.Ctimems = tmo.UnixMilli()
				rec.Mtimems = rec.Ctimems
				_, rec.Tmzone = tmo.Zone()
				// log.Println(ctimestr, rec.Mtimems, rec.Tmzone)
			}
			te = elem.FindElement("link")
			gopp.NilPrint(te, i, name)
			if te != nil {
				rec.Srcurl = te.Text()
			}

			// rec.Title = title
			// rec.Content = content
			// rec.Srcurl = linkurl
			rec.Eventid = gopp.Md5Str(rec.Srcurl)
			rec.Srcid = rec.Eventid
			gopp.ZeroPrint(rec.Eventid, "invalid item", name)

			log.Println(name, i, rec.Mtimems, rec.DbgStrs())

			rawdata, err := json.Marshal(rec)
			gopp.ErrPrint(err)

			hkt := &fedcom.Hooktaskqst{}
			hkt.Hki = rec
			hkt.Data = rawdata
			lastid, err := Savedbhooktask(hkt, envcfg.Sqlpxyezauth)
			gopp.ErrPrint(err, rec.Srcurl, lastid)
			if err != nil {
				// err = nlyPostJsonProcDbReplica("messages", fmt.Sprintf("id=%d", lastid))
				err = nlyPostJsonProcDbReplica("messages", fmt.Sprintf("feditype='telegram' and telegramid='%s'", rec.Eventid))
				gopp.ErrPrint(err)
			}
		}
	}
}

// todo tg channel to rss
// bidaily => (preview page) https://t.me/s/bidaily
// but most channels cannot preview
// /fedi/tg2rss?roomid
