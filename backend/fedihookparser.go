package backend

import (
	"fmt"
	"log"
	"strings"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

func Parseslackevent(hkt *fedcom.Hooktaskqst) {
	// Parseslackeventv1(hkt)
	Parseslackeventv2(hkt)
}

// ...
func Parseslackeventv2(hkt *fedcom.Hooktaskqst) {
	var hki = hkt.Hki
	hki.Eventid = hkt.Jso.Get("event_id").MustString() // 没用，应该使用eventts
	var evtjo = hkt.Jso.Get("event")

	/*
		root.event_id
		root.event.type=message

		new note 1:
		.event.subtype=bot_message
		.event.ts=.event.event_id is note id
		.event.channel is id
		.event.username
		.event.text

		new note 2:
		.event.subtype=="" && .event.text=="" && .event.attachments!=nil
		.event.ts
		.event.channel
		.event.bot_profile.name
		.event.attachments.0.fallback=text
		.event.attachments.0.pretext=text
		.event.attachments.0.footer=text
		.event.attachments.0.text=text
		.event.attachments.0.title=text

		edit note:
		.event.subtype=message_changed
		.event.ts is note new id
		.event.message.ts is note old id, not changed
		.event.channel is id
		.event.message.username
		.event.message.text
		.event.message.attachments.0.fallback
		.event.previous_message.text old text

		delete note:
		.event.subtype=message_deleted
		.event.deleted_ts old id
	*/

	// new parser
	var subtype = evtjo.Get("subtype").MustString()
	var evts = evtjo.Get("ts").MustString()
	var evtext = evtjo.Get("text").MustString()
	var attachjo, attachok = evtjo.CheckGet("attachments")

	// all subtype shared
	hki.Eventid = evtjo.Get("event_id").MustString()
	hki.Srcid = evtjo.Get("ts").MustString()
	hki.Channel = evtjo.Get("channel").MustString()
	hki.Channame = envcfg.Slkchanmap[hki.Channel]
	hki.Ctimems = Slktstoms(evts)
	hki.Mtimems = hki.Ctimems
	hki.Content = evtext

	hki.Srcurl = fmt.Sprintf("/archives/%s/p%s",
		hki.Channel, strings.ReplaceAll(evts, ".", ""))

	// diffop
	if subtype == "" && evtext == "" && attachok {
		hki.Seenuser = evtjo.GetPath("bot_profile", "name").MustString()
		hki.Userident = hki.Seenuser
		hki.Content = attachjo.GetIndex(0).Get("fallback").MustString()
		// hki.Content += attachjo.GetIndex(0).Get("pretext").MustString()
		// hki.Content += attachjo.GetIndex(0).Get("footer").MustString()
		hki.Title += attachjo.GetIndex(0).Get("title").MustString()
	} else if subtype == "" && evtext != "" && !attachok {
		hki.Seenuser = evtjo.GetPath("bot_profile", "name").MustString()
		hki.Userident = hki.Seenuser

	} else if subtype == "message_deleted" {
		hki.Deleting = true
		hki.Oldsrcid = evtjo.Get("deleted_ts").MustString()

	} else if subtype == "message_changed" {
		hki.Editing = true
		var msgo = evtjo.Get("message")
		hki.Oldsrcid = msgo.Get("ts").MustString()
		hki.Seenuser = msgo.Get("username").MustString()
		if hki.Seenuser == "" {
			hki.Seenuser = msgo.GetPath("bot_profile", "name").MustString()
		}
		hki.Userident = hki.Seenuser
		hki.Content = msgo.Get("text").MustString()
		attachjo, attachok := msgo.CheckGet("attachments")
		if hki.Content == "" && attachok {
			hki.Content = attachjo.GetIndex(0).Get("fallback").MustString()
		}

	} else if subtype == "bot_message" {
		hki.Channel = evtjo.Get("channel").MustString()
		hki.Seenuser = evtjo.Get("username").MustString()
		hki.Userident = hki.Seenuser
		hki.Content = evtext // evtjo.Get("text").MustString()

	} else {
		// wtf
		// bdata, err := evtjo.MarshalJSON()
		// gopp.ErrPrint(err)
		log.Println("wtf", subtype, hki.Eventid, hki.Channame, string(hkt.Data))
	}
	// lookup unvid
	hki.Unvid = FediMsgGetUnvid(hki.Content)
	gopp.TruePrint(hki.Unvid == 0, "cannot get mydbid/unvid", hki.Unvid, hki.Channame, gopp.SubStr(hki.Content, -66))

	// fix shit slack format
	hki.Content = SlkMsgTomd(hki.Content)

	if attachok {
		for i := 0; i < len(attachjo.MustArray()); i++ {
			var ijo = attachjo.GetIndex(i)
			if imgurl, ok := ijo.CheckGet("image_url"); ok {
				hki.Picurls = append(hki.Picurls, imgurl.MustString())
				var imgsiz = ijo.Get("image_bytes").MustInt()
				hki.Picsizes = append(hki.Picsizes, imgsiz)
				var imgw = ijo.Get("image_width").MustInt()
				var imgh = ijo.Get("image_height").MustInt()
				var imgwh = fmt.Sprintf("%dx%d", imgw, imgh)
				hki.Widthxheights = append(hki.Widthxheights, imgwh)
			}
		}
	}
}

// ...
func Parseslackeventv1(hkt *fedcom.Hooktaskqst) {
	var hki = hkt.Hki
	hki.Eventid = hkt.Jso.Get("event_id").MustString() // 没用，应该使用eventts

	var evtjo = hkt.Jso.Get("event")

	hki.Seenuser = evtjo.Get("username").MustString()
	hki.Content = evtjo.Get("text").MustString()
	hki.Channel = evtjo.Get("channel").MustString()
	hki.Channame = envcfg.Slkchanmap[hki.Channel]
	// hki.Msgfmt = "text"
	hki.Msgfmt = fedcom.MsgfmtText

	hki.Eventype = evtjo.Get("type").MustString()

	// src url
	// https://fedin.slack.com/archives/C06LC9B3P9C/p1711182354916129
	var eventts = evtjo.Get("event_ts").MustString() // 1711196921.759639
	hki.Srcurl = fmt.Sprintf("/archives/%s/p%s",
		hki.Channel, strings.Replace(eventts, ".", "", -1))
	hki.Mtimems = Slktstoms(eventts)
	hki.Ctimems = hki.Mtimems

	// paths
	// root.event.message.text
	// root.event.previous_message
	// root.event.attachments
	var attachsjo, _ = evtjo.CheckGet("attachments")
	var subtype = evtjo.Get("subtype").MustString()
	if subtype == "message_changed" {
		hki.Content += evtjo.Get("message").Get("text").MustString()
		hki.Editing = true
		if attachsjo == nil {
			attachsjo, _ = evtjo.Get("message").CheckGet("attachments")
		}
		var delts = evtjo.Get("previous_message").Get("ts").MustString()
		hki.Oldsrcid = strings.ReplaceAll(delts, ".", "")
	} else if subtype == "message_deleted" {
		hki.Deleting = true
		// \"deleted_ts\":\"1711881194.162699\"
		hki.Oldsrcid = evtjo.Get("deleted_ts").MustString()
	}

	// 结构太复杂了
	// event.attachments
	// event.message.attachments
	if attachsjo != nil {
		var cnt = len(attachsjo.MustArray())
		for i := 0; i < cnt; i++ {
			var ijo = attachsjo.GetIndex(i)
			hki.Content += ijo.Get("pretext").MustString() + "\n"
			hki.Content += ijo.Get("fallback").MustString() + "\n"
			if imgurl, ok := ijo.CheckGet("image_url"); ok {
				hki.Picurls = append(hki.Picurls, imgurl.MustString())
				var imgsiz = ijo.Get("image_bytes").MustInt()
				hki.Picsizes = append(hki.Picsizes, imgsiz)
				var imgw = ijo.Get("image_width").MustInt()
				var imgh = ijo.Get("image_height").MustInt()
				var imgwh = fmt.Sprintf("%dx%d", imgw, imgh)
				hki.Widthxheights = append(hki.Widthxheights, imgwh)
			}
		}
	}

	hki.Forward = false // todo

	// lookup unvid
	hki.Unvid = FediMsgGetUnvid(hki.Content)
	gopp.TruePrint(hki.Unvid != 0, "got mydbid/unvid", hki.Unvid, hki.Channame, gopp.SubStr(hki.Content, -66))

	hki.Forward = hki.Unvid == 0 && !strings.HasSuffix(hki.Content, fedcom.FediNohookfwd)
}

func Parsemisskeyevent(hkt *fedcom.Hooktaskqst) {
	var hki = hkt.Hki
	hki.Hookid = hkt.Jso.Get("hookId").MustString()
	hki.Eventid = hkt.Jso.Get("eventId").MustString()
	hki.Eventype = hkt.Jso.Get("type").MustString() // note, renote, ...
	hki.Fedisite = hkt.Jso.Get("server").MustString()
	hki.Mtimems = hkt.Jso.Get("createdAt").MustInt64()
	hki.Ctimems = hki.Mtimems

	var evtbody = hkt.Jso.Get("body")
	var evtnote = evtbody.Get("note")
	hki.Srcid = evtnote.Get("id").MustString()
	hki.Content = evtnote.Get("text").MustString()
	hki.Visible = evtnote.Get("visibility").MustString()
	hki.Channel = "timeline" // todo
	// hki.Channel = FediChanMmca // todo
	hki.Channame = fedcom.FediChanMmca
	hki.Userident = evtnote.Get("userId").MustString()
	hki.Seenuser = evtnote.Get("user").Get("username").MustString()
	hki.Msgfmt = "text"

	// src url https://trpger.us/notes/9r693wlxrt
	hki.Srcurl = fmt.Sprintf("%s/notes/%s", hki.Fedisite, hki.Srcid)

	// 难道misskey没有deletehook?
	if hki.Eventype == "renote" {
		// editing
	} else if hki.Eventype == "note" {
		// newing
	}
	// .body.note.renoteId, but null

	var files, ok = evtnote.CheckGet("files")
	if ok {
		var cnt = len(files.MustArray())
		for i := 0; i < cnt; i++ {
			var url = files.GetIndex(i).Get("url").MustString()
			var fsize = files.GetIndex(i).Get("size").MustInt()
			hki.Picurls = append(hki.Picurls, url)
			hki.Picsizes = append(hki.Picsizes, fsize)
		}
	}

	hki.Forward = false // todo

	// lookup unvid
	hki.Unvid = FediMsgGetUnvid(hki.Content)
	gopp.TruePrint(hki.Unvid == 0, "cannot get mydbid/unvid", hki.Unvid, hki.Channame)

	hki.Forward = hki.Unvid == 0 && !strings.HasSuffix(hki.Content, fedcom.FediNohookfwd)
}
