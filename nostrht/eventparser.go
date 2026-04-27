package nostrht

import (
	"encoding/json"
	"log"
	"strings"

	spjson "github.com/bitly/go-simplejson"
	"github.com/kitech/gopp"
	"github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip04"
	"github.com/nbd-wtf/go-nostr/nip19"
)

func (me *Client) parseallmeta(evts []*nostr.Event) error {
	me.added = nil
	for idx, evt := range evts {
		log.Println(idx, "of", len(evts), "kind", evt.Kind, "sz", gopp.DeepSizeof(evt, 0))
		log.Printf("%+v\n", evt)
		switch evt.Kind {
		case 0:
			me.parsek0(idx, evt)

		case nostr.KindContactList:
			cttp := me.parsek3cttlst(idx, evt)
			gopp.GOUSED(cttp)
		case nostr.KindChannelCreation:
			me.parsek40(idx, evt)
		case nostr.KindChannelMetadata:
			me.parsek41(idx, evt)
		case nostr.KindChannelMuteUser:
			me.parsek44chanmuteuser(idx, evt)
		case 10000:
			me.parse10000(evt)

		///// messages
		// case nostr.KindTextNote:

		default:
			log.Println("notimpl", evt.Kind)
		}
	}
	return nil
}

func (me *Client) parsek0(idx int, evt *nostr.Event) error {
	log.Println(idx, evt.PubKey, evt.Tags)

	// 有可能是Channel，也有可能是Userpf
	isuser := false
	if strings.Contains(evt.Content, "\"display_name\"") &&
		strings.Contains(evt.Content, "\"nip05\"") {
		isuser = true
	}

	uo := Userpf{}
	co := Channel{}
	if isuser {
		uo.ID = evt.ID
		uo.Pubkey = evt.PubKey
		uo.Ctimems = evt.CreatedAt.Time().UnixMilli()
		err := json.Unmarshal([]byte(evt.Content), &uo)
		gopp.ErrPrint(err, evt.Content)

		if evt.PubKey == me.Hexpk {
			me.MyInfo = uo
		}
		if _, ok := me.SeenUsers.Get(evt.PubKey); !ok {
			me.SeenUsers.Set(evt.PubKey, &uo)
		}
	} else {
		err := json.Unmarshal([]byte(evt.Content), &co)
		gopp.ErrPrint(err, evt.Content)
		co.ID = evt.ID
		co.Author = evt.PubKey
		co.Ctimems = int64(evt.CreatedAt) * 1000
		if _, ok := me.Chans.Get(evt.ID); !ok {
			me.Chans.Set(evt.ID, co)
		}
	}
	log.Printf("%v: %+v, %+v, %v\n", gopp.IfElse2(isuser, "USR", "GRP"), uo, co, evt.Content)

	return nil
}

func (me *Client) parsek3cttlst(idx int, evt *nostr.Event) *Contact {

	encpk, err := nip19.EncodePublicKey(evt.PubKey)
	gopp.ErrPrint(err)
	gopp.TruePrint(true, idx, evt.Kind, evt.PubKey, encpk, evt.ID, evt.Tags)

	ctt := Contact{}
	ctt.ID = evt.ID
	ctt.Pubkey = evt.PubKey
	ctt.Sig = evt.Sig

	seenalt := false
	for _, tag := range evt.Tags {
		switch tag.Key() {
		case "e": // 群组？
			ctt.TagEs = append(ctt.TagEs, tag.Value())
			// log.Println("", Nip19Encevt(tag.Value(), true))
			// 这里 follow 的 e, 好多都是群组k40，还有没有别的？
		case "p": // p 是用户账号
			if seenalt {
				ctt.Follows = append(ctt.Follows, tag.Value())
			} else {
				ctt.TagPs = append(ctt.TagPs, tag.Value())
			}
			// log.Println(Nip19Encpk(tag.Value(), true))
		case "a": // comunity
			ctt.TagA = TagAFrom(tag.Value())
		case "alt":
			seenalt = true
		default:
			log.Println("notimpl", tag)
			ctt.Desc = tag.Value()
		}
	}
	if evt.Content != "" {
		jso, err := spjson.NewJson([]byte(evt.Content))
		gopp.ErrPrint(err)
		mx := jso.MustMap()
		ctt.Relays = map[string][2]bool{}
		for k, _ := range mx {
			k = WsurlFix(k)
			vx := jso.Get(k)
			wr := vx.Get("write").MustBool()
			rd := vx.Get("read").MustBool()

			if false {
				ctt.Relays[k] = [2]bool{rd, wr}
			}
			if wr && rd {
				if _, ok := me.Upsurls.Get(k); !ok {
					me.Upsurls.Set(k, nil)
				}
			}
		}
	}

	// myself in me.Ctts also
	if _, ok := me.Ctts.Get(ctt.Pubkey); !ok {
		me.Ctts.Set(ctt.Pubkey, ctt)
		me.added = append(me.added, ctt.Pubkey)

		log.Println(ctt)
	}

	return &ctt
}

func (me *Client) parsek40(idx int, evt *nostr.Event) error {
	var err error
	var added []string
	var chitem Channel
	// chitem.Pubkey =
	chitem.Ctimems = evt.CreatedAt.Time().UnixMilli()
	chitem.ID = evt.ID
	chitem.Author = evt.PubKey
	err = json.Unmarshal([]byte(evt.Content), &chitem)
	gopp.ErrPrint(err)
	// log.Println(chitem)

	if _, ok := me.Chans.Get(chitem.ID); !ok {
		me.Chans.Set(chitem.ID, chitem)
		added = append(added, chitem.ID)
	}
	return err
}

func (me *Client) parsek41(idx int, evt *nostr.Event) error {
	var err error
	var added []string
	var chitem Channel
	// chitem.Pubkey =
	chitem.Ctimems = evt.CreatedAt.Time().UnixMilli()
	chitem.ID = evt.ID
	chitem.Author = evt.PubKey
	err = json.Unmarshal([]byte(evt.Content), &chitem)
	gopp.ErrPrint(err)
	// log.Println(chitem)

	if _, ok := me.Chans.Get(chitem.ID); !ok {
		me.Chans.Set(chitem.ID, chitem)
		added = append(added, chitem.ID)
	}
	return err
}
func (me *Client) parsek44chanmuteuser(idx int, evt *nostr.Event) error {
	var err error
	var added []string
	var chitem Channel
	// chitem.Pubkey =
	chitem.Ctimems = evt.CreatedAt.Time().UnixMilli()
	chitem.ID = evt.ID
	chitem.Author = evt.PubKey
	err = json.Unmarshal([]byte(evt.Content), &chitem)
	gopp.ErrPrint(err)
	// log.Println(chitem)

	if _, ok := me.Chans.Get(chitem.ID); !ok {
		me.Chans.Set(chitem.ID, chitem)
		added = append(added, chitem.ID)
	}
	return err
}

func (me *Client) parse10000(evt *nostr.Event) {
	fld := strings.Split(evt.Content, "?")
	// gopp.ErrPrint(err)
	tmpsk, err := nip04.ComputeSharedSecret(me.Hexpk, me.hexsk)
	gopp.ErrPrint(err)
	dectxt, err := nip04.Decrypt(evt.Content, tmpsk)
	gopp.ErrPrint(err, fld[1])
	// gopp.TruePrint(err == nil, "Decrypt OK", dectxt)
	var tags nostr.Tags
	err = json.Unmarshal([]byte(dectxt), &tags)
	gopp.ErrPrint(err)
	var pcnt, ecnt int
	for _, t := range tags {
		if t.Key() == "p" {
			me.Mutesp.Set(t.Value(), 1)
			pcnt += 1
		} else {
			me.Muteswd.Set(t.Value(), 1)
			ecnt += 1
		}
	}
	gopp.Println("prdone", "mut pcnt", pcnt, "mute wdcnt", ecnt)
}

func (me *Client) parserk10002(idx int, evt *nostr.Event) {

	var added []string

	log.Println(idx, evt.Kind, evt.PubKey, evt.Tags)
	// todo decrypt content
	if _, ok := me.Upsurls.Get(evt.ID); !ok {
		me.Upsurls.Set(evt.ID, nil)
		added = append(added, evt.ID)
	}

}

func (me *Client) parserk10003(idx int, evt *nostr.Event) {

	var added []string

	log.Println(idx, evt.Kind, evt.PubKey, evt.Tags)
	// todo decrypt content
	if _, ok := me.Bookmarks.Get(evt.ID); !ok {
		me.Bookmarks.Set(evt.ID, 1)
		added = append(added, evt.ID)
	}

}

func (me *Client) parserk10005(idx int, evt *nostr.Event) {
	var added []string

	if _, ok := me.Chans.Get(evt.ID); !ok {
		me.Chans.Set(evt.ID, Channel{})
		added = append(added, evt.ID)
	}
}
