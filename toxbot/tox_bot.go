package toxbot

import (
	"fmt"
	"io/ioutil"
	// "log"
	// "math/rand"
	// "strconv"
	"strings"
	"time"
	_ "embed" // Blank import required for string/[]byte embedding

	// "github.com/envsh/go-toxcore-c"
	"github.com/envsh/toxera/tbcom"
	_ "github.com/envsh/toxera/tbecho"
	_ "github.com/envsh/toxera/tbcmd"
	_ "github.com/envsh/toxera/tbtmpl"
	_ "github.com/envsh/toxera/tbtuns"

	"github.com/TokTok/go-toxcore-c"
	"github.com/kitech/gopp"
	// "github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"

	// _ "github.com/envsh/fedind/httpfs"
	"github.com/envsh/fedind/httpfs"
	"github.com/envsh/fedind/envcfg"
)

var _ = new(tox.ToxOptions)
var _ = new(tox.Tox)

//go:embed toxecho.data
var toxecho_data []byte

var toxdata_path = "/tmp/toxecho.data"

func init() {
	gopp.Keep()
	StartToxechoBot()
}

var server = []any {
	"104.225.141.59", uint16(33445), "933BA20B2E258B4C0D475B6DECE90C7E827FE83EFA9655414E7841251B19A72C",
	"43.198.227.166", uint16(3389), "AD13AB0D434BCE6C83FE2649237183964AE3341D0AFB3BE1694B18505E4E135E",
	"3.0.24.15", uint16(33445), "E20ABCF38CDBFFD7D04B29C956B33F7B27A3BB7AF0618101617B036E4AEA402D",
}
var fname = "/tmp/toxecho.data"
var tbdebug = false
var nickPrefix = "EchoBot."
var statusText = "Send me text, file, audio, video."
var teb_datasaved func(string) // todo save callback

func StartToxechoBot() {
	log.Println("backend.tox_box.go", len(toxecho_data))
	var err error
	if envcfg.Mynode != envcfg.FediNodeLocal {
		err = gopp.SafeWriteFile(toxdata_path, toxecho_data, 0644)
	}
	log.Println("backend.tox_box.go", err)
	go func() {
		time.Sleep(1*time.Second)
		nickPrefix = envcfg.Mynode + "_" + nickPrefix
		remputname := envcfg.Mynode + "_toxecho.data"
		if (envcfg.GithubToken != "") {
			httpfs.GhsetToken(envcfg.GithubToken)
		}
		if envcfg.Mynode == envcfg.FediNodeLocal {
			toxecho_main()
			return
		}
		log.Println("Loading clouad config...", remputname)
		data, err := httpfs.GhgetBytes(remputname)
		gopp.ErrPrint(err, remputname)

		if err == nil && len(data) == 0 {
			log.Println("wtt len 0")
		} else if err == nil && len(data) != 0 {
			err = gopp.SafeWriteFile(toxdata_path, data, 0644)
		} else if err != nil && strings.Contains(err.Error(), " timeout ") {
			// timeout do nothing
			return
		} else if err != nil && strings.Contains(err.Error(), " EOF") {
			return
		} else if err != nil {
			// err = httpfs.GhputFile(remputname, toxdata_path)
			err = toxecho_remput_safe(remputname)
			gopp.ErrPrint(err)
		}
		toxecho_main()
	}()
}

func toxecho_remget() {

}
// put, then rename
func toxecho_remput_safe(putname string) error {
	bakname := putname + ".bak"
	tmpname := putname + "." + gopp.RandUuid()

	log.Println("uploading...", putname)
	err := httpfs.GhputFile(tmpname, toxdata_path)
	gopp.ErrPrint(err)
	if err != nil { return err }

	err = httpfs.Ghdel(bakname)
	gopp.ErrPrint(err)
	err = httpfs.Ghrename(putname, bakname)
	gopp.ErrPrint(err, bakname)
	err = httpfs.Ghrename(tmpname, putname)
	gopp.ErrPrint(err, tmpname)
	return err
}

func toxecho_main() {
	opt := tox.NewToxOptions()
	if tox.FileExist(fname) {
		data, err := ioutil.ReadFile(fname)
		if err != nil {
			log.Println(err)
		} else {
			opt.Savedata_data = data
			opt.Savedata_type = tox.SAVEDATA_TYPE_TOX_SAVE
		}
	}
	// opt.Udp_enabled = false
	opt.Tcp_port = 33445
	var t *tox.Tox
	for i := 0; i < 5; i++ {
		t = tox.NewTox(opt)
		if t == nil {
			opt.Tcp_port += 1
		} else {
			break
		}
	}
	log.Println(opt.Tcp_port, t)
	var err error

	for i := 0; i < len(server); i += 3 {
		ip, port, pkey := server[i].(string), server[i+1].(uint16), server[i+2].(string)
		r, err := t.Bootstrap(ip, port, pkey)
		// r := 0
		r2, err := t.AddTcpRelay(ip, port, pkey)
		if tbdebug {
			log.Println("bootstrap:", r, err, r2)
		}
		// break
	}

	pubkey := t.SelfGetPublicKey()
	seckey := t.SelfGetSecretKey()
	toxid := t.SelfGetAddress()
	if tbdebug {
		log.Println("keys:", pubkey, seckey, len(pubkey), len(seckey))
	}
	log.Println("toxid:", toxid)

	defaultName := t.SelfGetName()
	humanName := nickPrefix + toxid[0:5]
	if humanName != defaultName {
		t.SelfSetName(humanName)
	}
	humanName = t.SelfGetName()
	if tbdebug {
		log.Println(humanName, defaultName, err)
	}

	defaultStatusText, err := t.SelfGetStatusMessage()
	if defaultStatusText != statusText {
		t.SelfSetStatusMessage(statusText)
	}
	if tbdebug {
		log.Println(statusText, defaultStatusText, err)
	}

	sz := t.GetSavedataSize()
	sd := t.GetSavedata()
	if tbdebug {
		log.Println("savedata:", sz, t)
		log.Println("savedata", len(sd), t)
	}
	err = t.WriteSavedata(fname)
	if tbdebug {
		log.Println("savedata write:", err)
	}

	// add friend norequest
	fv := t.SelfGetFriendList()
	for _, fno := range fv {
		fid, err := t.FriendGetPublicKey(fno)
		if err != nil {
			log.Println(err)
		} else {
			t.FriendAddNorequest(fid)
		}
	}
	if tbdebug {
		log.Println("add friends:", len(fv))
	}

	// core callbacks, save data
	t.CallbackFriendRequest(func (t *tox.Tox, friendId string, message string, userData any) {
	log.Println(friendId, message)
	num, err := t.FriendAddNorequest(friendId)
	if tbdebug {
		log.Println("on friend request:", num, err)
	}
	if num < 100000 {
		t.WriteSavedata(fname)
		remputname := envcfg.Mynode + "_toxecho.data"
		// err = httpfs.GhputFile(remputname, fname)
		err = toxecho_remput_safe(remputname)
		gopp.ErrPrint(err, remputname)
	}
	}, nil)


	teb := NewEchoBot()
	if false {
	t.CallbackSelfConnectionStatus(teb.OnSelfConnectionStatus, teb)
	// callbacks
	t.CallbackFriendRequest(teb.OnFriendRequest, teb)
	t.CallbackFriendMessage(teb.OnFriendMessage, teb)
	t.CallbackFriendConnectionStatus(teb.OnFriendConnectionStatus, teb)
	t.CallbackFriendStatus(teb.OnFriendStatus, teb)
	t.CallbackFriendStatusMessage(teb.OnFriendStatusMessage, teb)

	// some vars for file echo
	t.CallbackFileRecvControl(teb.OnFileRecvControl, teb)
	t.CallbackFileRecv(teb.OnFileRecv, teb)
	t.CallbackFileRecvChunk(teb.OnFileRecvChunk, teb)
	t.CallbackFileChunkRequest(teb.OnFileChunkRequest, teb)
	}

	// audio/video
	// av, err := tox.NewToxAV(t)
	// if err != nil {
	// 	log.Println(err, av)
	// }
	var av *tox.ToxAV
	if av == nil {
	}
	tbcom.AssocTo(t, av)

	if false {
	av.CallbackCall(teb.OnCall, teb)
	av.CallbackCallState(teb.OnCallState, teb)
	av.CallbackAudioReceiveFrame(teb.OnAudioReceiveFrame, teb)
	av.CallbackVideoReceiveFrame(teb.OnVideoReceiveFrame, teb)
	}

	// toxav loops
	go func() {
		if av == nil { return }
		shutdown := false
		loopc := 0
		itval := 0
		for !shutdown {
			iv := av.IterationInterval()
			if iv != itval {
				// wtf
				if iv-itval > 20 || itval-iv > 20 {
					log.Println("av itval changed:", itval, iv, iv-itval, itval-iv)
				}
				itval = iv
			}

			av.Iterate()
			loopc += 1
			time.Sleep(1000 * 50 * time.Microsecond)
		}

		av.Kill()
	}()

	// toxcore loops
	shutdown := false
	loopc := 0
	itval := 0
	for !shutdown {
		iv := t.IterationInterval()
		if iv != itval {
			if tbdebug {
				if itval-iv > 20 || iv-itval > 20 {
					log.Println("tox itval changed:", itval, iv)
				}
			}
			itval = iv
		}

		t.Iterate()
		status := t.SelfGetConnectionStatus()
		if loopc%5500 == 0 {
			if status == 0 {
				if tbdebug {
					fmt.Print(".")
				}
			} else {
				if tbdebug {
					fmt.Print(status, ",")
				}
			}
		}
		loopc += 1
		time.Sleep(1000 * 50 * time.Microsecond)
	}

	t.Kill()
}

func _dirty_init() {
	log.Println("ddddddddd")
	tox.KeepPkg()
}
