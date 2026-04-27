package nostrht

import (
	"github.com/kitech/gopp"
	"github.com/nbd-wtf/go-nostr/nip19"
)

var njumppfx = "https://njump.me/"
var njumprlys = gopp.Sliceof("nostr.mom", "relay.damus.io", "relay.nostr.net")

func Nip19Encevt(evid string, httped bool) string {
	encid, err := nip19.EncodeEvent(evid, njumprlys, "")
	gopp.ErrPrint(err, evid)
	if err != nil {
		return encid
	}
	if httped {
		return njumppfx + encid
	} else {
		return encid
	}
}

func Nip19Encpk(hexpk string, httped bool) string {
	encid, err := nip19.EncodePublicKey(hexpk)
	gopp.ErrPrint(err, hexpk)
	if err != nil {
		return encid
	}
	if httped {
		return njumppfx + encid
	} else {
		return encid
	}
}
