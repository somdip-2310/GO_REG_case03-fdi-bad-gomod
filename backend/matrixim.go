package backend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	mrand "math/rand"
	"net/url"
	"os"
	"strings"
	"time"

	spjson "github.com/bitly/go-simplejson"
	"github.com/envsh/fedind/fedcom"
	"github.com/h2non/filetype"
	"github.com/kitech/gopp"

	mautx "maunium.net/go/mautrix"
	// "maunium.net/go/mautrix/event"
	// "maunium.net/go/mautrix/id"

	"github.com/yuin/goldmark"
)

func init() {
	_ = mautx.Version
}

type MatrixMessage struct {
	Body    string
	MsgType string
	EventId string
	Ctime   int64 // in ms
	End     string
	Start   string
}

// 不可靠啊。。。
// 可能导致超时。。。
func MatrixTryGetRecentEventIDByContent(userlogtoken string, room string, content string) (string, error) {
	msgs, err := MatrixFetchRoomRecentMessages(userlogtoken, room, 20)
	gopp.ErrPrint(err, len(userlogtoken), room, len(msgs))
	if err != nil {
		return "", err
	}
	for _, msg := range msgs {
		if msg.Body == content {
			return msg.EventId, nil
		}
	}
	//log.Println(gopp.SubStr(content,32), msgs)

	//try 222
	msgs, err = MatrixFetchRoomRecentMessages2(userlogtoken, room, 20)
	gopp.ErrPrint(err, len(userlogtoken), room, len(msgs))
	if err != nil {
		return "", err
	}
	for _, msg := range msgs {
		if msg.Body == content {
			return msg.EventId, nil
		}
	}
	//log.Println(gopp.SubStr(content,32), msgs)
	return "", fmt.Errorf("not found in %d msgs, %s", len(msgs), gopp.SubStr(content, 16))
}

// default return how many?
func MatrixFetchRoomRecentMessages2(userlogtoken string, room string, limit int) ([]MatrixMessage, error) {
	// var requrl = fmt.Sprintf("https://matrix.org/_matrix/client/r0/rooms/%s/initialSync?access_token=%s", room, userlogtoken)
	// depcrated api
	var requrl = fmt.Sprintf("https://matrix.org/_matrix/client/v3/rooms/%s/messages?dir=b&limit=15&access_token=%s", room, userlogtoken)

	var btime = time.Now()
	jso, err := fedcom.HttpGetJson(requrl, nil, "")
	gopp.ErrPrint(err, requrl)
	if err != nil {
		return nil, err
	}

	/*
		json结构,
		.chunk.i.content.body
		.chunk.i.content.msgtype = m.text
		.chunk.i.event_id
		.chunk.i.origin_server_ts = 1432804485886
		.chunk.i.type = m.room.message
		.end = s3456_9_0
		.start = t44-3453_9_0
		...
	*/

	var msgs []MatrixMessage
	limit = gopp.IfElseInt(limit > 15, 15, limit)
	chunkx := jso.GetPath("chunk")
	for i := 0; i < limit && i < len(chunkx.MustArray()); i++ {
		var msg = MatrixMessage{}
		msg.MsgType = chunkx.GetIndex(i).Get("content").Get("msgtype").MustString()
		msg.Body = chunkx.GetIndex(i).Get("content").Get("body").MustString()
		msg.EventId = chunkx.GetIndex(i).Get("event_id").MustString()
		msg.Ctime = chunkx.GetIndex(i).Get("origin_server_ts").MustInt64()
		msgs = append(msgs, msg)
	}
	log.Println("Matrix Room messages", len(chunkx.MustArray()), room, limit, time.Since(btime))

	//gopp.ZeroPrint(len(msgs), room, limit, time.Since(btime), chunkx)
	return msgs, nil
}

// default return how many?
func MatrixFetchRoomRecentMessages(userlogtoken string, room string, limit int) ([]MatrixMessage, error) {
	// var requrl = fmt.Sprintf("https://matrix.org/_matrix/client/r0/rooms/%s/initialSync?access_token=%s", room, userlogtoken)
	// depcrated api
	var requrl = fmt.Sprintf("https://matrix.org/_matrix/client/v3/rooms/%s/initialSync?access_token=%s", room, userlogtoken)

	var btime = time.Now()
	jso, err := fedcom.HttpGetJson(requrl, nil, "")
	gopp.ErrPrint(err, requrl)
	if err != nil {
		return nil, err
	}

	/*
		json结构,
		.messages.chunk.i.content.body
		.messages.chunk.i.content.msgtype = m.text
		.messages.chunk.i.event_id
		.messages.chunk.i.origin_server_ts = 1432804485886
		.messages.chunk.i.type = m.room.message
		.messages.end = s3456_9_0
		.messages.start = t44-3453_9_0
		...
	*/

	var msgs []MatrixMessage
	limit = gopp.IfElseInt(limit > 12, 12, limit)
	chunkx := jso.GetPath("messages", "chunk")
	for i := 0; i < limit && i < len(chunkx.MustArray()); i++ {
		var msg = MatrixMessage{}
		msg.MsgType = chunkx.GetIndex(i).Get("content").Get("msgtype").MustString()
		msg.Body = chunkx.GetIndex(i).Get("content").Get("body").MustString()
		msg.EventId = chunkx.GetIndex(i).Get("event_id").MustString()
		msg.Ctime = chunkx.GetIndex(i).Get("origin_server_ts").MustInt64()
		msgs = append(msgs, msg)
	}
	log.Println("Matrix Room messages", len(chunkx.MustArray()), room, limit, time.Since(btime))

	//gopp.ZeroPrint(len(msgs), room, limit, time.Since(btime), chunkx)

	return msgs, nil
}

func mtxvalidroom(room string) bool {
	// !xxxxxx:example.com
	return strings.HasPrefix(room, "!") && strings.Contains(room, ":")
}

// todo extra to map[string]any
// https://fariszr.com/en/send-matrix-message-curl/
// 这个文档中sendmessage代码，多一个/。
// curl 'https://matrix.org/_matrix/client/r0/rooms/!xxxxxx:example.com/send/m.room.message?access_token=xxxxxxxx' -X PUT --data '{"msgtype":"m.text","body":"hello world"}'
func MatrixSendMessage(userlogtoken string, room string, text string, extra string) ([]byte, error) {
	var requrl = fmt.Sprintf("https://matrix.org/_matrix/client/r0/rooms/%s/send/m.room.message?access_token=%s", room, userlogtoken)
	//$requrl = str_replace($requrl,'!','%21');
	if false {
		text += fmt.Sprintf(" [ ](https://noforward.dimnote/unvid/%d)", mrand.Int())
	}
	var data = map[string]interface{}{"msgtype": "m.text", "body": text}
	data["format"] = "org.matrix.custom.html"
	// matrix client 会显示 formatted_body
	// data["formatted_body"] = "html formated" // todo
	// data["external_url"] = "https://" // from cinny, todo

	var cvbuf bytes.Buffer
	err := goldmark.Convert([]byte(text), &cvbuf)
	gopp.ErrPrint(err, gopp.SubStr(text, 68))
	if err == nil {
		fmttxt := string(cvbuf.Bytes())
		if fmttxt != text {
			data["formatted_body"] = fmttxt
		}
		// log.Println(fmttxt)
		// os.Exit(0)
	}

	var ytdata = map[string]interface{}{
		"url2":      "mtxhturl",
		"nostrid":   "len64eventstr...",
		"misskeyid": "len12str",
		"format":    "markdown", // todo
		"content":   "realcontent.md",
		"extra":     extra,
	}
	if true {
		data["ytfedidata"] = ytdata
	}

	rawresp, err := fedcom.HttpPostJson(requrl, nil, data)
	gopp.ErrPrint(err, requrl, string(rawresp))
	if err != nil {
		return nil, err
	}

	var msgo = mautx.RespMessages{}
	err = json.Unmarshal(rawresp, &msgo)
	log.Println(err, msgo, gopp.SubStr(text, 56), len(rawresp), string(rawresp))

	return rawresp, err
	// $resp = sendHttpRequest($requrl,'json','jsonp',$data);
	// return $resp;
}

// https://stackoverflow.com/questions/74336034/matrix-synapse-send-image-via-client-server-api
func MatrixSendPhotoUrl(userlogintoken string, room string, picurl string) ([]byte, error) {

	return nil, nil
}

//   function mtxsendphotourl($token, $room, $picurl){
// 	$filename=md5($picurl);
// 	$requrl = "https://matrix.org/_matrix/media/v3/upload?filename=$filename.image.png";
// 	$headers = ["Authorization: Bearer $token"];

// 	$respx= sendHttpPhotoFromUrl($requrl, $picurl, 'json', $headers);

// 	$log = "upload file ".var_export($respx,true);
// 	error_log($log, 0);
// 	$picinfo = $respx['picinfo'];
// 	$mxcuri = $respx['response']['content_uri'];
// 	$mtxhttpurl = mtxmxctohttp($mxcuri);

// 	/////////
// 	$uuid=uuid_create();
// 	$requrl = "https://matrix.org/_matrix/client/v3/rooms/$room/send/m.room.message/$uuid";
// 	$headers[]='content-type: application/json';
// 	$mimetoname = str_replace('/','.',$picinfo['mime']);
// 	$data = ['info'=>
// 	['mimetype'=>$picinfo['mime'],
// 	'size'=>$picinfo['size'],
// 	'w'=>$picinfo[0],'h'=>$picinfo[1]],
// 	'msgtype'=>'m.image',
// 	//'body'=>"image.png",
// 	'body'=>$picinfo['md5'].".$mimetoname",
// 	'url'=>$respx['response']['content_uri'],
// 	// url2 not in matrix protocol spec
// 	'url2'=>$mtxhttpurl];
// 	$response = sendHttpRequest($requrl,'json','put', $data, '', $headers);

// 	  $log = "meta message ".var_export($response,true);
// 	error_log($log, 0);

// 	return $response;
//   }

// file is local
// return photoid
func MatrixSendPhoto(userlogintoken string,
	room string, file string, headers url.Values) (string, error) {

	filename, err := fedcom.Md5File(file)
	if err != nil {
		return "", err
	}
	filename += ".image.png"

	var hturl = "https://matrix.org/_matrix/media/v3/upload?filename=" + filename
	// 	$filename=md5($picurl);
	// 	$requrl = "https://matrix.org/_matrix/media/v3/upload?filename=$filename.image.png";
	// 	$headers = ["Authorization: Bearer $token"];
	if headers == nil {
		headers = url.Values{}
	}
	headers.Add("Authorization", "Bearer "+userlogintoken)

	fo, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer fo.Close()

	bdata, err := fedcom.HttpPostReader(hturl, headers, fo)
	if err != nil {
		return "", err
	}

	jso, err := spjson.NewJson(bdata)
	if err != nil {
		return "", err
	}
	var mtxuri = jso.Get("content_uri").MustString()
	var mtxhturl = MatrixMxcToHttp(mtxuri)

	// 	$data = ['info'=>
	// 	['mimetype'=>$picinfo['mime'],
	// 	'size'=>$picinfo['size'],
	// 	'w'=>$picinfo[0],'h'=>$picinfo[1]],
	// 	'msgtype'=>'m.image',
	// 	//'body'=>"image.png",
	// 	'body'=>$picinfo['md5'].".$mimetoname",
	// 	'url'=>$respx['response']['content_uri'],
	// 	// url2 not in matrix protocol spec
	// 	'url2'=>$mtxhttpurl];

	typ, err := filetype.MatchFile(file)
	if err != nil {
		return "", err
	}
	width, height, err := fedcom.GetImageSize(file)
	if err != nil {
		return "", err
	}
	fsize, err := fedcom.FileSize(file)
	if err != nil {
		return "", err
	}

	var mdata = map[string]interface{}{
		"msgtype": "m.image",
		"body":    filename,
		"url":     mtxuri,
		// url2 not in matrix protocol spec
		"url2":      mtxhturl,
		"nostrid":   "len64eventstr...",
		"misskeyid": "len12str",
		"info": map[string]interface{}{
			"mimetype": typ.MIME.Value, // todo
			"size":     fsize,          // todo
			"w":        width,
			"h":        height,
		},
	}

	var uuid string
	hturl = fmt.Sprintf("https://matrix.org/_matrix/client/v3/rooms/%s/send/m.room.message/%s", room, uuid)
	fedcom.HttpPostJson(hturl, nil, mdata)

	return string(bdata), nil
}

// return photoid
func MatrixSendPhotoFromUrl(userlogintoken string, room string,
	hturl string, headers url.Values) (string, error) {
	// get and save to tmp file
	bdata, err := fedcom.HttpGetRaw(hturl, nil, "", nil)
	if err != nil {
		return "", err
	}
	var savedfile = os.TempDir() + string(os.PathSeparator) + fedcom.RandUuid()
	os.WriteFile(savedfile, bdata, 0644)
	defer os.Remove(savedfile)

	return MatrixSendPhoto(userlogintoken, room, savedfile, headers)
}

func MatrixMxcToHttp(mxcurl string) string {
	var noproto = mxcurl[len("mxc://"):]
	var hturl = "https://matrix.org/_matrix/media/r0/download/" + noproto
	hturl = "https://bolha.chat/_matrix/media/r0/download/" + noproto
	return hturl

	// function mtxmxctohttp($mxcurl){
	// 	$noproto = substr($mxcurl,strlen('mxc://'));
	// 	$url = "https://matrix.org/_matrix/media/r0/download/$noproto";
	// 	$url = "https://bolha.chat/_matrix/media/r0/download/$noproto";
	// 	return $url;
	//   }

}

func MatrixGetEvent(userlogintoken string, room string, evtid string) (string, error) {
	var hturl = "https://matrix.org/_matrix/client/v3/rooms/%s/event/%s?access_token=%s"
	hturl = fmt.Sprintf(hturl, room, evtid, userlogintoken)
	resp, err := fedcom.HttpGetText(hturl, map[string]string{"access_token": userlogintoken}, "", nil)
	gopp.ErrPrint(err, userlogintoken, room, evtid, hturl)
	// resp += fmt.Sprintf("\n%v, \n%s", err, hturl)

	// var evo = &event.Event{}
	// err = json.Unmarshal(resp, evo)

	// return evo, err
	return resp, err
}
