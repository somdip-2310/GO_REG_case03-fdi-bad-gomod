package guiclish

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"

	spjson "github.com/bitly/go-simplejson"
	"github.com/envsh/fedind/fedcom"
	"github.com/h2non/filetype"
	"github.com/kitech/gopp"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

func SendmsgGptcf(sndmode string, msg string) (*spjson.Json, error) {
	if slices.Contains([]string{"dftim", "gptcf", "cmd"}, sndmode) {
	}

	hc := gopp.NewHttpClient()
	// curl -v https://fedind.netlify.app/.netlify/functions/api/ai/gptcf -XPOST -d '{"content":"hello 水世界"}'
	hc.Timeout(16 * time.Second)
	hc.Post("https://fedind.netlify.app/.netlify/functions/api/ai/gptcf")
	hc.BodyJson(gopp.MapSA{"content": msg})
	resp, err := hc.Do()
	gopp.ErrPrint(err)

	if err != nil {
		// acc = err.Error()
		return nil, err
	} else {
		bcc, err := io.ReadAll(resp.Body)
		gopp.ErrPrint(err)
		log.Println(len(bcc), string(bcc))
		// acc = string(bcc)
		jso, err := spjson.NewJson(bcc)
		gopp.ErrPrint(err)
		return jso, nil
	}

}

func SendmsgMatrix(roomid, outmsg string) (evid string, err error) {
	cli := gmtxcli
	if cli == nil {
		cli = msglder.cli
	}
	gopp.NilPrint(cli, "mtxcli not create")
	resp, err := cli.SendText(context.TODO(), id.RoomID(roomid), outmsg)
	gopp.ErrPrint(err, roomid, len(outmsg), gopp.SubStr(outmsg, 55))
	if err == nil {
		evid = resp.EventID.String()
	}
	return
}
func EditmsgMatrix(oldevid, roomid, outmsg string) (evid string, err error) {
	evid = oldevid
	cli := gmtxcli
	if cli == nil {
		cli = msglder.cli
	}
	gopp.NilPrint(cli, "mtxcli not create")
	evto := &event.MessageEventContent{
		MsgType: event.MsgText,
		Body:    outmsg,
	}
	evto.SetEdit(id.EventID(oldevid))

	resp, err := cli.SendMessageEvent(context.TODO(), id.RoomID(roomid), event.EventMessage, evto)
	gopp.ErrPrint(err, roomid, len(outmsg), gopp.SubStr(outmsg, 55))
	if err == nil {
		evid = resp.EventID.String()
	}
	return
}

func SendpicsMatrix(roomid, outmsg string, pics []string) (evids []string, err error) {
	cli := gmtxcli
	if cli == nil {
		cli = msglder.cli
	}
	gopp.NilPrint(cli, "mtxcli not create")

	// var resps []*mautrix.RespMediaUpload

	for i, pic := range pics {
		evid, err1 := SendpicMatrix(roomid, outmsg, pic, i)
		err = err1
		gopp.ErrPrint(err)
		if err != nil {
			return
		}
		evids = append(evids, evid)
	}
	return
}
func SendpicMatrix(roomid, outmsg string, pic string, idx int) (evid string, err error) {
	cli := gmtxcli
	if cli == nil {
		cli = msglder.cli
	}
	gopp.NilPrint(cli, "mtxcli not create")

	// var resps []*mautrix.RespMediaUpload

	file := pic

	typ, err1 := filetype.MatchFile(file)
	err = err1
	if err != nil {
		return
	}
	width, height, err1 := fedcom.GetImageSize(file)
	err = err1
	if err != nil {
		return
	}
	fsize, err1 := fedcom.FileSize(file)
	err = err1
	if err != nil {
		return
	}
	//  Type:image Subtype:gif Value:image/gif
	// log.Println(i, typ, typ.MIME.Type, typ.MIME.Value, width, height, fsize, pic)

	outmsgwithno := fmt.Sprintf("%d %s", idx, outmsg)
	bodycc := gopp.IfElse2(outmsg == "", filepath.Base(pic), outmsgwithno)

	fp, err1 := os.Open(pic)
	err = err1
	gopp.ErrPrint(err, pic)
	defer fp.Close()

	resp, err1 := cli.Upload(context.TODO(), fp, typ.MIME.Value, fsize)
	err = err1
	gopp.ErrPrint(err)
	if err != nil {
		return
	}
	// resps = append(resps, resp)

	var mdata = map[string]interface{}{
		"msgtype": "m.image", // maybe "m."+typ.MIME.Type
		"body":    bodycc,
		"url":     resp.ContentURI.String(),
		// url2 not in matrix protocol spec
		// "url2":      mtxhturl,
		"nostrid":   "len64eventstr...",
		"misskeyid": "len12str",
		"info": map[string]interface{}{
			"mimetype": typ.MIME.Value, // todo
			"size":     fsize,          // todo
			"w":        width,
			"h":        height,
		},
	}

	resp2, err1 := cli.SendMessageEvent(context.TODO(), id.RoomID(roomid), event.EventMessage, mdata)
	err = err1
	gopp.ErrPrint(err, pic)
	if err != nil {
		return
	}
	evid = resp2.EventID.String()

	return
}

// todo
func DeleteEventMatrix(roomid string, evtid string) error {
	cli := gmtxcli
	if cli == nil {
		cli = msglder.cli
	}
	gopp.NilPrint(cli, "mtxcli not create")
	gopp.Warn("notimpl", gopp.MyFuncName())
	// cli.SendMessageEvent()
	return nil
}

// move to fedcom???
// //// text to image
func Text2ImageUrl(txt string, w, h int) string {
	return Text2ImageUrlPINT(txt, w, h)
}
func Text2Image(txt string, w, h int) ([]byte, error) {
	return Text2ImagePINT(txt, w, h)
}

func Text2ImageUrlPINT(txt string, w, h int) string {
	// eg. https://image.pollinations.ai/prompt/A%20beautiful%20sunset%20over%20the%20ocean?model=flux&width=1280&height=720&seed=42&nologo=true&enhance=true
	requrl := "https://image.pollinations.ai/prompt/%v?model=flux&width=480&height=360&seed=42&nologo=true&enhance=true"
	requrl = fmt.Sprintf(requrl, url.QueryEscape(txt))
	return requrl
}
func Text2ImagePINT(txt string, w, h int) ([]byte, error) {
	requrl := Text2ImageUrl(txt, w, h)
	htcli := gopp.NewHttpClient().Get(requrl)
	resp, err := htcli.Do()
	gopp.ErrPrint(err, requrl)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bcc, err := io.ReadAll(resp.Body)
	gopp.ErrPrint(err, requrl)
	return bcc, err
}
