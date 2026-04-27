package guiclish

import (
	"context"
	"log"
	"os"

	"github.com/envsh/fedind/fedcom"
	"github.com/envsh/fedind/nostrht"
	"github.com/kitech/gopp"
	matxevt "maunium.net/go/mautrix/event"
	matxid "maunium.net/go/mautrix/id"
)

// name, icon, desc, members
func FetchRoomInfo(fdtype string, roomuid string) (ro *RoomsTable, err error) {
	err = os.ErrNotExist

	switch fdtype {
	case fedcom.FediTypeMatrix:
		ro, err = msglder.fetchroominfo(roomuid)

	case fedcom.FediTypeNostr:
		ro, err = nostrfetchroominfo(roomuid)

	case fedcom.FediTypeTelegram:
	case fedcom.FediTypeMisskey:

	}

	if err == nil && !gopp.Empty(ro) {
		ro.Feditype = fdtype
		ro.Roomid = roomuid
		// ro.Mtimems =
	}

	return
	// return nil, os.ErrNotExist
}

// name, icon, desc
func FetchUserInfo(fdtype string, useruid string) (uo *FediUser, err error) {
	log.Println(fdtype, useruid)
	err = os.ErrNotExist

	switch fdtype {
	case fedcom.FediTypeMatrix:
		uo, err = msglder.fetchuserinfo(useruid)

	case fedcom.FediTypeNostr:
		uo, err = nostrfetchuserinfo(useruid)

	case fedcom.FediTypeTelegram:
	case fedcom.FediTypeMisskey:

	}

	if err == nil && !gopp.Empty(uo) {
		uo.Feditype = fdtype
		uo.Ident = useruid
	}

	return
	// return nil, os.ErrNotExist
}

// todo config constant
// var nshtcli = nostrht.Newna("wss://relay.nostr.net")

// var nshtcli = nostrht.Newna("wss://nostr-03.dorafactory.org")

// var nshtcli = nostrht.Newna("wss://relay.damus.io")

// const nshtapiurl = "https://fedind.netlify.app/.netlify/functions/api/fedi/nostr/sync4ht"
// const nshtapiurl = "https://fedind.vercel.app/api/v1?rp=/fedi/nostr/sync4ht"
const nshtapiurl = "http://127.0.0.1:8888/api/v1?rp=/fedi/nostr/sync4ht"

var nshtcli = nostrht.Newna("wss://relay.damus.io", nshtapiurl)

func nostrfetchuserinfo(useruid string) (uo *FediUser, err error) {
	cli := nshtcli
	err = cli.Metadata0p(useruid)
	gopp.ErrPrint(err, useruid)
	uo2, err := cli.GetUserpf(useruid)
	log.Printf("%+#v, %v\n", uo2, useruid)

	if err == nil {
		uo = &FediUser{}
		uo.Name = uo2.Username
		uo.Icon = uo2.Picture
		uo.Desc = uo2.About

		if gopp.Empty(uo) {
			uo = nil
			err = os.ErrNotExist
		} else {
			// uo.Ident = useruid
		}
	}

	return
}

func nostrfetchroominfo(useruid string) (uo *RoomsTable, err error) {
	cli := nshtcli
	uo2, err := cli.ListChannelsByEvids(useruid)
	gopp.ErrPrint(err, useruid)
	log.Printf("%+#v, %v\n", uo2, useruid)

	if err == nil {
		uo = &RoomsTable{}
		uo.Roomname = uo2.Name
		uo.Roomico = uo2.Picture
		uo.Roomdesc = uo2.About
		uo.Creator = uo2.Author

		if gopp.Empty(uo) {
			uo = nil
			err = os.ErrNotExist
		} else {
			// uo.Ident = useruid
		}
	}

	return
}

////////////

func (me *MsgLoader) fetchroominfo(roomuid string) (ro *RoomsTable, err error) {
	cli := me.cli

	ro2 := RoomsTable{}
	states, err := cli.State(context.TODO(), matxid.RoomID(roomuid))
	gopp.ErrPrint(err, roomuid)
	log.Printf("%+#v\n", states)
	for kx, vx := range states {
		// log.Println(kx, vx, reflect.TypeOf(vx))
		for k2, v2 := range vx {
			_ = k2
			// log.Println(k2, v2, reflect.TypeOf(v2))
			if v2.Content.Parsed == nil {
				err = v2.Content.ParseRaw(kx)
				gopp.ErrPrint(err, kx, v2.Content)
			}
			if kx == matxevt.StateRoomName {
				ev2 := v2.Content.AsRoomName()
				gopp.AssignNotempty(&ro2.Roomname, ev2.Name)
			} else if kx == matxevt.StateTopic {
				ev2 := v2.Content.AsTopic()
				gopp.AssignNotempty(&ro2.Roomdesc, ev2.Topic)
			} else if kx == matxevt.StateCreate {
				ev2 := v2.Content.AsCreate()
				gopp.AssignNotempty(&ro2.Creator, ev2.Creator.String())
			}
		}
	}
	log.Printf("%+#v, %v\n", ro2, gopp.Empty(ro2))

	// wtf:  M_NOT_FOUND (HTTP 404): Event not found.
	if false && ro2.Roomname == "" {
		var outContent matxevt.RoomNameEventContent
		err = cli.StateEvent(context.TODO(), matxid.RoomID(roomuid), matxevt.StateRoomName, "", &outContent)
		gopp.ErrPrint(err)
		log.Printf("%+#v\n", outContent)
		if err == nil {
			gopp.AssignNotempty(&ro2.Roomname, outContent.Name)
		}
	}
	if false && ro2.Roomdesc == "" {
		var outContent matxevt.TopicEventContent
		err = cli.StateEvent(context.TODO(), matxid.RoomID(roomuid), matxevt.StateTopic, "", &outContent)
		gopp.ErrPrint(err)
		if err == nil {
			log.Printf("%+#v\n", outContent)
			gopp.AssignNotempty(&ro2.Roomico, outContent.Topic)
		}
	}
	if false && ro2.Roomico == "" {
		var outContent matxevt.RoomAvatarEventContent
		err = cli.StateEvent(context.TODO(), matxid.RoomID(roomuid), matxevt.StateRoomAvatar, "", &outContent)
		gopp.ErrPrint(err)
		if err == nil {
			log.Printf("%+#v\n", outContent)
			gopp.AssignNotempty(&ro2.Roomico, outContent.URL.String())
		}

	}

	// log.Printf("%+#v, %v\n", ro2, gopp.Empty(ro2))
	if gopp.Empty(ro2) {
		err = os.ErrNotExist
		return
	} else {
		// ro2.Roomid = roomuid
		// ro2.Feditype = fedcom.FediTypeMatrix
		ro = &ro2
		return ro, nil
	}

	// return nil, nil
}

func (me *MsgLoader) fetchuserinfo(useruid string) (uo *FediUser, err error) {
	cli := me.cli
	userinfo, err := cli.GetProfile(context.TODO(), matxid.UserID(useruid))
	gopp.ErrPrint(err, useruid)
	log.Printf("%+#v\n", userinfo)
	if err != nil {
		return
	}

	uo2 := FediUser{}
	uo2.Name = userinfo.DisplayName
	uo2.Icon = userinfo.AvatarURL.String()

	log.Printf("%+#v, %v\n", uo2, gopp.Empty(uo2))
	if gopp.Empty(uo2) {
		return nil, os.ErrNotExist
	} else {
		uo2.Feditype = fedcom.FediTypeMatrix
		uo2.Ident = useruid
		uo = &uo2
		return
	}

	// return nil, nil
}
