package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	spjson "github.com/bitly/go-simplejson"
	"github.com/chzyer/readline"
	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
	"maunium.net/go/mautrix"
	mautx "maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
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

func thinmtximpl(mtxserver string, mtxusername string, mtxacctk string, ezauth string, matrixchanmap map[string]string) error {
	var nowt = time.Now()
	mtxuid := "@" + mtxusername + ":" + mtxserver
	mtxcli, err := mautx.NewClient(mtxserver, id.UserID(mtxuid), mtxacctk)

	gopp.ErrPrint(err, mtxcli, mtxacctk)
	var client = mtxcli
	rl, err := readline.New("[no room]> ")
	if err != nil {
		panic(err)
	}
	defer rl.Close()

	var lastRoomID id.RoomID
	var rcvcnt int

	client.Store = newmtxhtdbsyncstore(ezauth)
	syncer := client.Syncer.(*mautrix.DefaultSyncer)
	syncer.OnEventType(event.EventMessage, func(ctx context.Context, evt *event.Event) {
		lastRoomID = evt.RoomID
		rcvcnt++
		humants := time.UnixMilli(evt.Timestamp).Format(fedcom.Rfc3339DatemsFmtStr)
		log.Println(rcvcnt, evt.ID, lastRoomID, evt.Type, evt.Sender, evt.Timestamp, humants)

		hkt := Mtxevent2hooktask(evt, matrixchanmap)
		hki := hkt.Hki
		gopp.ZeroPrint(hki.Channame, hki.Channel, hki.Content)
		// todo files
		// todo edit???

		if fedcom.IsBloatContent(hki.Content) {
			// log.Println("Skip bloat line", hki.DbgStrs())
			return
		}
		// lookup unvid
		hki.Unvid = FediMsgGetUnvid(hki.Content)
		gopp.TruePrint(hki.Unvid == 0, "cannot get mydbid/unvid", hki.Unvid, hki.Channame, gopp.SubStr(hki.Content, -66))
		hki.Forward = hki.Unvid == 0 && !strings.HasSuffix(hki.Content, fedcom.FediNohookfwd)

		hki.Content = SlkMsgTomd(hki.Content)

		// try lookup fediid by idmapkv
		idmapkey := fmt.Sprintf("%s.%s", fedcom.FediTypeMatrix, fedcom.Md5str(hki.Content))
		err = Cfkv().Put(idmapkey, hki.Srcid, fedcom.HookxpItemExpire)
		gopp.ErrPrint(err, idmapkey, hki.DbgStrs())
		if true {
			idmapkey2 := fmt.Sprintf("%s.%s", fedcom.FediTypeSlack, fedcom.Md5str(hki.Content))
			slkid, err := Cfkv().Get(idmapkey2)
			gopp.ErrPrint(err, idmapkey2, hki.DbgStrs())
			gopp.TruePrint(true, "got idmapkv slkid???", slkid != "", slkid, idmapkey2, idmapkey)
		}
		if true {
			idmapkey2 := fmt.Sprintf("%s.%s", fedcom.FediTypeMisskey, fedcom.Md5str(hki.Content))
			mskyid, err := Cfkv().Get(idmapkey2)
			gopp.ErrPrint(err, idmapkey2, hki.DbgStrs())
			gopp.TruePrint(true, "got idmapkv mskyid???", mskyid != "", mskyid, idmapkey2, idmapkey)
		}

		needinsnew := true
		slackid := ""
		// try lookup fediid by similary
		if true && IsMsgFromSlack(hki.Userident) {
			rcs := FediMsgMapBySimilary(hki.Content, fedcom.FediTypeSlack, time.UnixMilli(evt.Timestamp))
			rc, cv := FediMsgSimilaryResolve(rcs)
			if len(rc) > 0 && cv == 1.0 {
				gopp.Infop("must got", cv, fedcom.FediTypeSlack, rc, hki.DbgStrs())
				needinsnew = false
				slackid = rc
			} else if len(rc) > 0 && cv > 0.8 {
				gopp.Infop("maybe got", cv, fedcom.FediTypeSlack, rc, hki.DbgStrs())
			} else {
				// nothing
			}
		}

		// try lookup fediid by md5val
		if true || IsMsgFromSlack(hki.Userident) {
			// try get slack uniqid
			md5val := fedcom.Md5str(hki.Content)
			var sql = "select * from messages where feditype='%s' and  md5val='%s' and ctime>%d order by id desc limit 3"
			sql = fmt.Sprintf(sql, fedcom.FediTypeSlack, md5val, hki.Ctimems-60*1000)

			jso, err := HttpDBExecFull("prepare", sql, nil, nil, ezauth)
			gopp.ErrPrint(err, sql, md5val)
			if err == nil && jso.Get("errno").MustInt() == 0 && len(jso.Get("rows").MustArray()) > 0 {
				rows := jso.Get("rows")
				row := rows.GetIndex(0)
				slackid = row.Get(fedcom.FediTypeSlack + "id").MustString()
				needinsnew = slackid == ""
			} else if err == nil {
				log.Println("not found", sql, md5val)
			}
		}

		var joplinid = joplinnewid()
		hki.Joplinid = joplinid
		if needinsnew {
			rc, err := Savedbhooktask(hkt, ezauth)
			gopp.ErrPrint(err, rc)
		}

		var joplinchanmap = envcfg.JoplinChanmap

		var joplinchanid = joplinchanmap[hki.Channame]
		var jplcontent = hki.Content + "\n\n" +
			fmt.Sprintf("user: %s\nmatrixid: %s\njoplinid: %s\nslackid: %s\n\n", hki.Seenuser, hki.Srcid, joplinid, slackid)
		joplinid, joplinbody := JoplinNewNote(jplcontent, joplinchanid, joplinid, time.UnixMilli(evt.Timestamp))
		err = JoplinS3storePut(ezauth, joplinid, joplinbody)
		gopp.ErrPrint(err, hki.Channame, joplinchanid, joplinchanid, gopp.SubStr(hki.Content, 56))

		if needinsnew {
			go NlyPostJsonProc("/dbreplicacond", map[string]any{"table": "messages", "cond": fmt.Sprintf("feditype='%s' and %sid='%s'", hki.Feditype, hki.Feditype, hki.Srcid)}, url.Values{"ezauth": []string{ezauth}})
		} else {
			// set `Title` = CASE WHEN `Title`='' or `Title` IS NULL THEN '$title' END,
			var sql = "update messages set matrixid='%s', joplinid='%s', ctformat='%s' where feditype='%s' and %sid='%s' limit 3"
			sql = fmt.Sprintf(sql, hki.Srcid, joplinid, hki.Msgfmt, fedcom.FediTypeSlack, fedcom.FediTypeSlack, slackid)
			resp, err := HttpDBQuery(ezauth, sql)
			gopp.ErrPrint(err, sql, resp != nil)
			if err == nil && resp.Get("rowcnt").MustInt() != 1 {
				log.Println("maybe wrong logic", resp.Get("rowcnt"), sql)
			}

			go NlyPostJsonProc("/dbreplicacond", map[string]any{"table": "messages", "cond": fmt.Sprintf("feditype='%s' and %sid='%s'", fedcom.FediTypeSlack, fedcom.FediTypeSlack, slackid)}, url.Values{"ezauth": []string{ezauth}})
		}

		if true { //发起idmapkv任务进入队列
			idmapkey := fmt.Sprintf("idmapkv.%s", fedcom.Md5str(hki.Content))
			// dryrun now, params not enough
			value := map[string]any{"id": evt.ID, "ts": evt.Timestamp}
			err = JobQ().Enqueuex(idmapkey, value, fedcom.HookxpItemExpire, rand.Int()%7+1)
			gopp.ErrPrint(err, idmapkey, evt.ID)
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
			if err == nil {
				lastRoomID = evt.RoomID
				log.Println(evt.ID, evt.Sender, evt.Timestamp)
				// rl.SetPrompt(fmt.Sprintf("%s> ", lastRoomID))
				// log.Info().
				// 	Str("room_id", evt.RoomID.String()).
				// 	Str("inviter", evt.Sender.String()).
				// 	Msg("Joined room after invite")
			} else {
				log.Println(err, evt)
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

	go func() {
		err = client.SyncWithContext(syncCtx)
		defer syncStopWait.Done()
		if err != nil && !errors.Is(err, context.Canceled) {
			// panic(err)
			gopp.ErrPrint(err, thinmtxruncnter)
		}
	}()

	for {
		// 2、3、5、7、11、13、17、19、23、29、31、37、41、43、47、53、59、61、67、71、73、79、83、89、97
		time.Sleep(57 * time.Second)

		if true {
			break
		}
		if false {
			line, err := rl.Readline()
			if err != nil { // io.EOF
				break
			}

			if lastRoomID == "" {
				// log.Error().Msg("Wait for an incoming message before sending messages")
				log.Println("Wait for an incoming message before sending messages")
				continue
			}
			resp, err := client.SendText(context.TODO(), lastRoomID, line)
			if err != nil {
				// log.Error().Err(err).Msg("Failed to send event")
				log.Println(err, "Failed to send event")
			} else {
				// log.Info().Str("event_id", resp.EventID.String()).Msg("Event sent")
				log.Println("event_id", resp.EventID.String(), "Event sent")
			}
		}
	}
	cancelSync()
	syncStopWait.Wait()
	// err = cryptoHelper.Close()
	// if err != nil {
	// 	log.Error().Err(err).Msg("Error closing database")
	// }

	// log.Println("mtxsync... done", rcvcnt, thinmtxruncnter, time.Since(nowt))
	// Cdlog("mtxsync... done", rcvcnt, thinmtxruncnter, time.Since(nowt))
	gopp.TruePrint(true, "mtxsync... done", mtxuid, "rcvcnt", rcvcnt, "runcnt", thinmtxruncnter, time.Since(nowt))

	return nil
}

type mtxhtdbsyncstore struct {
	ezauth string
}

func newmtxhtdbsyncstore(ezauth string) *mtxhtdbsyncstore {
	return &mtxhtdbsyncstore{ezauth: ezauth}
}

var mtxhtdbsyncstatepfx = "thinmtxsyncstate."

func (s *mtxhtdbsyncstore) LoadFilterID(ctx context.Context, userID id.UserID) (string, error) {
	var sql = "select * from configs where disabled=0 and name=\"%suserid.%s\" limit 1"
	sql = fmt.Sprintf(sql, mtxhtdbsyncstatepfx, userID.String())
	resp, err := HttpDBQuery(s.ezauth, sql)
	gopp.ErrPrint(err, sql, resp)
	if err != nil {
		return "", err
	}
	if len(resp.Get("rows").MustArray()) != 1 {
		return "", nil
		// return "", os.ErrNotExist
	}
	return resp.Get("rows").GetIndex(0).Get("value").MustString(), nil
}
func (s *mtxhtdbsyncstore) LoadNextBatch(ctx context.Context, userID id.UserID) (string, error) {
	var sql = "select * from configs where disabled=0 and name=\"%snextbatch.%s\" limit 1"
	sql = fmt.Sprintf(sql, mtxhtdbsyncstatepfx, userID.String())
	resp, err := HttpDBQuery(s.ezauth, sql)
	gopp.ErrPrint(err, sql, resp)
	if err != nil {
		return "", err
	}
	if len(resp.Get("rows").MustArray()) != 1 {
		return "", nil
		// return "", os.ErrNotExist
	}
	return resp.Get("rows").GetIndex(0).Get("value").MustString(), nil
}
func (s *mtxhtdbsyncstore) SaveFilterID(ctx context.Context, userID id.UserID, filterID string) error {
	var sql = "insert into configs (name,value,appname,mtimems) values (\"%suserid.%s\", \"%s\", \"%s\", %d) ON DUPLICATE KEY update value=\"%s\",mtimems=%d"
	sql = fmt.Sprintf(sql, mtxhtdbsyncstatepfx, userID.String(), filterID, mtxhtdbsyncstatepfx, time.Now().UnixMilli(), filterID, time.Now().UnixMilli())
	// log.Println(userID, filterID, sql)
	resp, err := HttpDBQuery(s.ezauth, sql)
	gopp.ErrPrint(err, sql, resp)
	return err
}
func (s *mtxhtdbsyncstore) SaveNextBatch(ctx context.Context, userID id.UserID, nextBatchToken string) error {
	var sql = "insert into configs (name,value,appname,mtimems) values (\"%snextbatch.%s\", \"%s\", \"%s\",%d) ON DUPLICATE KEY update value=\"%s\",mtimems=%d"
	sql = fmt.Sprintf(sql, mtxhtdbsyncstatepfx, userID.String(), nextBatchToken, mtxhtdbsyncstatepfx, time.Now().UnixMilli(), nextBatchToken, time.Now().UnixMilli())
	// log.Println(userID, nextBatchToken, sql)
	resp, err := HttpDBQuery(s.ezauth, sql)
	gopp.ErrPrint(err, sql, resp)
	return err
}

///////////////

func FediMsgSimilaryResolve(m map[string]float64) (string, float64) {
	if len(m) == 0 {
		return "", 0
	}
	for k, v := range m {
		if v == 1.0 {
			return k, v
		}
	}

	var res string
	ids := gopp.MapKeys(m)
	// desc order
	slices.SortFunc(ids, func(a, b string) int {
		va := m[a]
		vb := m[b]
		if va < vb {
			return 1
		} else if va > vb {
			return -1
		} else {
			return 0
		}
	})

	rc := ids[0]
	cv := m[rc]
	if cv > 0.8 {
		// gopp.Debugp("maybe found", rc, cv, len(m))
	}
	res = rc
	return res, cv
}

func FediMsgMapBySimilary(cc string, feditype string, msgtm time.Time) map[string]float64 {
	res := map[string]float64{}

	resp, err := HtdbLoadSomeLatest(feditype, msgtm)
	gopp.ErrPrint(err, feditype, msgtm, cc)
	if err == nil {
		maybecnt := 0
		for i := 0; i < len(resp.MustArray()); i++ {
			row := resp.GetIndex(i)
			v := FediMsgSimilary(cc, row.Get("content").MustString())
			if v == 1.0 {
				res = map[string]float64{row.Get("fediid").MustString(): v}
				break
			}
			if v > fedcom.FediMsgSimilaryVal {
				maybecnt++
			}
			if v > 0.5 {
				res[row.Get("fediid").MustString()] = v
				mtimems := row.Get("mtime").MustInt64()
				gopp.Debugp(i, maybecnt, v, feditype, cc, row.Get("content").MustString(), msgtm.Sub(time.UnixMilli(mtimems)))
			}
		}
	}
	return res
}

func HtdbLoadSomeLatest(feditype string, msgtm time.Time) (*spjson.Json, error) {
	// var nowt = time.Now()
	var sql = "select id, %sid as fediid, content, mtime from messages where feditype='%s' and mtime>%d and mtime<%d order by id desc limit 5"
	btime := msgtm.Add(-3 * time.Minute)
	etime := msgtm.Add(1 * time.Minute)
	// log.Println(etime.Sub(btime))
	sql = fmt.Sprintf(sql, feditype, feditype, btime.UnixMilli(), etime.UnixMilli())
	// sql = "select id, slackid, content, mtime from messages where feditype='slack' order by id desc limit 5"

	resp, err := Htdbrun(sql)
	gopp.ErrPrint(err, sql)
	if err != nil {
		return nil, err
	}
	// log.Println(sql, resp)

	return resp, nil
}

func Hkt2SqlpxyReqprm(hkt *fedcom.Hooktaskqst) gopp.MapSA {
	nowt := time.Now()
	hki := hkt.Hki

	// check field validate
	{
		var invalidfields []string
		if hki.Srcid == "" {
			invalidfields = append(invalidfields, "Srcid")
		}
		if hki.Seenuser == "" {
			invalidfields = append(invalidfields, "Seenuser")
		}
		if hki.Content == "" {
			invalidfields = append(invalidfields, "Content")
		}
		if hki.Feditype == "" {
			invalidfields = append(invalidfields, "Feditype")
		}
		if len(hkt.Data) == 0 || string(hkt.Data)[0] != '{' {
			invalidfields = append(invalidfields, "Data cannot empty and must json str")
		}
		gopp.TruePrint(len(invalidfields) > 0, "Invalid Feilds", len(invalidfields), invalidfields)
	}

	var sql = "insert into messages (%sid, user, content, md5val, visible, feditype, fedisite, ctime, mtime, rawdata MOREFIELD) values (:srcid, :user, :content, :md5val, :visible, :feditype, :fedisite, :ctime, :mtime, :rawdata MOREBIND)"
	sql = fmt.Sprintf(sql, hki.Feditype)

	var data = map[string]any{
		"nowt":    nowt.String(),
		"sqlty":   "prepare",
		"sql":     sql,
		"binds":   map[string]any{},
		"bindtys": map[string]int{},
		"cbdata": map[string]any{
			"timems": nowt.UnixMilli(),
		},
	}
	// must feilds
	var binds = map[string]any{
		":srcid":    hki.Srcid,
		":user":     hki.Seenuser,
		":content":  hki.Content,
		":md5val":   fedcom.Md5str(hki.Content),
		":visible":  hki.Visible,
		":feditype": hki.Feditype,
		":fedisite": hki.Fedisite,
		":ctime":    hki.Ctimems,
		":mtime":    hki.Mtimems,
		":rawdata":  string(hkt.Data),
	}

	// optional fields
	var morefield []string
	var morebind []string
	if hki.Userident != "" { // todo add table field
		// morefield = append(morefield, "channel")
		// morebind = append(morebind, ":channel")
		// binds[":channel"] = hki.Userident
	}
	if hki.Tmzone != 0 { // todo add table field
		// morefield = append(morefield, "tmzone")
		// morebind = append(morebind, ":tmzone")
		// binds[":tmzone"] = hki.Tmzone
	}
	if hki.Channel != "" {
		morefield = append(morefield, "channel")
		morebind = append(morebind, ":channel")
		binds[":channel"] = hki.Channel
	}
	if hki.Channame != "" {
		morefield = append(morefield, "channame")
		morebind = append(morebind, ":channame")
		binds[":channame"] = hki.Channame
	}
	if hki.Title != "" {
		morefield = append(morefield, "title")
		morebind = append(morebind, ":title")
		binds[":title"] = hki.Channame
	}
	if hki.Msgfmt != "" {
		morefield = append(morefield, "ctformat")
		morebind = append(morebind, ":ctformat")
		binds[":ctformat"] = hki.Msgfmt
	}
	if hki.Msgtype != "" {
		morefield = append(morefield, "msgtype")
		morebind = append(morebind, ":msgtype")
		binds[":msgtype"] = hki.Msgtype
	}
	if hki.Tmzone >= 0 {
		morefield = append(morefield, "tmzone")
		morebind = append(morebind, ":tmzone")
		binds[":tmzone"] = hki.Tmzone
	}
	if hki.Srcurl != "" {
		morefield = append(morefield, "srcurl")
		morebind = append(morebind, ":srcurl")
		binds[":srcurl"] = hki.Srcurl
	}
	for i, picurl := range hki.Picurls {
		var field = fmt.Sprintf(":picurl%d", i+1)
		morefield = append(morefield, field[1:])
		morebind = append(morebind, field)
		binds[field] = picurl
	}
	if hki.Joplinid != "" {
		morefield = append(morefield, "joplinid")
		morebind = append(morebind, ":joplinid")
		binds[":joplinid"] = hki.Joplinid
	}

	data["binds"] = binds
	data["bindtys"] = fedcom.GetPdoBindtys(data["binds"])
	if len(morefield) > 0 {
		var str = "," + strings.Join(morefield, ",")
		sql = strings.Replace(sql, "MOREFIELD", str, -1)
		//senddblog(binds, bindtys, sql)
		str = "," + strings.Join(morebind, ",")
		sql = strings.Replace(sql, "MOREBIND", str, -1)
		//senddblog(binds, bindtys, sql)
	} else {
		sql = strings.Replace(sql, "MOREFIELD", "", -1)
		sql = strings.Replace(sql, "MOREBIND", "", -1)
	}
	data["sql"] = sql

	return data
}

func Savedbhooktask(hkt *fedcom.Hooktaskqst, sqlpxyezauth string) (int64, error) {
	var hki = hkt.Hki
	var nowt = time.Now()
	var saveurl = Sfhtdburl //"https://nullget.sourceforge.io/sqlpxy.php"

	if true {
		// dtlang := DetectLangof(hki.Content)
		// _ = dtlang
	}
	var data = Hkt2SqlpxyReqprm(hkt)
	// var sql = "insert into messages (%sid, user, content, md5val, visible, feditype, fedisite, ctime, mtime, rawdata MOREFIELD) values (:srcid, :user, :content, :md5val, :visible, :feditype, :fedisite, :ctime, :mtime, :rawdata MOREBIND)"
	// sql = fmt.Sprintf(sql, hki.Feditype)

	// var data = map[string]any{
	// 	"nowt":    nowt.String(),
	// 	"sqlty":   "prepare",
	// 	"sql":     sql,
	// 	"binds":   map[string]any{},
	// 	"bindtys": map[string]int{},
	// 	"cbdata": map[string]any{
	// 		"timems": nowt.UnixMilli(),
	// 	},
	// }
	// // must feilds
	// var binds = map[string]any{
	// 	":srcid":    hki.Srcid,
	// 	":user":     hki.Seenuser,
	// 	":content":  hki.Content,
	// 	":md5val":   fedcom.Md5str(hki.Content),
	// 	":visible":  hki.Visible,
	// 	":feditype": hki.Feditype,
	// 	":fedisite": hki.Fedisite,
	// 	":ctime":    hki.Ctimems,
	// 	":mtime":    hki.Mtimems,
	// 	":rawdata":  string(hkt.Data),
	// }

	// // optional fields
	// var morefield []string
	// var morebind []string
	// if hki.Channel != "" {
	// 	morefield = append(morefield, "channel")
	// 	morebind = append(morebind, ":channel")
	// 	binds[":channel"] = hki.Channel
	// }
	// if hki.Channame != "" {
	// 	morefield = append(morefield, "channame")
	// 	morebind = append(morebind, ":channame")
	// 	binds[":channame"] = hki.Channame
	// }
	// if hki.Title != "" {
	// 	morefield = append(morefield, "title")
	// 	morebind = append(morebind, ":title")
	// 	binds[":title"] = hki.Channame
	// }
	// if hki.Msgfmt != "" {
	// 	morefield = append(morefield, "ctformat")
	// 	morebind = append(morebind, ":ctformat")
	// 	binds[":ctformat"] = hki.Msgfmt
	// }
	// if hki.Srcurl != "" {
	// 	morefield = append(morefield, "srcurl")
	// 	morebind = append(morebind, ":srcurl")
	// 	binds[":srcurl"] = hki.Srcurl
	// }
	// for i, picurl := range hki.Picurls {
	// 	var field = fmt.Sprintf(":picurl%d", i+1)
	// 	morefield = append(morefield, field[1:])
	// 	morebind = append(morebind, field)
	// 	binds[field] = picurl
	// }
	// if hki.Joplinid != "" {
	// 	morefield = append(morefield, "joplinid")
	// 	morebind = append(morebind, ":joplinid")
	// 	binds[":joplinid"] = hki.Joplinid
	// }

	// data["binds"] = binds
	// data["bindtys"] = fedcom.GetPdoBindtys(data["binds"])
	// if len(morefield) > 0 {
	// 	var str = "," + strings.Join(morefield, ",")
	// 	sql = strings.Replace(sql, "MOREFIELD", str, -1)
	// 	//senddblog(binds, bindtys, sql)
	// 	str = "," + strings.Join(morebind, ",")
	// 	sql = strings.Replace(sql, "MOREBIND", str, -1)
	// 	//senddblog(binds, bindtys, sql)
	// } else {
	// 	sql = strings.Replace(sql, "MOREFIELD", "", -1)
	// 	sql = strings.Replace(sql, "MOREBIND", "", -1)
	// }
	// data["sql"] = sql

	var headers = url.Values{
		"content-type": []string{"application/json"},
		"ezauth":       []string{sqlpxyezauth},
	}

	var errx error
	var bdata, err = fedcom.HttpPostJson(saveurl, headers, data)
	gopp.ErrPrint(err, len(bdata), time.Since(nowt), "savedb error", data)
	errx = err
	if err != nil {
		log.Println(err, len(bdata), "savedb error", data, string(bdata))
		// senddblog(err, len(bdata), "savedb error", data, string(bdata))
	} else {
		var jso, err = spjson.NewJson(bdata)
		errx = err
		if err != nil {
			log.Println(err, len(bdata), string(bdata))
		} else {
			lastidstr := jso.Get("lastinsertid").MustString()
			lastid, _ := strconv.ParseInt(lastidstr, 10, 64)
			log.Println("lastid", lastidstr, lastid, hki.Srcid, hki.Channel, hki.Feditype)
			if jso.Get("errno").MustInt() != 0 {
				// senddblog(err, len(bdata), "save http dblog error", data, string(bdata))
				log.Println(err, len(bdata), "save http dblog error", data, string(bdata))
				errx = fmt.Errorf("httpdb error %v", jso.Get("errmsg").MustString())
			} else {
				hkt.Hki.Mydbid = lastid
				return lastid, nil
			}
		}
	}
	return 0, errx
}

// type hookinfost = FediRecord

func Mtxevent2hooktask(evt *event.Event, mtxchanmap map[string]string) *fedcom.Hooktaskqst {
	hkt := &fedcom.Hooktaskqst{}
	hki := &fedcom.FediRecord{}
	hkt.Hki = hki
	bdata, err := json.Marshal(evt)
	gopp.ErrPrint(err, evt.ID, evt.Type, evt.Sender)
	hkt.Data = bdata

	humants := time.UnixMilli(evt.Timestamp).Format(fedcom.Rfc3339DatemsFmtStr)
	_ = humants

	hki.Feditype = fedcom.FediTypeMatrix
	hki.Eventid = evt.ID.String()
	hki.Srcid = hki.Eventid
	hki.Seenuser = evt.Sender.String()
	hki.Userident = evt.Sender.String()
	hki.Channel = evt.RoomID.String()
	hki.Channame = mtxchanmap[hki.Channel] // todo
	hki.Ctimems = evt.Timestamp
	hki.Mtimems = evt.Timestamp

	hki.Me = "" //mtxmeuid
	hki.Me = string(evt.ToUserID)
	hki.Redacts = evt.Redacts.String()
	hki.Msgtype = evt.Type.String()

	switch evt.Type {
	case event.EventMessage:
		msgo := evt.Content.AsMessage()
		hki.Content = msgo.Body // sometimes empty
		hki.Msgfmt = string(msgo.Format)
		hki.Msgfmt = gopp.IfElseStr(hki.Msgfmt == "", string(msgo.MsgType), hki.Msgfmt)
		// hki.Cttype = hki.Msgfmt
	case event.StateMember:
		mb := evt.Content.AsMember() // .Membership == event.MembershipInvite
		// evt.Content.AsMember().Membership == event.MembershipInvite
		hki.Content = fmt.Sprintf("mc %v %v %v", evt.Type, mb.Membership, evt.Sender)
	}

	// gopp.ZeroPrint(hki.channame, hki.channel, hki.seenuser, gopp.SubStr(hki.content, 56))
	gopp.ZeroPrint(hki.Content, hki.Channel, hki.Channame, hki.Seenuser, evt.Type, evt.Content, "...", evt.Content.Parsed, reflect.TypeOf(evt.Content.Parsed), "...", evt.Content.VeryRaw, reflect.TypeOf(evt.Content.VeryRaw))
	if hki.Content == "" {
		hki.Content = fmt.Sprintf("TODO wtf nobody, maybe deleted [123 125], chan %s %s, user %s, type %v, veryraw %v",
			hki.Channel, hki.Channame, hki.Seenuser, evt.Type, evt.Content.VeryRaw)
		// below got nothing, just ccpasred.Body=nil
		// ccpasred := evt.Content.Parsed.(*event.MessageEventContent)
		// log.Println(ccpasred.Body, ccpasred.Info, ccpasred.Format, ccpasred.FormattedBody)
	}
	// todo files
	// todo edit???

	return hkt
}
