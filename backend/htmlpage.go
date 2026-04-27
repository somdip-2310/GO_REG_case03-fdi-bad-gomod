package backend

import (
	"fmt"
	"net/http"
	"time"

	"github.com/kitech/gopp"
	"golang.org/x/net/html"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
)

func MessagesShowHandler(w http.ResponseWriter, r *http.Request) {
	ezauth := envcfg.Sqlpxyezauth
	mtxchanmap := envcfg.Mtxchanmap

	HtmlPageHandler(w, r, ezauth, mtxchanmap)
}

func HtmlPageHandler(w http.ResponseWriter, r *http.Request, ezauth string, mtxchanmap map[string]string) {
	var nowt = time.Now()
	o := &htmouter{w: w}
	pgnox := r.Form.Get("pageno")
	pgnox = gopp.IfElseStr(pgnox == "", "0", pgnox)
	pgno := gopp.MustInt(pgnox)
	offset := pgno * 25
	var sql = "select * from messages order by mtime desc limit %d,25"
	sql = fmt.Sprintf(sql, offset)
	resp, err := HttpDBQuery(ezauth, sql)
	gopp.ErrPrint(err)
	if err != nil {
		fmt.Fprintf(w, "%s"+fedcom.HtmlNewline, err.Error())
		return
	}
	w.Header().Set("content-type", gopp.HttpCTHtml)

	o.prtf("<html><body>")

	rows := resp.Get("rows")
	o.prtf("Total results %v, query time %v, nowis %s", len(rows.MustArray()), time.Since(nowt), gopp.TimeToFmt1Now())
	o.nl()

	for i := 0; i < 9; i++ {
		o.prtf("<a href='?htmlpage=1&pageno=%d'>page%d</a>\n", i, i)
	}

	o.prtf("<table><tr><td>No.</td><td>id</td><td>user</td><td>channame</td><td>feditype</td><td>fedilinks</td><td>ctime</td><td>content</td></tr>")
	o.nl()
	for i := 0; i < len(rows.MustArray()); i++ {
		o.prt("<tr>")
		jso := rows.GetIndex(i)
		ctimestr := gopp.TimeToFmt1(gopp.TimeFromUnixMS(jso.Get("ctime").MustInt64()))
		//o.prtf("No. %d: %v", i, jso)
		// o.prtf("No. %d:  %v %v %v %v %v %v", i, jso.Get("id").MustInt64(),
		// 	jso.Get("user").MustString(),
		// 	jso.Get("channame").MustString(),
		// 	jso.Get("feditype").MustString(),
		// 	ctimestr,
		// 	html.EscapeString(jso.Get("content").MustString()))
		// o.nl()
		var fedilinks string
		var theid = jso.Get("slackid").MustString()
		if theid != "" {
			fedilinks += fmt.Sprintf("<a target=_blank href=\"https://fedin.slack.com/archives/%s/%s\">slack</a>\n", jso.Get("channel").MustString(), Slktstourl(theid))
		}
		theid = jso.Get("matrixid").MustString()
		if theid != "" {
			fedilinks += fmt.Sprintf("<a target=_blank href=\"https://matrix.to/#/%s/%s?via=balha.chat&via=matrix.org&via=t2bot.io\">matrix</a>\n", mtxchanmap[jso.Get("channame").MustString()], theid)
			fedilinks += fmt.Sprintf("<a target=_blank href=\"%s/getnote?feditype=%s&uniqid=%s&room=%s\">mtx.raw</a>\n", Nlyfuncpfxshit, fedcom.FediTypeMatrix, theid, jso.Get("channel").MustString())
		}
		theid = jso.Get("misskeyid").MustString()
		if theid != "" {
			fedilinks += fmt.Sprintf("<a target=_blank href=\"https://%s/notes/%s\">misskey</a>\n", jso.Get("fedisite").MustString(), theid)
			fedilinks += fmt.Sprintf("<a target=_blank href=\"%s/getnote?feditype=%s&fedisite=%s&uniqid=%s\">msky.raw</a>\n", Nlyfuncpfxshit, fedcom.FediTypeMisskey, jso.Get("fedisite").MustString(), theid)
		}
		theid = jso.Get("nostrid").MustString()
		if theid != "" {
			enctheid := NostrEncodeEventEntity(theid)
			fedilinks += fmt.Sprintf("<a target=_blank href=\"https://njump.me/%s\">nostr</a>\n", enctheid)
			fedilinks += fmt.Sprintf("<a target=_blank href=\"%s/getnote?feditype=%s&uniqid=%s\">nostr.raw</a>\n", Nlyfuncpfxshit, fedcom.FediTypeNostr, theid)
			//https://nostrapp.link/#nevent1qvzqqqqyyvpzpj4r3yxsd26
			fedilinks += fmt.Sprintf("<a target=_blank href=\"https://nostrapp.link/#%s\">nostrapp</a>\n", enctheid)
		}
		theid = jso.Get("telegramid").MustString()
		if theid != "" {
			fedilinks += fmt.Sprintf("<a target=_blank href=\"https://telegram.org/%s\">telegram</a>\n", theid)
		}
		theid = jso.Get("joplinid").MustString()
		if theid != "" {
			fedilinks += fmt.Sprintf("<a target=_blank href=\"%s/getnote?feditype=%s&uniqid=%s\">joplin.raw</a>\n", Nlyfuncpfxshit, fedcom.FediTypeJoplin, theid)

		}

		o.prtf("<td>%v</td><td>%v</td><td>%v</td><td>%v</td><td>%v</td><td>%v</td><td>%v</td><td>%v</td>", i, jso.Get("id").MustInt64(),
			jso.Get("user").MustString(),
			jso.Get("channame").MustString(),
			jso.Get("feditype").MustString(),
			fedilinks, ctimestr,
			html.EscapeString(jso.Get("content").MustString()))
		o.prt("</tr>\n")
		// o.prt("<tr>") // mirrored urls
		// <td colspan="2">Sum: $180</td>
		// o.prt("<tr>")
	}
	o.prtf("</table>")
	o.nl()
	o.prtf("</body></html>").nl()

	o.nl()
	o.prtf("Excute Time %v", time.Since(nowt))
	o.nl()
}

type htmouter struct {
	w http.ResponseWriter
}

func newhtmouter(w http.ResponseWriter) *htmouter {
	o := &htmouter{}
	o.w = w
	return o
}

func (o *htmouter) prt(args ...any) *htmouter {
	fmt.Fprint(o.w, args...)
	return o
}
func (o *htmouter) prtf(format string, args ...any) *htmouter {
	fmt.Fprintf(o.w, format, args...)
	return o
}
func (o *htmouter) nl() *htmouter {
	fmt.Fprintf(o.w, " "+fedcom.HtmlNewline)
	return o
}
