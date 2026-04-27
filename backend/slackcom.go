package backend

import (
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/adrg/strutil"
	"github.com/adrg/strutil/metrics"
	"github.com/envsh/fedind/fedcom"
	"github.com/jaytaylor/html2text"
	"github.com/kitech/gopp"
)

func IsMsgFromSlack(user string) bool {
	// full name like @_slack_fedin_U06LYSM10LB:matrix.org
	return strings.HasPrefix(user, "@_slack_")
}

// 1711196921.759639
func Slktstoms(ts string) int64 {
	evts, err := strconv.ParseFloat(ts, 64)
	gopp.ErrPrint(err, ts)
	mtimems := int64(evts * 1000)
	return mtimems
}

// 1711196921.759639
func Slktstous(ts string) int64 {
	evts, err := strconv.ParseFloat(ts, 64)
	gopp.ErrPrint(err, ts)
	mtimeus := int64(evts * 1000 * 1000)
	return mtimeus
}

// 1711196921.759639
func SlktsDiff(newts string, oldts string) time.Duration {
	newus := Slktstous(newts)
	oldus := Slktstous(oldts)

	return time.Duration(newus-oldus) * time.Microsecond
}

// 1711196921.759639
func Slktstoid(ts string) string {
	return ts
	//return strings.ReplaceAll(ts, ".","")
}
func Slktstourl(ts string) string {
	return "p" + strings.ReplaceAll(ts, ".", "")
}

func FediMsgGetUnvid(msg string) int64 {
	metapath := FediMsgGetUnvidPath(msg)
	// gopp.TruePrint(true, metapath, msg)
	if len(metapath) > 0 {
		// lookup unvid
		tarr := strings.Split(metapath, "/")
		// gopp.TruePrint(true, metapath, tarr, gopp.Lastof(tarr), msg)
		unvid := gopp.Lastof(tarr).AsI64()
		return unvid
	}
	return 0
}
func FediMsgGetUnvidPath(msg string) string {
	msg = strings.ReplaceAll(msg, "&amp;", "&")

	//    <https://nohookfwd.dimnote/unvid/1459049313077668127| >
	exp := "(<(http[^|]+)| >)" // => no <>
	reg := regexp.MustCompilePOSIX(exp)
	mats := reg.FindAllStringSubmatch(msg, -1)
	// log.Println(gopp.Retn(jsonMarshalStr(mats))...)
	// gopp.TruePrint(true, mats, msg)
	if mats != nil {
		for _, mat := range mats {
			turl := mat[2]
			// log.Println(turl)
			uo, err := url.Parse(turl)
			gopp.ErrPrint(err)
			if err == nil {
				// log.Println(uo.Host)
				if uo.Host == "nohookfwd.dimnote" {
					return uo.Path
				}
			}
		}

	}

	// mdfmt: [ ](https://nohookfwd.dimnote/unvid/43304)
	exp = `\[ \]\((http.+)\)`
	reg = regexp.MustCompilePOSIX(exp)
	mats = reg.FindAllStringSubmatch(msg, -1)
	// log.Println("aaa", msg, mats)
	// gopp.TruePrint(true, mats, msg)
	if mats != nil {
		for _, mat := range mats {
			turl := mat[1]
			// log.Println(turl)
			// gopp.TruePrint(true, turl)
			uo, err := url.Parse(turl)
			gopp.ErrPrint(err)
			if err == nil {
				// log.Println(uo.Host)
				// gopp.TruePrint(true, uo, uo.Host)
				if uo.Host == "nohookfwd.dimnote" {
					return uo.Path
				}
			}
		}
	}

	return ""
}

func SlkMsgTomd(msg string) string {
	// for url &amp; => &
	msg = strings.ReplaceAll(msg, "&amp;", "&")

	exp := "(<([^|]+)[|]([^>]+)>)" // => []()
	reg := regexp.MustCompilePOSIX(exp)
	mats := reg.FindAllStringSubmatch(msg, -1)
	// log.Println(gopp.Retn(jsonMarshalStr(mats))...)
	if mats != nil {
		var res = msg
		for _, mat := range mats {
			res = strings.ReplaceAll(res, mat[1], fmt.Sprintf("[%s](%s)", mat[3], mat[2]))
		}
		return res
	}

	exp = "(<(http[^>]+)>)" // => no <>
	reg = regexp.MustCompilePOSIX(exp)
	mats = reg.FindAllStringSubmatch(msg, -1)
	if mats != nil {
		// log.Println(mats)
		res := strings.ReplaceAll(msg, mats[0][1], fmt.Sprintf("%s", mats[0][2]))
		return res
	}
	return msg
}

func FediMsgSimilary(msg1, msg2 string) float64 {
	msg1 = msgclearspecchars(msg1)
	msg2 = msgclearspecchars(msg2)

	mtc := metrics.NewLevenshtein()
	mtc.CaseSensitive = false

	rv := strutil.Similarity(msg1, msg2, mtc)
	gopp.Debugp(rv, msg1, "|||", msg2)
	return rv
}

// for similarity
func msgclearspecchars(msg string) string {
	msg = strings.ReplaceAll(msg, fedcom.FediNohookfwd, "")
	// msg = strings.ReplaceAll(msg, FediNohookfwdUrlp, "")
	msg = strings.ReplaceAll(msg, "</a>", "")
	if false {
		// 它把链接整个去掉了
		msg, err := html2text.FromString(msg)
		gopp.ErrPrint(err)
		log.Println(msg)
	}
	sb := strings.Builder{}
	spchars := "<>[]()"
	for _, r := range msg {
		if strings.IndexRune(spchars, r) == -1 {
			sb.WriteRune(r)
		}
	}
	msg = sb.String()
	// log.Println("=>", msg)
	return msg
}

// 顺序无关的相似度计算
// 先分词，做相同词集合的比较
