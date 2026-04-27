package nostrht

import (
	"strings"

	"github.com/kitech/gopp"
	"github.com/nbd-wtf/go-nostr/nip19"
)

type Contact struct {
	ID      string
	Pubkey  string
	TagEs   []string
	TagPs   []string
	Follows []string
	Relays  map[string][2]bool
	TagA    TagA

	Sig string

	Desc     string
	Ident    string
	Username string
	Picture  string
	Ctimems  string
}

type TagA struct {
	Prefix string
	ID     string
	Suffix string
}

func TagAFrom(s string) TagA {
	fld := strings.Split(s, ":")
	me := TagA{}
	me.Prefix = fld[0]
	me.ID = fld[1]
	if len(fld) > 2 {
		me.Suffix = fld[2]
	}
	return me
}

func (me *Contact) EncPubkey() string {
	return EncPubkey(me.Pubkey)
}

func EncPubkey(hexpk string) string {
	encpk, err := nip19.EncodePublicKey(hexpk)
	gopp.ErrPrint(err)
	// log.Println(me.Pubkey, encpk)
	return encpk
}

type ContactList struct {
	List []Contact
}

type Channel struct {
	ID string
	// Pubkey string
	Author  string
	Ctimems int64

	Name    string `json:"name"`
	About   string `json:"about"`
	Picture string `json:"picture"`

	TagEs []string
}

type ChannelList struct {
	List []Channel
}

type State struct {
	Ctcnt int
	Chcnt int
	// Grpcnt  int
	Bmcnt   int
	Mutecnt int
	Flwcnt  int
}

type Userpf struct {
	ID       string // event id
	Pubkey   string // hex
	Ident    string `json:"name"`
	Username string `json:"display_name"`
	Picture  string `json:"picture"`
	Banner   string `json:"banner"`
	About    string `json:"about"`
	Bot      bool   `json:"bot"`
	Nip05    string `json:"nip05"`
	Lud16    string `json:"lud16"`
	Ctimems  int64
}

// 2024/07/15 15:09:09 restapi.go:642: {"contact":"https://nostr.net","description":"nostr.net public relay operated by aljaz@nostr.si","name":"relay.nostr.net","pubkey":"efe5d120df0cc290fa748727fb45ac487caad346d4f2293ab069e8f01fc51981","software":"git+https://github.com/hoytech/strfry.git","supported_nips":[1,2,4,9,11,12,16,20,22,28,33,40],"version":"0.9.6-26-gc0dec7c"}
type Relaypf struct {
	Url           string
	Name          string `json:"name"`
	Contact       string `json:"contact"`
	Description   string `json:"description"`
	Pubkey        string `json:"pubkey"`
	Software      string `json:"software"`
	SupportedNips []int  `json:"supported_nips"`
	Version       string `json:"version"`
}

// 去掉尾部的\t,/
func WsurlFix(u string) string {
	rv := strings.TrimRightFunc(u, func(r rune) bool {
		if r == '\t' || r == '/' {
			return true
		}
		return false
	})
	return rv
}
