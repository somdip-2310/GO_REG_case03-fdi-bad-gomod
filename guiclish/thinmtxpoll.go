package guiclish

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"reflect"
	"strings"

	// "strings"
	"sync"
	"time"

	spjson "github.com/bitly/go-simplejson"

	// "github.com/envsh/fedind/backend"

	"github.com/envsh/fedind/fedcom"

	// "github.com/chzyer/readline"
	"github.com/kitech/gopp"
	mautx "maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"github.com/nbd-wtf/go-nostr/nip19"
)

var thinmtxruncnter = 0

/*
https://fedind.onrender.com/?thinmtx=1
https://fedind.vercel.app/api/v1?thinmtx=1
https://fedind.netlify.app/.netlify/functions/api?thinmtx=1
*/
// 每隔一分钟loop一次，控制在执行15秒以内
// 底层的syncer执行大概在45秒
// 查询群里的消息，并获取群里的实时消息
func ThinmtxHandler(w http.ResponseWriter, r *http.Request, mtxserver string, mtxusername string, mtxacctk string, ezauth string, matrixchanmap map[string]string) {
	var ch = make(chan error, 8)
	go func() {
		err := thinmtximpl(mtxserver, mtxusername, mtxacctk, ezauth, matrixchanmap)
		ch <- err
	}()

	var err error
	select {
	case <-time.After(1 * time.Second):
	case err = <-ch:

	}
	gopp.ErrPrint(err)
	thinmtxruncnter++
	fmt.Fprintf(w, "thinmtx cnt %d, nowis %s\n", thinmtxruncnter, gopp.TimeToFmt1Now())
}

func NonhttpThinmtxproc(mtxserver string, mtxusername string, mtxacctk string) {
	for cnter := 0; ; cnter++ {
		err := thinmtximpl(mtxserver, mtxusername, mtxacctk, "", mtxchanmap)
		gopp.ErrPrint(err, cnter)
		if gopp.ErrHave(err, "no such host") && gopp.ErrHave(err, "request error:") {
			log.Println("Maybe no network, retry after 15s ...")
			time.Sleep(15 * time.Second)
			continue
		}
		if err != nil {
			break
		}
	}
	log.Println("done")
}

func MatrixEventSetcb(f func(hkt *Hooktaskqst, msgo *Messagestable, isnew bool, hasmore bool) (addok bool)) {
	mtxevtcbfn = f
}
func MatrixRoomSetcb(f func(*RoomsTable) (addok bool)) {
	mtxroomcbfn = f
}

var mtxevtcbfn = func(hkt *Hooktaskqst, msgo *Messagestable, isnew bool, hasmore bool) (addok bool) { return }
var mtxroomcbfn = func(grpo *RoomsTable) (addok bool) { return }
var gmtxcli *mautx.Client // used to sendmsg or get info
var mtxrcvcnt int
var mtxmeuid = ""

func mtxclientnew(srv, usr, acctk string) (*mautx.Client, error) {
	mtxuid := "@" + usr + ":" + srv
	client, err := mautx.NewClient(srv, id.UserID(mtxuid), acctk)
	gopp.ErrPrint(err, srv, usr, acctk)
	return client, err
}

func thinmtximpl(mtxserver string, mtxusername string, mtxacctk string, ezauth string, matrixchanmap map[string]string) error {
	var nowt = time.Now()
	mtxuid := "@" + mtxusername + ":" + mtxserver
	mtxmeuid = mtxuid

	// client, err := mautx.NewClient(mtxserver, id.UserID(mtxuid), mtxacctk)
	client, err := mtxclientnew(mtxserver, mtxusername, mtxacctk)
	gopp.ErrPrint(err, mtxuid, mtxacctk)
	gmtxcli = client
	if err != nil {
		return err
	}

	client.Store = newmtxhtdbsyncstore(ezauth)
	syncer := client.Syncer.(*mautx.DefaultSyncer)
	syncer.OnEventType(event.EventMessage, func(ctx context.Context, evt *event.Event) {
		mtxrcvcnt++
		humants := time.UnixMilli(evt.Timestamp).Format(fedcom.Rfc3339DatemsFmtStr)
		_ = humants
		// log.Println(rcvcnt, evt.ID, lastRoomID, evt.Type, evt.Sender, evt.Timestamp, humants)

		hkt := mtxevent2hooktask(evt)

		if mtxevtcbfn != nil {
			mtxevtcbfn(hkt, nil, true, false)
		}

		//rl.SetPrompt(fmt.Sprintf("%s> ", lastRoomID))
		// log.Info().
		// 	Str("sender", evt.Sender.String()).
		// 	Str("type", evt.Type.String()).
		// 	Str("id", evt.ID.String()).
		// 	Str("body", evt.Content.AsMessage().Body).
		// 	Msg("Received message")
	})

	syncer.OnEventType(event.StateMember, func(ctx context.Context, evt *event.Event) {
		if evt.GetStateKey() == client.UserID.String() && evt.Content.AsMember().Membership == event.MembershipInvite {
			_, err := client.JoinRoomByID(ctx, evt.RoomID)
			gopp.ErrPrint(err, evt)
			if err == nil {
				roomname := matrixchanmap[evt.RoomID.String()]
				log.Println("Joined", roomname, evt.RoomID, evt.ID, evt.Sender, evt.Timestamp)

				hkt := mtxevent2hooktask(evt)
				if mtxevtcbfn != nil {
					mtxevtcbfn(hkt, nil, true, false)
				}

				// rl.SetPrompt(fmt.Sprintf("%s> ", lastRoomID))
				// log.Info().
				// 	Str("room_id", evt.RoomID.String()).
				// 	Str("inviter", evt.Sender.String()).
				// 	Msg("Joined room after invite")
			} else {
				// 	log.Error().Err(err).
				// 		Str("room_id", evt.RoomID.String()).
				// 		Str("inviter", evt.Sender.String()).
				// 		Msg("Failed to join room after invite")
			}
		}
	})

	// cryptoHelper, err := cryptohelper.NewCryptoHelper(client, []byte("meow"), *database)
	// if err != nil {
	// 	panic(err)
	// }

	// You can also store the user/device IDs and access token and put them in the client beforehand instead of using LoginAs.
	//client.UserID = "..."
	//client.DeviceID = "..."
	//client.AccessToken = "..."
	// You don't need to set a device ID in LoginAs because the crypto helper will set it for you if necessary.
	// cryptoHelper.LoginAs = &mautrix.ReqLogin{
	// 	Type:       mautrix.AuthTypePassword,
	// 	Identifier: mautrix.UserIdentifier{Type: mautrix.IdentifierTypeUser, User: *username},
	// 	Password:   *password,
	// }
	// If you want to use multiple clients with the same DB, you should set a distinct database account ID for each one.
	//cryptoHelper.DBAccountID = ""
	// err = cryptoHelper.Init(context.TODO())
	// if err != nil {
	// 	panic(err)
	// }
	// Set the client crypto helper in order to automatically encrypt outgoing messages
	// client.Crypto = cryptoHelper

	// log.Info().Msg("Now running")
	syncCtx, cancelSync := context.WithCancel(context.Background())
	var syncStopWait sync.WaitGroup
	syncStopWait.Add(1)

	var syncthch = make(chan error, 1)
	syncerproc := func() {
		var nowt = time.Now()
		log.Println("Begin syncing matrix event...", mtxusername, mtxserver)
		err := client.SyncWithContext(syncCtx)
		gopp.ErrPrint(err, mtxusername, mtxserver, time.Since(nowt))
		defer syncStopWait.Done()
		if err != nil && !errors.Is(err, context.Canceled) {
			// panic(err)
			syncthch <- err
		}
	}
	go syncerproc()

	for {
		// 2、3、5、7、11、13、17、19、23、29、31、37、41、43、47、53、59、61、67、71、73、79、83、89、97
		err = nil
		select {
		case <-time.After(57 * time.Second):
		case err = <-syncthch:
			// log.Println(err, "whattttodo...")
		}
		// gopp.ErrPrint(err, mtxrcvcnt, mtxusername, mtxserver)
		if err != nil {
			break
		}
		if true {
			break
		}
	}
	cancelSync()
	syncStopWait.Wait()
	// err = cryptoHelper.Close()
	// if err != nil {
	// 	log.Error().Err(err).Msg("Error closing database")
	// }

	log.Println("mtxsync... done", err == nil, mtxrcvcnt, thinmtxruncnter, time.Since(nowt))
	return err
}

// todo replace with backend.Mtxevent2hooktask
func mtxevent2hooktask(evt *event.Event) *Hooktaskqst {
	hkt := &Hooktaskqst{}
	hki := &Hookinfost{}
	hkt.Hki = hki
	bdata, err := json.Marshal(evt)
	gopp.ErrPrint(err, evt.ID, evt.Type, evt.Sender)
	hkt.data = bdata

	humants := time.UnixMilli(evt.Timestamp).Format(fedcom.Rfc3339DatemsFmtStr)
	_ = humants

	hki.Feditype = fedcom.FediTypeMatrix
	hki.Eventid = evt.ID.String()
	hki.Srcid = hki.Eventid
	hki.Seenuser = evt.Sender.String()
	hki.Userident = evt.Sender.String()
	hki.Channel = evt.RoomID.String()
	hki.Ctimems = evt.Timestamp
	hki.Mtimems = evt.Timestamp
	hki.Channame = mtxchanmap[hki.Channel]
	hki.Redacts = string(evt.Redacts)
	// hki.Tags =
	// hki.Title =
	if evt.Unsigned.ReplacesState.String() != "" {
		hki.Editing = true
		hki.Eventid = evt.Unsigned.ReplacesState.String()
		log.Println("Edting msg...", evt.ID, "=>", evt.Unsigned.ReplacesState, evt.Unsigned.Relations)
	}

	hki.Msgtype = evt.Type.String()
	gopp.AssignNotempty(&hki.Me, mtxmeuid, msglder.cli.UserID.String())

	switch evt.Type {
	case event.EventMessage:
		msgo := evt.Content.AsMessage()
		hki.Content = msgo.Body // sometimes empty
		hki.Msgfmt = string(msgo.Format)

		uo, err := msgo.URL.Parse()
		gopp.ErrPrint(err, msgo.Body)
		if err == nil && !uo.IsEmpty() {
			hki.Picurls = append(hki.Picurls, uo.String())
		}

		// 为什么总是在Raw里面
		log.Println(msgo.Body, msgo.URL, msgo.Info, evt.Content.Raw)
		if msgo.Body == "" && evt.Content.Raw["body"] != nil {
			hki.Content = fmt.Sprintf("%v", evt.Content.Raw["body"])
			utmp := evt.Content.Raw["url"]
			if utmp != nil && utmp.(string) != "" {
				hki.Picurls = append(hki.Picurls, utmp.(string))
			}
		}

	case event.StateMember:
		mb := evt.Content.AsMember() // .Membership == event.MembershipInvite
		// evt.Content.AsMember().Membership == event.MembershipInvite
		hki.Content = fmt.Sprintf("mc %v %v %v", evt.Type, mb.Membership, evt.Sender)

	case event.AccountDataDirectChats:
		msgo := evt.Content.AsDirectChats()
		log.Println(msgo, evt.Content)
		hki.Content = fmt.Sprintf("%v", evt.Content.Raw)

	default:
		log.Println("notimpl evty", evt.Type, evt.ID)
		return nil
	}

	// gopp.ZeroPrint(hki.channame, hki.channel, hki.seenuser, gopp.SubStr(hki.content, 56))
	gopp.ZeroPrint(hki.Content, hki.Channel, hki.Channame, hki.Seenuser, evt.Type, evt.Content, "...", evt.Content.Parsed, reflect.TypeOf(evt.Content.Parsed), "...", reflect.TypeOf(evt.Content.VeryRaw), evt.Content.VeryRaw)
	if hki.Content == "" {
		hki.Content = fmt.Sprintf("TODO wtf nobody, maybe deleted message [123 125], chan %s %s, user %s, type %v, veryraw %v",
			hki.Channel, hki.Channame, hki.Seenuser, evt.Type, evt.Content.VeryRaw)
		// below got nothing, just ccpasred.Body=nil
		// ccpasred := evt.Content.Parsed.(*event.MessageEventContent)
		// log.Println(ccpasred.Body, ccpasred.Info, ccpasred.Format, ccpasred.FormattedBody)
	}
	// todo files
	// todo edit???

	// rc, err := savedbhooktask(&hkt, ezauth)
	// gopp.ErrPrint(err, rc)

	return hkt
}

// todo replace with backend.Mtxevent2hooktask
func Msgtbl2hooktask(evt *Messagestable) *Hooktaskqst {
	hkt := &Hooktaskqst{}
	hki := &Hookinfost{}
	hkt.Hki = hki
	bdata, err := json.Marshal(evt)
	gopp.ErrPrint(err, evt.Eventid, evt.Msgtype, evt.Sender)
	hkt.data = bdata

	humants := time.UnixMilli(evt.Mtimems).Format(fedcom.Rfc3339DatemsFmtStr)
	_ = humants

	// hki.Feditype = fedcom.FediTypeMatrix
	hki.Feditype = evt.Feditype
	hki.Eventid = evt.Eventid
	hki.Srcid = hki.Eventid
	hki.Seenuser = evt.Username
	hki.Userident = evt.Sender
	hki.Channel = evt.Roomid
	hki.Ctimems = evt.Ctimems
	hki.Mtimems = evt.Mtimems
	hki.Channame = evt.Roomname
	gopp.AssignNotempty(&hki.Channame, mtxchanmap[hki.Channel])
	hki.Title = evt.Title
	hki.Tags = evt.Tags

	gopp.AssignNotempty(&hki.Me, mtxmeuid, msglder.cli.UserID.String())
	hki.Msgtype = evt.Msgtype
	// hki.Eventype = evt.Msgtype
	hki.Sendty = evt.Sendty
	hki.Tmzone = evt.Tmzone

	hki.Content = evt.Content
	hki.Msgfmt = evt.Msgfmt
	if evt.Picurls != "" && strings.TrimSpace(evt.Picurls) != "" {
		hki.Picurls = strings.Split(evt.Picurls, ",")
	}

	if false && strings.Contains(evt.Sender, "me:me") {
		log.Printf("%+v\n", evt)
		log.Println(hki.Userident, hki.Seenuser)
		log.Printf("%+v\n", gopp.ToStr(hki, 1))
	}

	// gopp.ZeroPrint(hki.channame, hki.channel, hki.seenuser, gopp.SubStr(hki.content, 56))
	gopp.ZeroPrint(hki.Content, hki.Channel, hki.Channame, hki.Seenuser)
	if hki.Content == "" {
		hki.Content = fmt.Sprintf("TODO wtf nobody, maybe deleted message [123 125], chan %s %s, user %s, type %v, veryraw %v",
			hki.Channel, hki.Channame, hki.Seenuser, evt.Msgtype)
		// below got nothing, just ccpasred.Body=nil
		// ccpasred := evt.Content.Parsed.(*event.MessageEventContent)
		// log.Println(ccpasred.Body, ccpasred.Info, ccpasred.Format, ccpasred.FormattedBody)
	}
	// todo files
	// todo edit???

	// rc, err := savedbhooktask(&hkt, ezauth)
	// gopp.ErrPrint(err, rc)

	return hkt
}

// //////////
type mtxhtdbsyncstore struct {
	ezauth string
}

func newmtxhtdbsyncstore(ezauth string) *mtxhtdbsyncstore {
	return &mtxhtdbsyncstore{ezauth: ezauth}
}

const mtxhtdbsyncstatepfx = "thinmtxsyncstate."

func (s *mtxhtdbsyncstore) LoadFilterID(ctx context.Context, userID id.UserID) (string, error) {
	keyname := fmt.Sprintf("userid.%s", userID.String())
	valuen, err := locsto.Getcfg(keyname, mtxhtdbsyncstatepfx)
	if err == os.ErrNotExist {
		return "", nil
	}
	gopp.ErrPrint(err, keyname)
	// log.Println("filterid", keyname, valuen)
	return valuen, err

	var sql = "select * from configs where disabled=0 and name=\"%suserid.%s\" limit 1"
	sql = fmt.Sprintf(sql, mtxhtdbsyncstatepfx, userID.String())
	resp, err := locsto.db.Query(sql)
	gopp.ErrPrint(err, sql)
	if err != nil {
		return "", err
	}
	var key string
	var value string
	for resp.Next() {
		err = resp.Scan(&key, &value)
		gopp.ErrPrint(err)
		break
	}
	log.Println("value=", key, "/", value)
	return value, nil
	// resp, err := HttpDBQuery(s.ezauth, sql)
	// gopp.ErrPrint(err, sql, resp)
	// if err != nil {
	// 	return "", err
	// }
	// if len(resp.Get("rows").MustArray()) != 1 {
	// 	return "", nil
	// 	// return "", os.ErrNotExist
	// }
	// return resp.Get("rows").GetIndex(0).Get("value").MustString(), nil
	// return "", nil
}

func (s *mtxhtdbsyncstore) LoadNextBatch(ctx context.Context, userID id.UserID) (string, error) {
	keyname := fmt.Sprintf("nextbatch.%s", userID.String())
	valuen, err := locsto.Getcfg(keyname, mtxhtdbsyncstatepfx)
	if err == os.ErrNotExist {
		return "", nil
	}
	gopp.ErrPrint(err, keyname)
	// log.Println("nextbatch", keyname, valuen)
	return valuen, err

	var sql = "select * from configs where disabled=0 and name=\"%snextbatch.%s\" limit 1"
	sql = fmt.Sprintf(sql, mtxhtdbsyncstatepfx, userID.String())
	resp, err := locsto.db.Query(sql)
	gopp.ErrPrint(err, sql)
	if err != nil {
		return "", err
	}
	var key string
	var value string
	for resp.Next() {
		err = resp.Scan(&key, &value)
		gopp.ErrPrint(err)
		break
	}
	log.Println("value=", key, "/", value)
	return value, nil
	// resp, err := HttpDBQuery(s.ezauth, sql)
	// gopp.ErrPrint(err, sql, resp)
	// if err != nil {
	// 	return "", err
	// }
	// if len(resp.Get("rows").MustArray()) != 1 {
	// 	return "", nil
	// 	// return "", os.ErrNotExist
	// }
	// return resp.Get("rows").GetIndex(0).Get("value").MustString(), nil
	// return "", nil
}
func (s *mtxhtdbsyncstore) SaveFilterID(ctx context.Context, userID id.UserID, filterID string) error {
	keyname := fmt.Sprintf("userid.%s", userID.String())
	err := locsto.Addsetcfg(keyname, filterID, mtxhtdbsyncstatepfx)
	gopp.ErrPrint(err, keyname)
	return err

	// 这已经是sqlite语法了
	var sql = "insert into configs (name,value,appname,mtimems) values (\"%suserid.%s\", \"%s\", \"%s\", %d) ON CONFLICT(name) DO UPDATE SET value=\"%s\",mtimems=%d"
	sql = fmt.Sprintf(sql, mtxhtdbsyncstatepfx, userID.String(), filterID, mtxhtdbsyncstatepfx, time.Now().UnixMilli(), filterID, time.Now().UnixMilli())
	log.Println(userID, filterID, sql)
	resp, err := locsto.db.Exec(sql)
	gopp.ErrPrint(err, sql)
	log.Println(resp)

	// resp, err := HttpDBQuery(s.ezauth, sql)
	// gopp.ErrPrint(err, sql, resp)
	return err
	// return nil
}
func (s *mtxhtdbsyncstore) SaveNextBatch(ctx context.Context, userID id.UserID, nextBatchToken string) error {
	keyname := fmt.Sprintf("nextbatch.%s", userID.String())
	err := locsto.Addsetcfg(keyname, nextBatchToken, mtxhtdbsyncstatepfx)
	gopp.ErrPrint(err, keyname)
	return err

	// 这已经是sqlite语法了
	var sql = "insert into configs (name,value,appname,mtimems) values (\"%snextbatch.%s\", \"%s\", \"%s\",%d) ON CONFLICT(name) DO UPDATE SET value=\"%s\",mtimems=%d"
	sql = fmt.Sprintf(sql, mtxhtdbsyncstatepfx, userID.String(), nextBatchToken, mtxhtdbsyncstatepfx, time.Now().UnixMilli(), nextBatchToken, time.Now().UnixMilli())
	log.Println(userID, nextBatchToken, sql)
	resp, err := locsto.db.Exec(sql)
	gopp.ErrPrint(err)
	log.Println(resp)

	// resp, err := HttpDBQuery(s.ezauth, sql)
	// gopp.ErrPrint(err, sql, resp)
	return err
	// return nil
}

// ////////////////
type Hooktaskqst struct {
	data   []byte
	err    error
	jso    *spjson.Json
	xmlo   any // todo
	ctime  time.Time
	req    *http.Request
	Hki    *Hookinfost
	cmdret cmdrespst
}

type cmdrespst struct {
	err    error
	code   int
	errmsg string
	rawtxt string

	text          string
	files1        []string
	files2        []string // backup
	files3        []string // backup
	mimes         []string
	sizes         []int
	widthxheights []string
}

type Hookinfost struct {
	fedcom.FediRecord
	// Videourls []string

	syncbatch string

	Dtime   string
	Sendty  int // 0 接收, 1 sending, 2 sent, 3 error, 4 draft
	Senderr error
	Msgopty int    // 0 接收，1 new, 2 edit, 3 newedit
	Msglang string // maybe move to FediRecord
	Tags    string // comma seperated, maybe move to FediRecord

	// Tmzone  int    // maybe move to FediRecord
	Trcontent string // translated
}

func NostrEncPubkey(hexpk string) string {
	if strings.IndexAny(hexpk, "@.:") >= 0 {
		return hexpk
	}
	encpk, err := nip19.EncodePublicKey(hexpk)
	gopp.ErrPrint(err, hexpk)
	// log.Println(me.Pubkey, encpk)
	return encpk
}

func NostrEncEventid(hexpk string, short bool) string {
	if len(hexpk) == 0 || strings.IndexAny(hexpk, "@.:") >= 0 {
		return hexpk
	}
	if len(hexpk) != 64 {
		return hexpk
	}
	encpk, err := nip19.EncodeEvent(hexpk, nil, "")
	gopp.ErrPrint(err, hexpk)
	if err != nil {
		return hexpk
	}
	// log.Println(me.Pubkey, encpk)
	if short {
		encpk = strings.Replace(encpk, "nevent", "nevt", 1)
	}
	return encpk
}

func (me *Hookinfost) Data(name string) any {
	var rv any

	// log.Println(me)
	var vx = reflect.ValueOf(me)
	fieldx := vx.Elem().FieldByName(name)
	// log.Println(name, fieldx)
	// 虚拟字段
	if !fieldx.IsValid() {
		switch name {
		case "Dtime":
			rv = "0s0ms"
		case "Mtimemsui":
			rv = TimemsToHhmm(me.Mtimems - int64(me.Tmzone*1000) + uitmzone)
		case "Mtimemsuitip":
			rv = gopp.TimeToFmt1(time.UnixMilli(me.Mtimems - int64(me.Tmzone*1000) + uitmzone))
		case "Roomname":
			rv = me.Channame
			if me.Feditype == fedcom.FediTypeNostr {
				// encpk := NostrEncEventid(me.Channame)
				encpk := me.Channame
				rv = encpk
				rv = gopp.StrElideMid(encpk, 12)
			}
		case "Roomid":
			rv = me.Channel
			if me.Feditype == fedcom.FediTypeNostr {
				if me.Msgtype == "1" {
					// it's should no channel'
				}
				encpk := NostrEncEventid(me.Channel, true)
				rv = encpk
				rv = gopp.StrElideMid(encpk, 12)
			}
		case "Sender":
			rv = me.Userident
			if me.Feditype == fedcom.FediTypeNostr {
				encpk := NostrEncPubkey(me.Userident)
				rv = encpk
				// rv = gopp.StrElideMid(encpk, 16)
			}
		case "SenderElide":
			rv = me.Userident
			if me.Feditype == fedcom.FediTypeNostr {
				encpk := NostrEncPubkey(me.Userident)
				rv = encpk
				rv = gopp.StrElideMid(encpk, 16)
			}
		case "Seenuser":
			rv = me.Seenuser
			if me.Feditype == fedcom.FediTypeNostr && len(me.Seenuser) == 64 {
				encpk := NostrEncPubkey(me.Seenuser)
				rv = gopp.StrElideMid(encpk, 16)
			}

		case "Msgtopline":
			rv = fmt.Sprintf("<span>%s</span><span>%s</span><span>%s</span><span>%s</span>", me.Userident, me.Channame, me.Channel, TimemsToHhmm(me.Mtimems))
		case "Msgbtmline":
			rv = fmt.Sprintf("<span>%s</span><span>%s</span><span>%s</span>", "fedisite link", me.Eventid, "0s0ms")

		case "Msgmd2html":

		case "Feditype":
			rv = me.Feditype

		case "Fedisite":
			rv = me.Fedisite

		case "Sendty": // 0 接收, 1 sending, 2 sent, 3 error
			rv = me.Sendty

		case "Msgtype":
			rv = gopp.IfElse2(me.Msgtype != "", me.Msgtype, "nonemt")

		// case "Msglang":

		case "Myacc":
			rv = me.Me

		// todo 需要处理带有链接，图片，html标签的情况！！！
		case "Msgtraned":
			rv = me.Content
			nowt := time.Now()
			barecc := StripRichLabels(me.Content)
			lang := LangDetect(barecc)
			val := fmt.Sprintf("%v(%v)", lang, time.Since(nowt))
			if lang == "English" {
				val = tranbywudao(me.Content)
				val = fmt.Sprintf("%v(%v)", val, time.Since(nowt))
				rv = val
			}

		default:
			rv = name + " hinf404"
		}
	} else {
		// log.Println(fieldx)
		switch name {
		case "Content":
			// 特殊格式化UI
			tv := "　　　" + me.Content
			if me.Feditype == fedcom.FediTypeNostr {
				if me.Msgtype == "5" {
					tv = "　　　" + "Deleted " + me.Srcid
				}
			} else if me.Feditype == fedcom.FediTypeMatrix {
				if strings.Contains(me.Content, "maybe deleted message [123 125]") {
					tv = "　　　" + "Deleted " + me.Srcid
				}
			}
			// 显示换行
			if tv != "" && len(me.Picurls) > 0 {
				tv += "\n<br/>"
			}
			for i, picurl := range me.Picurls {
				if picurl == "" {
					continue
				}
				if strings.HasPrefix(picurl, "mxc://") {
					// log.Println("need convert mxc2http", picurl)
					picurl = MatrixMxcToHttp(picurl)
				}

				if me.Feditype == fedcom.FediTypeMatrix {
					// todo thumbnail???
					// todo scaleup
					ccval := fmt.Sprintf("pic%d <img src='%s' width=90/>", i, picurl)
					log.Println(ccval)
					tv = tv + ccval
				}
			}

			rv = tv

		case "Mtimems":
			return me.Mtimems - int64(me.Tmzone*1000) + uitmzone
		case "Msglang":
			rv = "en?zh?"
			// nowt := time.Now()
			barecc := StripRichLabels(me.Content)
			val := LangDetect(barecc)
			// val = fmt.Sprintf("%v(%v)", val, time.Since(nowt))
			rv = val
		case "Picurls":
			var newurls []string
			for i, picurl := range me.Picurls {
				_ = i
				if picurl == "" {
					continue
				}
				if strings.HasPrefix(picurl, "mxc://") {
					// log.Println("need convert mxc2http", picurl)
					picurl = MatrixMxcToHttp(picurl)
				}
				newurls = append(newurls, picurl)
			}
			rv = strings.Join(newurls, ",")

		default:
			rv = fieldx.Interface()
		}
	}

	return rv
	// return fmt.Sprintf("tstddd %d(%s)", me.seq, name)
}
func (me *Hookinfost) DedupKey() string {
	return me.Eventid
	// return fmt.Sprintf("%d", me.seq)
}
func (me *Hookinfost) OrderKey() int64 {
	return me.Mtimems
	// return int64(me.seq)
}

func MatrixMxcToHttp(mxcurl string) string {
	var noproto = mxcurl[len("mxc://"):]
	var hturl = "https://matrix.org/_matrix/media/r0/download/" + noproto
	hturl = "https://bolha.chat/_matrix/media/r0/download/" + noproto
	return hturl
}

// fill time
func HookinfoSendNew(msg, roomid string) *Hookinfost {
	nowt := time.Now()
	hki := &Hookinfost{}
	_, hki.Tmzone = nowt.Zone()
	hki.Ctimems = nowt.UnixMilli()
	// it's same nowt.UnixMilli() == nowu.UnixMilli()
	// log.Println(nowt.UnixMilli(), nowu.UnixMilli(), gopp.Retn(nowt.Zone()))
	hki.Mtimems = hki.Ctimems

	hki.Content = msg
	hki.Channel = roomid
	hki.Sendty = SendtySending
	hki.Dtime = "0s0ms"
	hki.Msgtype = "m.room.message"
	hki.Msgfmt = "markdown"

	return hki
}

func (hki *Hookinfost) ExtractRoomItem() *RoomsTable {
	romrec := &RoomsTable{}
	romrec.Feditype = hki.Feditype
	romrec.Fedisite = hki.Fedisite
	romrec.Roomid = hki.Channel
	romrec.Roomname = hki.Channame
	romrec.Ctimems = hki.Ctimems
	romrec.Mtimems = hki.Mtimems
	romrec.Creator = hki.Userident
	if hki.Channame == "" {
		romrec.Roomname = hki.Channel
	}
	if romrec.Feditype == "" {
		log.Printf("%+#v\n", hki)
	}
	return romrec
}

func (hki *Hookinfost) memlen() int {
	n := gopp.CalcMemlen(hki)
	return n
}
