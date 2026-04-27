package backend

import (
	"fmt"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

func Respcmdhooktask(hkt *fedcom.Hooktaskqst) {
	var hki = hkt.Hki
	var retval string
	if hkt.Cmdret.Err != nil {
		retval = hkt.Cmdret.Err.Error()
		retval += " " + hkt.Cmdret.Text
	} else {
		retval = hkt.Cmdret.Text
	}
	retval = fmt.Sprintf("%s: %s", hki.UserNick(), retval)

	var channame = envcfg.Slkchanmap[hki.Channel]
	var room = envcfg.Mtxchanmap[channame]

	bdata, err := MatrixSendMessage(envcfg.Mtxaccesstoken, room, retval, hki.Srcurl)
	gopp.ErrPrint(err, len(bdata), gopp.SubStr(string(bdata), 36), retval, hki.DbgStrs())
}
