package backend

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc64"
	"io"
	"net/http"
	"strings"
	"sync/atomic"

	"crypto/rand"
	"crypto/tls"
	mrand "math/rand"
	"regexp"
	"slices"
	"time"

	"crypto/aes"
	"crypto/cipher"

	"sync"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
	cmap "github.com/orcaman/concurrent-map/v2"
	log "github.com/sirupsen/logrus"

	"github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip04"
	"github.com/nbd-wtf/go-nostr/nip13"
	"github.com/nbd-wtf/go-nostr/nip19"

	"git.ekzyis.com/ekzyis/nip44"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"

	"github.com/ably/ably-go/ably"

	"github.com/PuerkitoBio/goquery"
)

func keepsome() {
	_ = nostr.Event{}
	_ = nip19.Decode
}

// 一次先少发送几个relay，
// todo 二次直接全部广播到所有relay
// 0 disable, 1 inhook, 2 broadcast
var nostrrelays = map[string]int{
	// nostr bostr bouncer
	// "wss://bostr.lecturify.net": 1, // but readonly for default, write need auth

	"wss://relay.nostr.net":          1,
	"wss://nostr-03.dorafactory.org": 1,
	"wss://relay.mostr.pub":          0, // blocked: the event doesn't match the allowed filters
	"wss://staging.yabu.me":          0, // blocked: ASN 16509 not allowed
	"wss://relay.leligobit.link":     0, // no such host
	// "wss://relay.lightningassets.art":   1, // error opening websocket to
	"wss://relay.shitforce.one":  1,
	"wss://nostrsgp.notribe.net": 0, // failed to dial: operation was canceled 5s
	// "wss://newperspectives.duckdns.org": 1, // error opening websocket to
	"wss://nostr-02.yakihonne.com": 1, // cannot sendmsg
	"wss://nostr.coinfund.app":     0, // Rate limit exceeded. Please try again later,Event kind 42 is not allowed

	// asia
	"wss://relay.earthly.land": 1,
	"wss://relay2.denostr.com": 1,
	// "wss://relay.nostr.wirednet.jp": 1, //  failed to dial
	"wss://nostr.okaits7534.net":   0, // Received unexpected status code (502 Bad Gateway)
	"wss://nostr.tbai.me:592":      1,
	"wss://relay.beta.fogtype.com": 0, // blocked: pubkey is not allowed
	"wss://th2.nostr.earnkrub.xyz": 0, //failed to dial: operation was cancele
	"wss://nostr.ser1.net":         0, // blocked: pubkey is not allowed
	"wss://nostr.zoel.network":     1,
	"wss://nostr.hankhub.net":      0, //blocked: pubkey is not allowed
	"wss://relay.siamstr.com":      1,
	"wss://relay.nostrassets.com":  1,
	"wss://nostr.lbdev.fun":        1,

	"wss://relay.nostr.nu":            0, // blocked: pubkey not admitted
	"wss://nostr.cheeserobot.org":     1, //failed to dial: context deadline exceeded
	"wss://relay.damus.io":            1,
	"wss://nostr.fmt.wiz.biz":         1, //
	"wss://nostr.middling.mydns.jp":   1,
	"wss://nostr.mom":                 1,
	"wss://nostr.semisol.dev":         0, // blocked: not on white-list
	"wss://relay.snort.social":        0, // no active subscription
	"wss://btc.klendazu.com":          0, // blocked: NIP-05 verification needed
	"wss://knostr.neutrine.com":       0, // blocked: pubkey not admitted
	"wss://nostr.cercatrova.me":       1,
	"wss://nostr-01.bolt.observer":    0, // failed to dial: context canceled
	"wss://nostr.einundzwanzig.space": 1,
	"wss://nostr.noones.com":          1, // No space left on device, unexpected HTTP response status: 502
	// "wss://nostr.pobblelabs.org":          1, //context deadline exceeded
	"wss://nostrrelay.com":                0, // mdb_txn_commit: No space left on device
	"wss://nostr.roundrockbitcoiners.com": 1,
	"wss://offchain.pub":                  0, //Policy violated and pubkey is not in our web of trust

	"wss://relay.stoner.com":           0, // blocked: pubkey is not allowed
	"wss://nos.lol":                    2, // msg: pow: 28 bits needed. (3)
	"wss://relay.lexingtonbitcoin.org": 0, //blocked: pubkey is not allowed
	"wss://relay-pub.deschooling.us":   0, //context deadline exceeded
	// "wss://nostr.blockpower.capital":   2, //  failed to dial
	"wss://nostr.ch3n2k.com":      0, // blocked: pubkey is not allowed
	"wss://relay.nostromo.social": 2,
	"wss://relay.nostrcheck.me":   0, //blocked: pubkey not allowed
	"wss://relay.nostr.vet":       0, // context deadline exceeded
	"wss://relay.nostr.bg":        2,
	"wss://nostr.oxtr.dev":        2,

	"wss://lightningrelay.com":     0, //blocked: pubkey is not allowed
	"wss://at.nostrworks.com":      0, //blocked: pubkey not admitted
	"wss://nostr.bch.ninja":        0, // blocked: pubkey is not allowed
	"wss://nostr.bitcoiner.social": 0, // Policy violated and pubkey is not in our web of trust
	"wss://nostr.easydns.ca":       0, //blocked: pubkey not allowed
	// "wss://nostr.nodeofsven.com":        2, // context deadline exceeded
	"wss://nostr-pub.semisol.dev":       0, //blocked: not on white-list
	"wss://nostr-relay.bitcoin.ninja":   0, //blocked: pubkey is not allowed
	"wss://nostr-relay.derekross.me":    0, //blocked: pubkey is not allowed
	"wss://nostr-relay.schnitzel.world": 0, //context deadline exceeded
	"wss://nostr.sectiontwo.org":        0, //blocked: pubkey is not allowed
	"wss://nostr.slothy.win":            0, //blocked: pubkey not admitted
	"wss://nostr.swiss-enigma.ch":       2, // failed to dial: dial tcp: lookup
	"wss://nostr-verif.slothy.win":      0, //blocked: NIP-05 verification needed
	"wss://nostr.vulpem.com":            2, // limitation.max_limit 300
	"wss://relay.farscapian.com":        0, //blocked: pubkey is not allowed
	"wss://relay.minds.com/nostr/v1/ws": 0, //failed with status code 404
	"wss://relay.n057r.club":            0, //blocked: pubkey is not allowed
	// "wss://relay.nostr.ro":                2, // x509: certificate has expired
	"wss://relay.oldcity-bitcoiners.info": 0, //blocked: pubkey is not allowed
	"wss://relay.sovereign-stack.org":     0, //blocked: pubkey is not allowed
	// "wss://nostr.mining.sc":               2, // relay experienced an error
	"wss://relay.noswhere.com": 0, //blocked: read-only relay
}

/*
https://nostr.watch/relays/find#public
*/

// todo connection pool
var nostrrelayconns = map[string]*nostr.Relay{}
var nostrrelayconnsmu sync.RWMutex

type nostrrelayprop struct {
	rname    string
	crcval   uint64
	weight   int
	errcnt   int64
	lasterr  error
	errmap   cmap.ConcurrentMap[string, int] // err.Error() => count
	totcnt   int64
	totcontm time.Duration
	totpubtm time.Duration

	nips   cmap.ConcurrentMap[string, bool]
	isro   bool
	isauth bool
	group  int

	isblock bool
	country string
}

type nostrrelayman struct {
	totprop  nostrrelayprop
	rlyprops cmap.ConcurrentMap[string, *nostrrelayprop]
	conns    cmap.ConcurrentMap[string, *nostr.Relay]
}

func newnostrrelayprop(rname string) *nostrrelayprop {
	me := &nostrrelayprop{}
	me.rname = rname
	me.errmap = cmap.New[int]()
	me.nips = cmap.New[bool]()
	return me
}

var nsrlym = newnostrrelayman()

func newnostrrelayman() *nostrrelayman {
	m := &nostrrelayman{}
	m.totprop = *newnostrrelayprop("all")
	m.rlyprops = cmap.New[*nostrrelayprop]()
	m.conns = cmap.New[*nostr.Relay]()

	ht := crc64.MakeTable(crc64.ISO)
	for k, v := range nostrrelays {
		prop := newnostrrelayprop(k)
		prop.crcval = crc64.Checksum([]byte(k), ht)
		prop.group = v

		m.rlyprops.Set(k, prop)
	}

	return m
}

// //////
func (me *nostrrelayprop) emitconn(err error, btime time.Time) {
	atomic.AddInt64((*int64)(&me.totcontm), int64(time.Since(btime)))
	atomic.AddInt64(&me.totcnt, 1)
	if err != nil {
		atomic.AddInt64(&me.errcnt, 1)
		curval, _ := me.errmap.Get(err.Error())
		curval += 1
		me.errmap.Set(err.Error(), curval)
	}
}
func (me *nostrrelayprop) emitreconn(err error, btime time.Time) {

}
func (me *nostrrelayprop) emitpub(err error, btime time.Time) {
	atomic.AddInt64((*int64)(&me.totcontm), int64(time.Since(btime)))
	atomic.AddInt64(&me.totcnt, 1)
	if err != nil {
		atomic.AddInt64(&me.errcnt, 1)
		curval, _ := me.errmap.Get(err.Error())
		curval += 1
		me.errmap.Set(err.Error(), curval)
	}
}

// //////////

func (me *nostrrelayman) emitconn(err error, rname string, btime time.Time) {
	prop, ok := me.rlyprops.Get(rname)
	if !ok {
		// wtf
	}
	prop.emitconn(err, btime)
	me.totprop.emitconn(err, btime)
}
func (me *nostrrelayman) emitreconn(err error, rname string, btime time.Time) {

}

func (me *nostrrelayman) emitpub(err error, rname string, btime time.Time) {
	prop, ok := me.rlyprops.Get(rname)
	if !ok {
		// wtf
	}
	prop.emitpub(err, btime)
	me.totprop.emitpub(err, btime)
}

/////////////////

// todo
func NostrSendFile() {

}

const (
	inlinesendcnt = 4
	broadcastcnt  = 7
	allvalidcnt   = 5
)

var nostrnametypes = make(map[int][]string)

func init() {
	for name, t := range nostrrelays {
		nostrnametypes[t] = append(nostrnametypes[t], name)
		if t > 0 {
			// 3是所有可用的relay,不分类
			nostrnametypes[3] = append(nostrnametypes[3], name)
		}

	}
}

func selectRelays(rtype int) []string {

	names := nostrnametypes[rtype]
	var results []string

	var num = gopp.IfElse(rtype == 2, broadcastcnt, inlinesendcnt).(int)
	num = gopp.IfElseInt(rtype == 3, allvalidcnt, num)
	num = gopp.IfElse(num > len(names), len(names), num).(int)

	for i := 0; i < 10000; i++ {
		v := mrand.Int31n(int32(len(names)))
		if v < 0 {
			continue
		}
		name := names[v]
		if !slices.Contains(results, name) {
			results = append(results, name)
		}
		if len(results) >= num {
			break
		}
	}

	return results
}

// todo
// return succ relays,
func nostrSendtoRelayPoolParrall(ev *nostr.Event, rtype int) ([]string, string, error) {
	var relaynames = selectRelays(rtype)
	return nostrSendtoRelaysParrall(ev, rtype, relaynames)
}
func nostrSendtoRelaysParrall(ev *nostr.Event, rtype int, relaynames []string) ([]string, string, error) {
	// publish the event to two relays
	var nowt = time.Now()
	var evr = *ev
	var err error
	var succnum, errnum int
	// var relaynames = selectRelays(rtype)
	var succrelays []string

	type sendrespst struct {
		url   string
		relay *nostr.Relay
		err   error
	}
	var resch = make(chan *sendrespst, len(nostrrelays))

	var sendroutine = func(ch chan *sendrespst, url string, relay *nostr.Relay, ctx context.Context) {
		var resp = &sendrespst{url: url}

		var err error
		oldok := relay != nil
		if !oldok || !relay.IsConnected() {
			var btime = time.Now()
			if true {
				relay = nostr.NewRelay(ctx, url)
				tlscfg := tls.Config{}
				tlscfg.InsecureSkipVerify = true
				err = relay.ConnectWithTLS(ctx, &tlscfg)
			} else {
				relay, err = nostr.RelayConnect(ctx, url)
			}
			gopp.ErrPrint(err, url, time.Since(btime))
			nsrlym.emitconn(err, url, btime)
			if err != nil {
				resp.err = err
				ch <- resp
				return
			}
		}

		// publish default timeout 7secs
		var btime = time.Now()
		err = relay.Publish(ctx, evr)
		gopp.ErrPrint(err, url, time.Since(btime))
		nsrlym.emitpub(err, url, btime)
		if err != nil {
			relay.Close()
		} else {
			resp.relay = relay
		}
		resp.err = err
		ch <- resp
	}
	for _, url := range relaynames {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		relay, oldok := nostrrelayconns[url]
		_ = oldok
		go sendroutine(resch, url, relay, ctx)
		time.Sleep(123 * time.Millisecond)
		// fmt.Printf("published to %s\n", url)
	}

	var resps = map[string]*sendrespst{}
	for i := 0; i < len(relaynames); i++ {
		select {
		case <-time.After(6*time.Second - time.Since(nowt)):
		case r := <-resch:
			resps[r.url] = r
		}
	}

	for _, url := range relaynames {
		resp, ok := resps[url]
		if ok {
			if resp.err == nil {
				succnum++
				nostrrelayconns[url] = resp.relay
				succrelays = append(succrelays, url)
			} else {
				delete(nostrrelayconns, url)
			}
		} else {
			delete(nostrrelayconns, url)
		}
	}

	errnum = len(relaynames) - succnum
	var resline = fmt.Sprintf("rtype=%d, succ=%d, err=%d", rtype, succnum, errnum)

	if succnum == 0 {
		err = fmt.Errorf("all relay faild %s", resline)
		gopp.ErrPrint(err, rtype, relaynames, resline)
		time.Sleep(123 * time.Millisecond)
		// resline, err = nostrSendtoRelayPoolTry2(ev, rtype)
	} else {
		err = nil
	}
	return succrelays, resline, err
}

// Depcreated: use other instead
func nostrSendtoRelayPooldep(ev *nostr.Event, rtype int) (string, error) {
	// publish the event to two relays

	var evr = *ev
	var err error
	var succnum, errnum int
	var relaynames = selectRelays(rtype)
	for _, url := range relaynames {
		ctx := context.Background()
		var relay *nostr.Relay
		relay, oldok := nostrrelayconns[url]
		if !oldok || !relay.IsConnected() {
			relay, err = nostr.RelayConnect(ctx, url)
			if err != nil {
				log.Println(url, err)
				errnum++
				continue
			}
		}

		// publish default timeout 7secs
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := relay.Publish(ctx, evr); err != nil {
			relay.Close()
			log.Println(url, err)
			if oldok {
				delete(nostrrelayconns, url)
			}
			errnum++
			continue
		}
		if !oldok {
			nostrrelayconns[url] = relay
		}

		// fmt.Printf("published to %s\n", url)
		succnum++
	}
	var resline = fmt.Sprintf("rtype=%d, succ=%d, err=%d", rtype, succnum, errnum)

	if succnum == 0 {
		err = fmt.Errorf("all relay faild %s", resline)
		log.Println(err)

		time.Sleep(123 * time.Millisecond)
		resline, err = nostrSendtoRelayPoolTry2(ev, rtype)
	} else {
		err = nil
	}
	return resline, err
}

// the same as 1
func nostrSendtoRelayPoolTry2(ev *nostr.Event, rtype int) (string, error) {
	// publish the event to two relays
	var evr = *ev
	var err error
	var succnum, errnum int
	var relaynames = selectRelays(rtype)
	for _, url := range relaynames {
		ctx := context.Background()
		var relay *nostr.Relay
		relay, oldok := nostrrelayconns[url]
		if !oldok || !relay.IsConnected() {
			relay, err = nostr.RelayConnect(ctx, url)
			if err != nil {
				log.Println(url, err)
				errnum++
				continue
			}
		}

		// publish default timeout 7secs
		if err := relay.Publish(ctx, evr); err != nil {
			relay.Close()
			log.Println(url, err)
			if oldok {
				delete(nostrrelayconns, url)
			}
			errnum++
			continue
		}
		if !oldok {
			nostrrelayconns[url] = relay
		}

		// fmt.Printf("published to %s\n", url)
		succnum++
	}
	var resline = fmt.Sprintf("rtype=%d, succ=%d, err=%d", rtype, succnum, errnum)

	if succnum == 0 {
		err = fmt.Errorf("all relay faild %s", resline)
		log.Println(err)
	} else {
		err = nil
	}
	return resline, err
}

// 用于在包外存储这个类型的变量
type NostrEvent = nostr.Event

func NostrBroadcastEvent(evt *NostrEvent, allrelays bool) ([]string, error) {
	var rtype = gopp.IfElseInt(allrelays, 3, 1)
	relays, resline, err := nostrSendtoRelayPoolParrall(evt, rtype)
	log.Println(resline, err, rtype, relays)
	return relays, err
}
func NostrBroadcastEventManualRelays(evt *NostrEvent, relaynames []string) ([]string, error) {
	var rtype = -1
	// var rtype = gopp.IfElseInt(allrelays, 3, 1)
	relays, resline, err := nostrSendtoRelaysParrall(evt, rtype, relaynames)
	log.Println(resline, err, rtype)
	return relays, err
}

func NostrResignEvent(seckey string, evp *NostrEvent) error {
	var yt002seckey = seckey
	prefix, skval, err := nip19.Decode(yt002seckey)
	var skhex = skval.(string)
	gopp.ErrPrint(err, prefix, skval, skhex)
	if err != nil {
		return err
	}
	evp.CreatedAt = nostr.Now()
	return evp.Sign(skhex)
}

// todo go get github.com/PuerkitoBio/goquery
var _ = (*goquery.Document)(nil)

// https://njump.me/event...
// noteid hex format
// return seen relays
// 对于新发的帖子有时候不可用，这个方法也要废弃了
func NostrNjumpEventRelays(noteid string) ([]string, error) {
	evtenc := NostrEncodeEventEntity(noteid)
	var hturl = "https://njump.me/" + evtenc
	log.Println(noteid, hturl)
	resp, err := fedcom.HttpGetText(hturl, nil, "", nil)
	gopp.ErrPrint(err, noteid, hturl)
	if err != nil {
		return nil, err
	}

	// parse reponse html
	// href="/r/wss://relay.nostr.bg"
	re := regexp.MustCompile("href=\"/r/wss://([^\"]+)\"")
	mats := re.FindAllStringSubmatch(resp, -1)
	// log.Println(mats)

	var relays []string
	for _, vec := range mats {
		relays = append(relays, "wss://"+vec[1])
	}
	gopp.TruePrint(relays == nil, noteid, hturl, len(resp), gopp.SubStr(resp, 256))

	return relays, nil
}

// can used in https://njump.me/
func NostrEncodeEventEntity(evid string) string {
	/*
		Can't find the event in the relays. Try getting an `nevent1` code with relay hints.
		error fetching event: couldn't find this nevent, did you include relay or author hints in it?
	*/
	var relays = []string{
		"wss://relay.nostr.band",
		"wss://nostr.lol",
	}
	evtenc, err := nip19.EncodeEvent(evid, relays, "")
	gopp.ErrPrint(err, evtenc)
	return evtenc
}

// can used in https://njump.me/
func NostrEncodeNoteEntity(noteevid string) string {
	evtenc, err := nip19.EncodeNote(noteevid)
	gopp.ErrPrint(err, noteevid)
	return evtenc
}

// can used in https://njump.me/
func NostrEncodePubkeyEntity(pubkey string) string {
	evtenc, err := nip19.EncodePublicKey(pubkey)
	gopp.ErrPrint(err, evtenc)
	return evtenc
}

// for send privmsg in public channel
func NostrCustomEncryptContent(chanhex string, plaintext string) (string, error) {
	chmd5 := gopp.Md5Str(chanhex)
	block, err := aes.NewCipher([]byte(chmd5))
	gopp.ErrPrint(err, len(chmd5), "either 16, 24, or 32 bytes", chmd5)

	// Never use more than 2^32 random nonces with a given key because of the risk of a repeat.
	nonce := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		panic(err.Error())
	}

	aesgcm, err := cipher.NewGCM(block)
	gopp.ErrPrint(err)
	if err != nil {
		// panic(err.Error())
		return "", err
	}

	ciphertext := aesgcm.Seal(nil, nonce, []byte(plaintext), nil)
	// fmt.Printf("%x\n", ciphertext)
	enctxt := gopp.Base62Encode(string(ciphertext))
	return enctxt, nil
}
func NostrCustomDecryptContent(chanhex string, enctxt string) {

}

func NostrEventDupNoextra(ev *NostrEvent) *NostrEvent {
	ev2 := *ev
	ev2.RemoveExtra("myrelays")
	return &ev2
}

func NostrPackDeleteNote(seckey string, evid string) (*NostrEvent, error) {
	return NostrPackDeleteNoteDelay(seckey, evid, 0)
}
func NostrPackDeleteNoteDelay(seckey string, evid string, delay time.Duration) (*NostrEvent, error) {
	var yt002seckey = seckey
	prefix, skval, err := nip19.Decode(yt002seckey)
	var skhex = skval.(string)
	gopp.ErrPrint(err, prefix, skval, skhex)
	if err != nil {
		return nil, err
	}
	pubkeyhex, _ := nostr.GetPublicKey(skhex)

	// https://github.com/nostr-protocol/nips/blob/master/09.md
	// var nip5id = "ytgod02@envsh.github.io"
	var nev = nostr.Event{
		Kind:      nostr.KindDeletion, // 5,
		PubKey:    pubkeyhex,
		Content:   "deleted." + gopp.SubStr(evid, 9),
		CreatedAt: nostr.Now(),
		Tags: nostr.Tags{
			nostr.Tag{"e", evid},
			// nostr.Tag{"e", evid},
			// nostr.Tag{"a", fmt.Sprintf("5:%s:whatsthis", pubkeyhex)},
			// nostr.Tag{"a", fmt.Sprintf("5:%s:%s", pubkeyhex, nip5id)},
			// ["a", "<kind>:<pubkey>:<d-identifier>"]
		},
	}
	if delay != 0 {
		nev.CreatedAt += nostr.Timestamp(delay.Seconds())
	}

	err = nev.Sign(skhex)
	gopp.ErrPrint(err)
	nev.GetID()

	return &nev, err
}

// 如果不这么做的话，就需要自己记录发布到哪些relay了
// depcrated
func NostrDeleteNoteViaNjump(seckey string, evid string) error {

	relays, err := NostrNjumpEventRelays(evid)
	gopp.ErrPrint(err, evid)
	if err != nil {
		return err
	}
	if len(relays) == 0 {
		return fmt.Errorf("cannot get event relays %s", evid)
	}

	evp, err := NostrPackDeleteNote(seckey, evid)
	gopp.ErrPrint(err, seckey, evid)
	if err != nil {
		return err
	}

	_, resp, err := nostrSendtoRelaysParrall(evp, -1, relays)
	log.Println("notimpl nip9", err, evid, resp, relays)
	return err
}

func NostrDeleteNote(seckey string, evid string) error {
	evp, err := NostrPackDeleteNote(seckey, evid)
	gopp.ErrPrint(err, seckey, evid)
	if err != nil {
		return err
	}

	resp, err := nostrSendtoRelayPooldep(evp, 1)
	log.Println("notimpl nip9", err, evid, resp)
	return err
}

// todo image, video, file

// seckey show format
// peerpubs show format
// return eventid
func NostrSendtoPeerMap(seckey string, peerpubkeys map[string]string, msg string) ([]string, error) {
	// log.Println(seckey, peerpubkeys)
	var errlog string
	var evtids []string
	for name, pubkey := range peerpubkeys {
		evtid, err := NostrSendtoPeer(seckey, pubkey, msg)
		if err != nil {
			errlog += " " + name + ": " + err.Error()
		} else {
			evtids = append(evtids, evtid)
		}
	}
	if len(errlog) == 0 {
		return evtids, nil
	}
	return nil, errors.New(errlog)
}

// seckey show format
// peerpubs show format
// return eventid
func NostrSendtoPeerList(seckey string, peerpubkeys []string, msg string) ([]string, error) {

	var errlog string
	var evtids []string
	for _, pubkey := range peerpubkeys {
		evtid, err := NostrSendtoPeer(seckey, pubkey, msg)
		if err != nil {
			errlog += err.Error()
		} else {
			evtids = append(evtids, evtid)
		}
	}
	if len(errlog) == 0 {
		return evtids, nil
	}
	return nil, errors.New(errlog)

}

// seckey show format
// peerpub show format
// return eventid
func NostrPackPeerEvent(seckey string, peerpubkey string, msg string) (*NostrEvent, error) {
	var yt002seckey = seckey
	prefix, skval, err := nip19.Decode(yt002seckey)
	var skhex = skval.(string)
	gopp.ErrPrint(err, skval, prefix)
	if err != nil {
		return nil, err
	}
	if false {
		pub, _ := nostr.GetPublicKey(skval.(string))
		log.Println("pubkeyhex:", pub)
		pkshow, _ := nip19.EncodePublicKey(pub)
		log.Println("pubkeyshow:", pkshow)
		// os.Exit(0)
	}
	pubkey, _ := nostr.GetPublicKey(skhex)

	_, peerpubhex, err := nip19.Decode(peerpubkey)
	if err != nil {
		return nil, err
	}
	peerpubhexstr := peerpubhex.(string)
	//log.Println(seckey, peerpubkey, peerpubhexstr)
	sharekey, err := nip04.ComputeSharedSecret(peerpubhexstr, skhex)
	if err != nil {
		return nil, err
	}
	encmsg, err := nip04.Encrypt(msg, sharekey)
	if err != nil {
		return nil, err
	}

	ev := nostr.Event{
		PubKey:    pubkey,
		CreatedAt: nostr.Now(),
		//Kind:      nostr.KindTextNote,
		Kind:    nostr.KindEncryptedDirectMessage,
		Tags:    nil,
		Content: encmsg, // "Hello nostr World!" + msg,
	}
	if len(peerpubhexstr) != 64 {
		log.Println("peerpubhex must 64 bytes", peerpubhex)
	}
	var tag1 = nostr.Tag{"p", peerpubhexstr, ""}
	ev.Tags = nostr.Tags{tag1}
	// ev.SetExtra("srcid", "todooo")
	// log.Println(ev)

	// calling Sign sets the event ID field and the event Sig field
	err = ev.Sign(skhex)
	// bdata, err := ev.MarshalJSON()
	// log.Println(err, string(bdata))
	if err != nil {
		return nil, err
	}

	return &ev, nil
}

// seckey show format
// peerpubkeys show format
// return eventid
func NostrPackPeersEvent(seckey string, peerpubkeys []string, msg string) (*NostrEvent, error) {
	var yt002seckey = seckey
	prefix, skval, err := nip19.Decode(yt002seckey)
	var skhex = skval.(string)
	gopp.ErrPrint(err, skval, prefix)
	if err != nil {
		return nil, err
	}
	if false {
		pub, _ := nostr.GetPublicKey(skval.(string))
		log.Println("pubkeyhex:", pub)
		pkshow, _ := nip19.EncodePublicKey(pub)
		log.Println("pubkeyshow:", pkshow)
		// os.Exit(0)
	}
	pubkey, _ := nostr.GetPublicKey(skhex)

	ev := nostr.Event{
		PubKey:    pubkey,
		CreatedAt: nostr.Now(),
		//Kind:      nostr.KindTextNote,
		// Kind:    nostr.KindEncryptedDirectMessage,
		Kind:    14,
		Tags:    nil,
		Content: msg, // encmsg, // "Hello nostr World!" + msg,
	}

	// var tag1 = nostr.Tag{"p", peerpubhexstr, ""}
	// ev.Tags = nostr.Tags{tag1}
	// ev.SetExtra("srcid", "todooo")
	// log.Println(ev)
	// ev.Tags = append(ev.Tags, nostr.Tag{"subject", "YTBLP.nostr.Priv", ""})
	for _, peerpk := range peerpubkeys {
		_, peerpubhex, err := nip19.Decode(peerpk)
		if err != nil {
			return nil, err
		}
		peerpubhexstr := peerpubhex.(string)
		//log.Println(seckey, peerpubkey, peerpubhexstr)
		if len(peerpubhexstr) != 64 {
			log.Println("peerpubhex must 64 bytes", peerpubhex)
		}
		var tag1 = nostr.Tag{"p", peerpubhexstr}
		ev.Tags = append(ev.Tags, tag1)
		// tag1 = nostr.Tag{"e", peerpubhexstr, "", "reply"}
		// ev.Tags = append(ev.Tags, tag1)
		// tag1 = nostr.Tag{"p", peerpubhexstr, "", "mention"}
		// ev.Tags = append(ev.Tags, tag1)
	}

	// calling Sign sets the event ID field and the event Sig field
	err = ev.Sign(skhex)
	// bdata, err := ev.MarshalJSON()
	// log.Println(err, string(bdata))
	if err != nil {
		return nil, err
	}

	return &ev, nil
}

func NostrPackSealedGossipEvent(evo *nostr.Event) (*NostrEvent, error) {
	ev, err := nip13.Generate(evo, 0, 6*time.Hour)
	gopp.ErrPrint(err)
	return ev, err
}

func NostrSendtoPeer(seckey string, peerpubkey string, msg string) (string, error) {
	evp, err := NostrPackPeerEvent(seckey, peerpubkey, msg)
	gopp.ErrPrint(err, seckey, peerpubkey, len(msg), gopp.SubStr(msg, 64))

	resline, err := nostrSendtoRelayPooldep(evp, 1)
	if err != nil {
		return "", err
	}
	log.Println(resline, evp.GetID())
	return evp.GetID(), nil
	// return fmt.Errorf("%s %v", resline, err)
}

func NostrMustSkhex(seckey string) string {
	var yt002seckey = seckey
	prefix, val, err := nip19.Decode(yt002seckey)
	gopp.ErrPrint(err, prefix, seckey)
	var skhex = val.(string)
	return skhex
}
func NostrMustPkhex(pubkey string) string {
	var yt002pubkey = pubkey
	prefix, val, err := nip19.Decode(yt002pubkey)
	gopp.ErrPrint(err, prefix, pubkey)
	var pkhex = val.(string)
	return pkhex
}

// todo
func NostrPackPrivchanEvent(seckey string, privchanhex string, msg string, expire time.Duration, utags map[string]string) (*NostrEvent, error) {
	var yt002seckey = seckey
	prefix, val, err := nip19.Decode(yt002seckey)
	var skhex = val.(string)
	gopp.ErrPrint(err, val, prefix)
	if false {
		pub, _ := nostr.GetPublicKey(val.(string))
		log.Println("pubkeyhex:", pub)
		pkshow, _ := nip19.EncodePublicKey(pub)
		log.Println("pubkeyshow:", pkshow)
		// os.Exit(0)
	}
	pubkey, _ := nostr.GetPublicKey(skhex)

	ev := nostr.Event{
		PubKey:    pubkey,
		CreatedAt: nostr.Now(),
		//Kind:      nostr.KindTextNote,
		Kind:    1059,
		Tags:    nil,
		Content: "Hello nostr World!" + msg, // override below
	}
	if len(privchanhex) != 64 {
		log.Println("privchanhex must 64 bytes", privchanhex)
	}
	var tag1 = nostr.Tag{"p", privchanhex}
	ev.Tags = nostr.Tags{tag1}
	if expire > 0 {
		tag1 = nostr.Tag{"expiration", fmt.Sprintf("%v", ev.CreatedAt+nostr.Timestamp(expire.Seconds()))}
		ev.Tags = append(ev.Tags, tag1)
	}
	NostrAddCommTags(&ev)

	// todo
	// https://github.com/paulmillr/nip44/tree/main/go
	// https://github.com/studiokaiji/go-nostr/tree/master/nip44
	// ev.Content = nip44Encrpt(ev.Content)
	if false {
		rawprivkey, err := hex.DecodeString(val.(string))
		gopp.ErrPrint(err, val)
		var sndprivkey *secp256k1.PrivateKey
		sndprivkey = secp256k1.PrivKeyFromBytes(rawprivkey)
		log.Println(len(sndprivkey.Serialize()), (sndprivkey.Serialize()))
		rawprivchan, err := hex.DecodeString(privchanhex)
		gopp.ErrPrefix(err, privchanhex)
		if err != nil {
			return nil, err
		}
		rawprivchan = append([]byte{0x03}, rawprivchan...) // Compressed
		var rcvpubkey *secp256k1.PublicKey
		rcvpubkey, err = secp256k1.ParsePubKey(rawprivchan)
		gopp.ErrPrint(err, privchanhex) // malformed public key: invalid length: 32
		if err != nil {
			return nil, err
		}
		log.Println(sndprivkey == nil, rcvpubkey == nil)
		convkey := nip44.GenerateConversationKey(sndprivkey, rcvpubkey)
		encmsg, err := nip44.Encrypt(convkey, msg, nil)
		gopp.ErrPrint(err)
		ev.Content = encmsg
	}
	{
		shsec, err := ComputeSharedSecret(privchanhex, skhex)
		gopp.ErrPrint(err, privchanhex, skhex)
		// log.Println(string(shsec))
		encmsg, err := Encrypt(msg, shsec)
		gopp.ErrPrint(err)
		ev.Content = encmsg
	}

	// calling Sign sets the event ID field and the event Sig field
	err = ev.Sign(skhex)
	gopp.ErrPrint(err, seckey, privchanhex, len(msg), gopp.SubStr(msg, 64))

	return &ev, err
}

// NostrUnpackPrivchanEvent

func NostrDecrypt1059Event(seckey string, privchanhex string, msg string) (string, error) {
	// gopp.Infop("envsec", os.Getenv("nostrseckey"), "seckey", seckey, "privchanhex", privchanhex, len(msg))
	var yt002seckey = seckey
	prefix, val, err := nip19.Decode(yt002seckey)
	var skhex = val.(string)
	gopp.ErrPrint(err, val, prefix)

	shsec, err := ComputeSharedSecret(privchanhex, skhex)
	gopp.ErrPrint(err, privchanhex, skhex)
	// log.Println(string(shsec))
	decmsg, err := Decrypt(msg, shsec)
	gopp.ErrPrint(err, privchanhex, skhex)

	return decmsg, err
}

// Decreated: use xxx instead
func ccNostrSendtoPrivateChannel(seckey string, privchanhex string, msg string) {
	evp, err := NostrPackPrivchanEvent(seckey, privchanhex, msg, 0, nil)
	gopp.ErrPrint(err, seckey, privchanhex, len(msg), gopp.SubStr(msg, 64))
	if err != nil {
		return
	}

	bdata, err := evp.MarshalJSON()
	log.Println(err, string(bdata))

	// publish the event to two relays
	ctx := context.Background()
	for url, _ := range nostrrelays {
		relay, err := nostr.RelayConnect(ctx, url)
		if err != nil {
			fmt.Println(err)
			continue
		}
		if err := relay.Publish(ctx, *evp); err != nil {
			fmt.Println(err)
			continue
		}

		fmt.Printf("published to %s\n", url)

	}
}

func NostrPackPubchanEvent(seckey string, pubchanhex string, msg string, utags map[string]string) (*NostrEvent, error) {
	var yt002seckey = seckey
	prefix, val, err := nip19.Decode(yt002seckey)
	var sk = val.(string)
	gopp.ErrPrint(err, val, prefix)
	if err != nil {
		return nil, err
	}
	if false {
		pub, _ := nostr.GetPublicKey(val.(string))
		log.Println("pubkeyhex:", pub)
		pkshow, _ := nip19.EncodePublicKey(pub)
		log.Println("pubkeyshow:", pkshow)
		// os.Exit(0)
	}
	pubkey, _ := nostr.GetPublicKey(sk)

	ev := nostr.Event{
		PubKey:    pubkey,
		CreatedAt: nostr.Now(),
		//Kind:      nostr.KindTextNote,
		Kind:    nostr.KindChannelMessage,
		Tags:    nil,
		Content: msg,
	}
	if len(pubchanhex) != 64 {
		log.Panic("pubchanhex must 64 bytes", pubchanhex)
	}
	var tag1 = nostr.Tag{"e", pubchanhex, "", "root"}
	ev.Tags = nostr.Tags{tag1}
	tag1 = nostr.Tag{"usertagname", "tododododood"}
	ev.Tags = append(ev.Tags, tag1)

	NostrAddCommTags(&ev)

	if strings.HasPrefix(pubchanhex, "c3349941c0bb305d") ||
		strings.HasPrefix(pubchanhex, "a8affcd4291f") {
		tag1 = nostr.Tag{"expiration", fmt.Sprintf("%v", nostr.Now()+99*24*3600)}
		ev.Tags = append(ev.Tags, tag1)
	}

	for key, val := range utags {
		if false { // invalid: "[1].srcidpp" is not allowed
			tag1 = nostr.Tag{key, val}
			ev.Tags = append(ev.Tags, tag1)
		}
	}
	// ev.SetExtra("srcidpp", "todooo") // 似乎无效

	// calling Sign sets the event ID field and the event Sig field
	err = ev.Sign(sk)
	// bdata, err := ev.MarshalJSON()
	// log.Println(err, string(bdata))
	if err != nil {
		return nil, err
	}

	return &ev, nil
}

func NostrAddCommTags(ev *nostr.Event) {
	tag1 := nostr.Tag{"d", fedcom.RandUuid()} // can multi
	ev.Tags = append(ev.Tags, tag1)
	tag1 = nostr.Tag{"version", "0.0.1"}
	ev.Tags = append(ev.Tags, tag1)
	tag1 = nostr.Tag{"image", "https://image-tag/0.0.1", "123x123"}
	ev.Tags = append(ev.Tags, tag1)
	tag1 = nostr.Tag{"location", "location-tag-0.0.1"}
	ev.Tags = append(ev.Tags, tag1)
	tag1 = nostr.Tag{"r", "https://r-tag/0.0.1"} // can multi
	ev.Tags = append(ev.Tags, tag1)
	tag1 = nostr.Tag{"summary", "https://summary-tag/0.0.1"}
	ev.Tags = append(ev.Tags, tag1)
	tag1 = nostr.Tag{"web", "https://web-tag/0.0.1"}
	ev.Tags = append(ev.Tags, tag1)
	tag1 = nostr.Tag{"title", "foobartitle"}
	ev.Tags = append(ev.Tags, tag1)
	tag1 = nostr.Tag{"price", "0.5", "USD"}
	ev.Tags = append(ev.Tags, tag1)
}

// seckey show format
func NostrSendtoPublicChannel(seckey string, pubchanhex string, msg string, utags map[string]string) (*NostrEvent, error) {
	evp, err := NostrPackPubchanEvent(seckey, pubchanhex, msg, utags)
	gopp.ErrPrint(err, seckey, pubchanhex, len(msg), gopp.SubStr(msg, 64))
	if err != nil {
		return evp, err
	}

	resline, err := nostrSendtoRelayPooldep(evp, 1)
	log.Println(err, resline)
	if err != nil {
		return evp, err
	}
	return evp, nil
	// return fmt.Errorf("%s %v", resline, err)
}

func NostrPackTimelineEvent(seckey string, msg string) (*NostrEvent, error) {
	var yt002seckey = seckey
	prefix, val, err := nip19.Decode(yt002seckey)
	var sk = val.(string)
	gopp.ErrPrint(err, val, prefix)
	if err != nil {
		return nil, err
	}
	if false {
		pub, _ := nostr.GetPublicKey(val.(string))
		log.Println("pubkeyhex:", pub)
		pkshow, _ := nip19.EncodePublicKey(pub)
		log.Println("pubkeyshow:", pkshow)
		// os.Exit(0)
	}
	pub, _ := nostr.GetPublicKey(sk)

	ev := nostr.Event{
		PubKey:    pub,
		CreatedAt: nostr.Now(),
		Kind:      nostr.KindTextNote,
		Tags:      nil,
		Content:   "Hello nostr World!" + msg,
	}

	// calling Sign sets the event ID field and the event Sig field
	err = ev.Sign(sk)

	return &ev, err
}

func NostrPublishTimeline(seckey string, msg string) (*NostrEvent, error) {
	evp, err := NostrPackTimelineEvent(seckey, msg)
	gopp.ErrPrint(err, seckey, len(msg), gopp.SubStr(msg, 64))
	if err != nil {
		return nil, err
	}

	resline, err := nostrSendtoRelayPooldep(evp, 1)

	if err != nil {
		log.Println(err, resline)
	}
	return evp, err
}

func howsubnew() {

}

func samplePublish(msg string) {
	sk := nostr.GeneratePrivateKey()
	pub, _ := nostr.GetPublicKey(sk)

	ev := nostr.Event{
		PubKey:    pub,
		CreatedAt: nostr.Now(),
		Kind:      nostr.KindTextNote,
		Tags:      nil,
		Content:   "Hello nostr World!" + msg,
	}

	// calling Sign sets the event ID field and the event Sig field
	ev.Sign(sk)

	// publish the event to two relays
	ctx := context.Background()
	for _, url := range []string{"wss://nostr.zebedee.cloud", "wss://nostr-pub.wellorder.net"} {
		relay, err := nostr.RelayConnect(ctx, url)
		if err != nil {
			fmt.Println(err)
			continue
		}
		if err := relay.Publish(ctx, ev); err != nil {
			fmt.Println(err)
			continue
		}

		fmt.Printf("published to %s\n", url)
	}
}

//////////////////

// 这种方式可行，但是只针对公开消息，像主线消息，公开群消息，
// 对私有群消息无法获取
func NostrGetEvent(evtid string) (string, error) {
	relays := selectRelays(3)
	// Filter.Matches, slices.Contains(ef.IDs, event.ID)
	// 根据代码判断，id要使用hex格式的
	flt := nostr.Filter{IDs: []string{evtid}}
	flt.Kinds = []int{nostr.KindChannelMessage, nostr.KindTextNote, 13, 14, 1059}
	flt.Limit = 5

	ctx, cancelfn := context.WithTimeout(context.TODO(), 6*time.Second)
	defer cancelfn()
	rpool := nostr.NewSimplePool(context.TODO())
	var evo *nostr.IncomingEvent
	go func() {
		evo = rpool.QuerySingle(ctx, relays, flt)
	}()
	select {
	case <-time.After(7 * time.Second):
	}

	if evo == nil {
		return "", fmt.Errorf("NostrGetEvent %v", http.ErrHandlerTimeout)
	}

	bdata, err := json.Marshal(evo)
	gopp.ErrPrint(err, relays, flt)
	return string(bdata), err
}

var ablyconn *ably.Realtime
var ablylastconnectedtime = gopp.StartTime

func connectably(ablyapikey string) (*ably.Realtime, error) {
	if ablyconn != nil {
		return ablyconn, nil
	}
	// Instantiate the Ably client. Calling ably.WithAutoConnect(false) is optional
	// but ensures that you don't miss state changes.
	client, err := ably.NewRealtime(ably.WithKey(ablyapikey), ably.WithAutoConnect(false))
	gopp.ErrPrint(err, ablyapikey, "/")
	if err != nil {
		return nil, err
	}
	client.Connection.OnAll(func(change ably.ConnectionStateChange) {
		connkeeptime := ""
		if change.Current == ably.ConnectionStateDisconnected {
			connkeeptime = time.Since(ablylastconnectedtime).String()
		}
		log.Printf("Connection event: %s state=%s reason=%s connkeep=%s\n", change.Event, change.Current, change.Reason, connkeeptime)
		if change.Current == ably.ConnectionStateConnected {
			ablylastconnectedtime = time.Now()
		}
	})
	client.Connect()
	ablyconn = client

	return ablyconn, nil
}

// ////////// syncing
func NostrSyncEventsHandler(w http.ResponseWriter, r *http.Request) {
	if true {
		w.Write([]byte("tempo disable is feature"))
		return
	}

	ablyapikey := envcfg.Ablyapikeyrw
	res, err := NostrSyncEvents(ablyapikey, 500*time.Millisecond)
	gopp.ErrPrint(err)
	w.Write([]byte(res))
}

// 可惜无锁 https://github.com/elliotchance/orderedmap

// nostr synced events dedups
var nostrSyncedEventslm = gopp.ListMapNewStr[*nostr.Event]()
var nostrSyncProcAlivest = 0 // 0, 1,2

// 这样非常耗费平台的计算时长，还是要触发，然后goroutine执行，
// 看看goroutine的执行时长会不会计算在内。
// GET /api/nostr/syncevents/
// run about 10s and auto quit
// netlify kill whole process, goroutine will killed also
func NostrSyncEvents(ablyapikey string, mainthdur time.Duration) (string, error) {
	var nowt = time.Now()
	var evtcnter = 0
	var lm = nostrSyncedEventslm

	// ablycli, err := connectably(ablyapikey)
	// gopp.ErrPrint(err, ablyapikey, "/")
	// pubo := ablycli.Channels.Get("nostr.events")

	ablycli, err := ably.NewREST(ably.WithKey(ablyapikey))
	gopp.ErrPrint(err, ablyapikey, "/")
	pubo := ablycli.Channels.Get("nostr.events")
	defer ablycli.Channels.Release("nostr.events")

	evcb := func(ev nostr.IncomingEvent) {
		evtcnter++
		_, ok := lm.Get(ev.ID)
		if !ok {
			lm.Put(ev.ID, nil)
			if lm.Count() > 512 {
				delta := lm.Count() - 512
				dels := lm.DelFirstN(delta)
				if dels.Count() != delta {
					gopp.Warnp("why delcnt not match", delta, dels.Count())
				}
			}
			hkt := Nostrevent2hooktask(ev.Event, envcfg.Nostrchanmap)
			gopp.Infop(hkt.Hki.DbgStrs())

			// todo 不要在这check，在单独的任务函数里再check
			ok2, err := FediMsgCheckDbexist(fedcom.FediTypeNostr, ev.ID, "beforeunpackeventnochan")
			gopp.ErrPrint(err, ok2, ev.ID)
			if ok2 {
				gopp.Debugp("already indb but not memcache, nostrid", ev.ID)
			} else {
				// save db
				rowid, err := Savedbhooktask(hkt, envcfg.Sqlpxyezauth)
				gopp.ErrPrint(err, rowid, hkt.Hki.DbgStrs)
				if err == nil {
					err = nlyPostJsonProcDbReplica("messages", fmt.Sprintf("feditype='nostr' and nostrid='%s'", ev.ID))
					gopp.ErrPrint(err, ev.ID)
				}
			}

			if true {

				var scc = hkt.Hki.Content
				if scc != "" {
					idmapkey := fmt.Sprintf("%s.%s", fedcom.FediTypeNostr, fedcom.Md5str(scc))
					err = Cfkv().Put(idmapkey, ev.ID, fedcom.HookxpItemExpire)
					gopp.ErrPrint(err, idmapkey)
				}
			}
			nostrDaemonSupplyer(ev.Event)
			// log.Println(events.Count(), ev.Kind, ev.ID, ev.CreatedAt.Time(), gopp.SubStr(ev.Content, 68))

			if true {
				err = pubo.Publish(context.TODO(), ev.ID, ev)
				gopp.ErrPrint(err)
			}

		} else {
			if mrand.Int()%5 == 1 {
				log.Println("dupevt", ev.Kind, ev.ID, "ttlcnt", lm.Count())
			}
		}
		// log.Println(events.Count(), ev.ID)
	}

	var relaysx atomic.Value
	relaysx.Store("")
	// var relays string
	var res string
	// var err error

	if nostrSyncProcAlivest == 1 {
		return "nostr sync proc alive", nil
	}
	go func() {
		nostrSyncProcAlivest = 1
		defer func() { nostrSyncProcAlivest = 2 }()
		var bgdur = 53 * time.Second
		// bgdur = dur ///// todoooo
		res, err = implNostrSyncEvents(ablyapikey, bgdur, evcb, &relaysx)
	}()

	tick := time.NewTicker(mainthdur)
	defer tick.Stop()
	select {
	case <-time.After(mainthdur):
	case <-tick.C:
	}
	if res == "" {
		var relays = relaysx.Load().(string)
		res = fmt.Sprintf("events %d, in %v and %d relays %v, total %d", evtcnter, time.Since(nowt), strings.Count(relays, ","), relays, lm.Count())
	}
	return res, err
}

// no global timeline events
func makeNostrSyncFilterMine() []nostr.Filter {
	var flts nostr.Filters

	// #p, channel
	{
		flt := nostr.Filter{}
		// flt.IDs = []string{evtid}
		// flt.Kinds = []int{nostr.KindChannelMessage, nostr.KindTextNote, 13, 14, 1059}
		// flt.Limit = 300

		var tagp = []string{}
		for k, v := range envcfg.Nostrchanmap {
			gopp.G_UNUSED(k)
			tagp = append(tagp, v)
		}
		if len(tagp) > 0 {
			flt.Tags = nostr.TagMap{}
			flt.Tags["p"] = tagp
		}

		flts = append(flts, flt)
	}

	// authors
	{
		flt := nostr.Filter{}
		// flt.IDs = []string{evtid}
		// flt.Kinds = []int{nostr.KindChannelMessage, nostr.KindTextNote, 13, 14, 1059}
		// flt.Limit = 300

		var authors []string
		for k, v := range envcfg.Nostrpubkeys {
			gopp.G_UNUSED(k)
			if strings.HasPrefix(v, "npub") {
				_, pkx, err := nip19.Decode(v)
				gopp.ErrPrint(err)
				pkhex := pkx.(string)
				// log.Println(v, pkhex)
				authors = append(authors, pkhex)
			}
		}
		for k, v := range envcfg.MstdmskyNostrpubkeys {
			gopp.G_UNUSED(k)
			if strings.HasPrefix(v, "npub") {
				_, pkx, err := nip19.Decode(v)
				gopp.ErrPrint(err)
				pkhex := pkx.(string)
				// log.Println(v, pkhex)
				authors = append(authors, pkhex)
			}
		}
		flt.Authors = authors

		flts = append(flts, flt)
	}

	// follow's notes
	{
		followings := []string{"npub1gcxzte5zlkncx26j68ez60fzkvtkm9e0vrwdcvsjakxf9mu9qewqlfnj5z",
			"npub1v75w6lnkc7derm3nvddd45rnl9rxkvh0yyeh8taj7vcdlta8plmqdp2g4e",
			"npub1x3azxuysp5vmfer4vgs4jn5tmfcx4ew8sh0qnev7gczljxsr7jwqa3g4el",
			"npub1pm0dtfu5zv2svykp8ngg02asnfrpjyuhtkupxczhhtcjx3nqv72qp76zc6"}

		flt := nostr.Filter{}
		// flt.IDs = []string{evtid}
		// flt.Kinds = []int{nostr.KindChannelMessage, nostr.KindTextNote, 13, 14, 1059}
		// flt.Limit = 300

		var authors []string
		for k, v := range followings {
			gopp.G_UNUSED(k)
			if strings.HasPrefix(v, "npub") {
				_, pkx, err := nip19.Decode(v)
				gopp.ErrPrint(err)
				pkhex := pkx.(string)
				// log.Println(v, pkhex)
				authors = append(authors, pkhex)
			}
		}

		flt.Authors = authors

		flts = append(flts, flt)
	}

	// 公共的值
	var kinds = []int{0, 1, 2, 3, 4, 5, 6, 13, 14, 40, 41, 42, 43, 44, 1059, 9000, 9001, 9002, 9003, 9004, 9005, 9006, 10002, 30000, 30001, 30078}
	var nsnow = nostr.Now() - 3*3600
	for i, _ := range flts {
		flt := &(flts[i])
		flt.Since = &nsnow
		// flt.Since = nil
		flt.Kinds = kinds
		// flt.Kinds = nil
		if flt.Limit == 0 {
			flt.Limit = 350
		}
		// flt.Limit = 0
	}
	log.Println(len(flts), flts)

	return flts
}
func implNostrSyncEvents(ablyapikey string, bgdur time.Duration, evcb func(nostr.IncomingEvent), outrelays *atomic.Value) (string, error) {
	var nowt = time.Now()
	relays := selectRelays(3)
	log.Println("Using relays", len(relays), relays)
	// *outrelays = strings.Join(relays, ",")
	outrelays.Store(strings.Join(relays, ","))
	flts := makeNostrSyncFilterMine()

	ctx, cancelfn := context.WithTimeout(context.TODO(), bgdur+1*time.Second)
	defer cancelfn()
	rpool := nostr.NewSimplePool(ctx)
	// var evo *nostr.IncomingEvent
	var cnter = 0
	go func() {
		// ablycli, err := connectably(ablyapikey)
		// gopp.ErrPrint(err, ablyapikey, "/")
		// pubo := ablycli.Channels.Get("nostr.events")
		ablycli, err := ably.NewREST(ably.WithKey(ablyapikey))
		gopp.ErrPrint(err, ablyapikey, "/")
		pubo := ablycli.Channels.Get("nostr.events")
		defer ablycli.Channels.Release("nostr.events")
		// evo = rpool.QuerySingle(ctx, relays, flt)
		evch := rpool.SubMany(ctx, relays, flts)

		// evch := rpool.SubManyEose(ctx, relays, flts)
		for {
			ev, ok := <-evch
			gopp.FalsePrint(ok, "chan closed", len(flts), cnter, relays)
			if !ok {
				break
			}
			cnter++
			// log.Println("i", cnter, "kind", ev.Kind, "cclen", len(ev.Content), ev.ID, gopp.TimeToFmt1(time.Unix(int64(ev.CreatedAt), 0)), gopp.SubStr(ev.Content, 88))
			if evcb != nil {
				evcb(ev)
			}
			if false {
				err = pubo.Publish(context.TODO(), ev.ID, ev)
				gopp.ErrPrint(err)
			}
		}
		log.Println("subscpribe proc done", cnter, time.Since(nowt))
	}()

	if false {
		tick := time.NewTicker(bgdur)
		defer tick.Stop()
		select {
		// case <-time.After(700 * time.Second):
		case <-time.After(bgdur):
		case <-tick.C:
		}
	}
	if true {
		for range gopp.RangeA(int(bgdur.Seconds())) {
			gopp.SleepSec(1)
			if time.Since(nowt) > bgdur {
				break
			}
		}
	}

	// if evo == nil {
	// 	return "", fmt.Errorf("NostrGetEvent %v, %v", http.ErrHandlerTimeout, time.Since(nowt))
	// }

	res := fmt.Sprintf("events %d, in %v(%v) and %d relays %v", cnter, time.Since(nowt), bgdur, len(relays), relays)
	// log.Println(res)
	// Cdlog(res)
	gopp.TruePrint(true, res)

	return res, nil
}

func Nostrevent2hooktask(evt *nostr.Event, nostrchanmap map[string]string) *fedcom.Hooktaskqst {
	hkt := &fedcom.Hooktaskqst{}
	hki := &fedcom.FediRecord{}
	hkt.Hki = hki
	bdata, err := json.Marshal(evt)
	gopp.ErrPrint(err, evt.ID, evt.Kind, evt.PubKey)
	hkt.Data = bdata

	humants := time.Unix(int64(evt.CreatedAt), 0).Format(fedcom.Rfc3339DatemsFmtStr)
	_ = humants

	hki.Feditype = fedcom.FediTypeNostr
	hki.Eventid = evt.ID
	hki.Srcid = hki.Eventid
	hki.Seenuser = evt.PubKey
	hki.Userident = evt.PubKey
	hki.Ctimems = int64(evt.CreatedAt) * 1000
	hki.Mtimems = int64(evt.CreatedAt) * 1000
	if len(evt.Tags) > 0 {
		ptags := evt.Tags.GetAll(nsTagP)
		log.Println(evt.Tags, ptags)
		if len(ptags) > 0 {
			hki.Channel = evt.Tags[0].Value()
			hki.Channame = nostrchanmap[hki.Channel]
			for k, v := range nostrchanmap {
				if v == hki.Channel {
					hki.Channame = k
				}
			}
		}
	} else if evt.Kind == nostr.KindTextNote {
		hki.Channel = nostrchanmap[fedcom.FediChanMmca]
		hki.Channame = fedcom.FediChanMmca
	} else {
		gopp.Infop("wtevt", evt.Kind, evt.Content)
	}

	hki.Me = "" //mtxmeuid
	// hki.Me = string(evt.ToUserID)
	// hki.Redacts = evt.Redacts.String()
	hki.Msgtype = gopp.ToStr(evt.Kind) // evt.Type.String()

	hki.Content = evt.Content
	hki.Msgfmt = fedcom.MsgfmtMD

	switch evt.Kind {
	case nostr.KindChannelMessage:
	case nostr.KindEncryptedDirectMessage:
	case nostr.KindDeletion:
		hki.Deleting = true
	case nostr.KindTextNote:
	case nostr.KindReaction:
	case nostr.KindArticle:
	case 1059: // todo decrypt
		// tag := evt.Tags[0] // must has tag
		tag := evt.Tags.GetFirst(nsTagP)
		if tag != nil && tag.Key() == nsTagP[0] {
			hki.Channel = tag.Value()
			for k, v := range nostrchanmap {
				if v == hki.Channel {
					hki.Channame = k
				}
			}
		}
		gopp.ZeroPrint(hki.Channel, evt.Tags)
		gopp.ZeroPrint(hki.Channame, hki.Channel, nostrchanmap)
		evt14cc, err := NostrDecrypt1059Event(envcfg.Nostrseckey, hki.Channel, evt.
			Content)
		gopp.ErrPrint(err, evt.Kind, hki.Channame, hki.Channel)
		if err == nil {
			evt14 := &nostr.Event{}
			err = json.Unmarshal([]byte(evt14cc), evt14)
			gopp.ErrPrint(err, evt14cc)
			hki.Content = evt14.Content
			hki.Seenuser = evt14.PubKey
			hki.Userident = evt14.PubKey
			// hki.Srcurl =
		}
	default:
		gopp.Infop(evt.Kind, gopp.SubStr(evt.Content, 68))

	}

	// gopp.ZeroPrint(hki.channame, hki.channel, hki.seenuser, gopp.SubStr(hki.content, 56))
	bcc, err := json.Marshal(evt)
	gopp.ZeroPrint(hki.Content, hki.DbgStrs(), string(bcc), err)
	if hki.Content == "" {
		// hki.Content = fmt.Sprintf("TODO wtf nobody, maybe deleted [123 125], chan %s %s, user %s, type %v, veryraw %v",
		// hki.Channel, hki.Channame, hki.Seenuser, evt.Kind, evt)
		// below got nothing, just ccpasred.Body=nil
		// ccpasred := evt.Content.Parsed.(*event.MessageEventContent)
		// log.Println(ccpasred.Body, ccpasred.Info, ccpasred.Format, ccpasred.FormattedBody)
	}
	// todo files
	// todo edit???

	return hkt
}
