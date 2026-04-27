package fedcom

import (
	"fmt"
	mrand "math/rand"
	"strings"
	"time"

	"github.com/kitech/gopp"
)

const HookxpItemExpire = 6 * time.Hour
const DevopsItemExpire = 99 * 24 * time.Hour

// "<"
var SpecialRunes = []rune{'\u003e'}

const (
	FediTypeNone     = "ftnone"
	FediTypeSlack    = "slack"
	FediTypeMisskey  = "misskey"
	FediTypeMastodon = "mastodon"
	FediTypeMatrix   = "matrix"
	FediTypeIrc      = "irc"
	FediTypeNostr    = "nostr"
	FediTypeXmpp     = "xmpp"
	FediTypeJoplin   = "joplin"
	FediTypeObsidian = "obsidian" // todo
	FediTypeTelegram = "telegram"

	FediTypeBlueskey = "bluesky"
	FediTypeTwitterx = "twitterx"
	FediTypeFacebook = "facebook"
	FediTypeGoogchat = "googchat"

	FediTypePeertube = "peertube"
	FediTypeSearxng  = "searxng"
)

const (
	FediChanNone     = "fcnone"
	FediChanYtblp    = "ytblp"
	FediChanMmca     = "mmca"
	FediChanRsshub   = "rsshub"
	FediChanDevops   = "devops"
	FediChanTimeline = "timeline" // todo
)

const (
	MsgfmtNone   = "mfnone"
	MsgfmtText   = "text"
	MsgfmtMD     = "md"
	MsgfmtHtml   = "html"
	MsgfmtXml    = "xml"
	MsgfmtJson   = "json"
	MsgfmtJsonld = "jsonld"
)

// 特殊常量值
const (
	Nostrml      = "nostrml"
	Nostrmlfd    = "nostrml.fd"
	Nostrtrash   = "nostr.trash"
	Nostrtrashfd = "nostr.trash.fd"
)

// ////////
type FediAccount interface {
	FullAccount() string
}

type FediAccountst struct {
	Type   string
	Ident  string // for nostr, pubkey
	Name   string
	Site   string
	Passwd string // for nostr, privkey
	Token  string

	Nick    string
	Iconurl string
	Desc    string
	Status  string
	Ctimems int64

	FediUrl   string
	JsonLDUrl string
}

func (me *FediAccountst) Getuid() string {
	return fmt.Sprintf("@%s:%s", me.Name, me.Site)
}
func (me *FediAccountst) Getline() string {
	return fmt.Sprintf("%s,%s,%s,%s,%s", me.Type, me.Site, me.Name, me.Passwd, me.Token)
}

// //////
// see and replace hookinfost
type FediRecord struct {
	Hookid   string `json:",omitempty"` // deduplicate request
	Eventid  string
	Eventype string
	Srcid    string
	Oldsrcid string `json:",omitempty"` // for edit/delete
	Channel  string
	Channame string
	Title    string
	Content  string
	// Cttype    string // md,txt,html,xml,
	Userident string
	Seenuser  string // dispname or nickname
	Feditype  string
	Fedisite  string
	Visible   string   // priv, follower, home, public
	Srcurl    string   `json:",omitempty"`
	Picurls   []string `json:",omitempty"`
	Picsizes  []int    `json:",omitempty"`
	Picmimes  []string `json:",omitempty"`

	Me      string
	Msgtype string
	Msgfmt  string // md,txt,html,xml,
	Redacts string `json:",omitempty"`

	Widthxheights []string `json:",omitempty"`

	Ctimems  int64
	Mtimems  int64
	Mydbid   int64  // mysql id
	Unvid    int64  // from nohookfwd metalink
	Joplinid string `json:",omitempty"`
	Digest   string
	Tags     []string `json:",omitempty"`

	Tmzone   int
	Chandesc string
	Msglang  string // full word like: English/Chinese

	Ctfields []string `json:",omitempty"` // tmp
	Forward  bool     `json:",omitempty"`
	Editing  bool     `json:",omitempty"`
	Deleting bool     `json:",omitempty"`
	Iscmd    bool     `json:",omitempty"`

	Peerip string `json:",omitempty"` // hook call ip

	Slkchallengetype  string `json:",omitempty"`
	Slkchallengetoken string `json:",omitempty"`
	Slkchallengevalue string `json:",omitempty"`
}

func (hki *FediRecord) DbgStrs() []string {
	var res []string
	res = append(res, "dbid", gopp.ToStr(hki.Mydbid), "id", hki.Srcid, "oid", hki.Oldsrcid, "feditype", hki.Feditype, "channame", hki.Channame, "cctail", gopp.SubStr(hki.Content, -64))
	return res
}
func (hki *FediRecord) ChkSome() {
	gopp.ZeroPrint(hki.Srcid, "Empty Srcid???")
	gopp.ZeroPrint(hki.Eventid, "Empty Eventid???")
	gopp.ZeroPrint(hki.Feditype, "Empty Feditype???")
	if hki.Feditype == FediTypeMatrix && !strings.HasPrefix(hki.Channel, "!") {
		gopp.Warn("Invalid Feditype and Channel", hki.Feditype, hki.Channel)
	}
}

// for show
func (hki *FediRecord) UserNick() string {
	user := hki.Seenuser
	user = strings.TrimLeft(user, "@")
	if pos := strings.Index(user, ":"); pos != -1 {
		return user[:pos]
	}

	return user
}

// todo
func (hki *FediRecord) _Iscmdx() bool {
	return false
}
func (hki *FediRecord) CmdArgStr(from int) string {
	return strings.Join(hki.Ctfields[from:], " ")
}
func (hki *FediRecord) CmdArg(pos int) string {
	return hki.Ctfields[1+pos]
}
func (hki *FediRecord) CmdName(pos int) string {
	return hki.Ctfields[0]
}

// type hooktaskqst struct {
// 	data   []byte
// 	err    error
// 	jso    *spjson.Json
// 	xmlo   any // todo
// 	ctime  time.Time
// 	req    *http.Request
// 	hki    *hookinfost
// 	cmdret cmdrespst
// }

// type cmdrespst struct {
// 	err    error
// 	code   int
// 	errmsg string
// 	rawtxt string

// 	text          string
// 	files1        []string
// 	files2        []string // backup
// 	files3        []string // backup
// 	mimes         []string
// 	sizes         []int
// 	widthxheights []string
// }

////////////

const FediIdmapType = FediIdmapByccmd5
const FediIdmapByccmd5 = 1
const FediIdmapByccdata = 2
const FediIdmapByunvid = 3

// const MskyNohookfwd = " #nohookfwd"
const FediNohookfwd = "〖‖nohookfwd‖〗"
const FediNohookfwdHost = "nohookfwd.dimnote"
const FediNohookfwdUrlp = "https://nohookfwd.dimnote"
const FediMsgSimilaryVal = 0.75

// see FediMsgGetUnvid
func FediMsgAddUnvid(cc string) string {
	return cc + FediMsgUnvidSnip(0)
}
func FediMsgUnvidSnip(id int64) string {
	if false {
		id = gopp.IfElse2(id == 0 || id == -1, mrand.Int63(), id)
	}
	gopp.TruePrint(id <= 0, "Invalid unvid<=0")
	return fmt.Sprintf(" [ ](https://nohookfwd.dimnote/unvid/%d)", id)
}

func FediUnvidPick(dbid int64, unvid int64) int64 {
	if unvid > 0 {
		return unvid
	}
	return dbid
}

func (hki *FediRecord) UnvidPick() int64 {
	return FediUnvidPick(hki.Mydbid, hki.Unvid)
}
