package backend

import (
	"fmt"
	"net/http"
	"os"
	"runtime"
	"slices"
	"time"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/gorilla/mux"
	"github.com/kitech/gopp"
)

func AdminIndexHandler(w http.ResponseWriter, r *http.Request) {
	var nowt = time.Now()
	var logstr string

	o := newhtmouter(w)
	w.Header().Set("content-type", gopp.HttpCTHtml)
	o.prtf("<html><body>")
	defer o.prtf("</body></html>")

	o.prtf("Workdir %v, exeloc %v", gopp.Retn(os.Getwd()), gopp.Retn(os.Executable())).nl()
	o.prtf("RunNode %v, Uptime %v, maxprocs %v", envcfg.Mynode, nowt.Sub(gopp.StartTime).String(), runtime.GOMAXPROCS(0)).nl()
	o.prtf("goroutine count %v", runtime.NumGoroutine()).nl()
	o.prtf("Localip %v", envcfg.Localips).nl()
	o.prtf("Remoteip %v", fedcom.Getrequestip(r)).nl()

	o.prtf("mirror list base:").nl()
	o.prtf("localhost adim: <a target=_blank href=http://localhost/api/admin>http://localhost/api/admin</a>").nl()
	o.prtf("onrender index: <a target=_blank href=https://fedind.onrender.com/api/admin>https://fedind.onrender.com/api/admin</a>").nl()
	o.prtf("onrender admin: <a target=_blank href=https://fedind.onrender.com/api/admin>https://fedind.onrender.com/api/admin</a>").nl()
	o.prtf("vercel index: <a target=_blank href=https://fedind.vercel.app/api/v1?rp=/admin>https://fedind.vercel.app/api/v1?rp=/admin</a>").nl()
	o.prtf("vercel admin: <a target=_blank href=https://fedind.vercel.app/api/v1?rp=/admin>https://fedind.vercel.app/api/v1?rp=/admin</a>").nl()
	o.prtf("netlify index: <a target=_blank href=%s/index.htm>%s/index.htm</a>", Nlyhostmy, Nlyhostmy).nl()
	o.prtf("netlify admin: <a target=_blank href=%s>%s</a>", NlyRestApiUrl("/admin"), NlyRestApiUrl("/admin")).nl()
	o.prtf("cloudflare index: <a href=https://fedints.yatseni.workers.dev/>cloudflare workers</a>").nl()

	o.prt(">>> ?rp= for vercel, else others").nl()
	o.prt("<a target=_blank href=admin/probege>probe go runtime</a>").nl()
	o.prt("<a target=_blank href=?rp=/admin/probege>probe go runtime</a>").nl()
	o.prt("<a target=_blank href=admin/routes/show>all routes</a>").nl()
	o.prt("<a target=_blank href=?rp=/admin/routes/show>all routes</a>").nl()
	o.prt("<a target=_blank href=admin/nostr/relays/show>nostr relays</a>").nl()
	o.prt("<a target=_blank href=?rp=/admin/nostr/relays/show>nostr relays</a>").nl()
	o.prt("<a target=_blank href=admin/messages/show>messages</a>").nl()
	o.prt("<a target=_blank href=?rp=/admin/messages/show>messages</a>").nl()
	o.prt("<a target=_blank href=admin/jobqueue/show>jobqueues</a>").nl()
	o.prt("<a target=_blank href=?rp=/admin/jobqueue/show>jobqueues</a>").nl()
	o.prt("<<< ?rp= for vercel, else others").nl()

	///////

	//	var memrecs = make([]runtime.MemProfileRecord, 9)

	var stkrecs = make([]runtime.StackRecord, 9)
	runtime.GoroutineProfile(stkrecs)
	// logstr += fmt.Sprintf("%v<br/>\n", stkrecs)

	var buf = make([]byte, 16*1024)
	n := runtime.Stack(buf, true)

	if false {
		logstr += fmt.Sprintf("runtime.Stack... %s<br/>\n", string(buf[:n]))
	}

	w.Write([]byte(logstr))

}

func AdminRoutesShowHandler(w http.ResponseWriter, r *http.Request) {
	o := newhtmouter(w)

	var cnter = 0

	w.Header().Set("content-type", gopp.HttpCTHtml)
	o.prtf("<html><body>")
	defer o.prtf("</body></html>")

	o.prt("<table>")
	o.prt("<tr>")
	o.prt("<td> </td> <td>path</td> <td>methods</td> <td>querys</td>")
	o.prt("</tr>").nl()

	htr.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		cnter++
		methods := gopp.Retn(route.GetMethods())
		pathtpl := gopp.Retn(route.GetPathTemplate())
		qrytpl := gopp.Retn(route.GetQueriesTemplates())

		o.prt("<tr>")
		o.prtf("<td>%d</td> <td>%v</td> <td>%v</td> <td>%v</td>", cnter, methods, pathtpl, qrytpl)
		o.prt("</tr>\n")
		return nil
	})
	o.prt("</table>").nl()
}

func AdminNostrRelaysShowHandler(w http.ResponseWriter, r *http.Request) {
	o := newhtmouter(w)
	keys := nsrlym.rlyprops.Keys()
	slices.Sort(keys)

	w.Header().Set("content-type", gopp.HttpCTHtml)
	o.prtf("<html><body>")
	defer o.prtf("</body></html>")

	o.prtf("total %d", len(keys)).nl()

	o.prt("<table>")
	o.prt("<tr>")
	o.prt("<td> </td> <td>url</td> <td>crc64</td> <td>flag</td>")
	o.prt("</tr>").nl()

	for idx, key := range keys {
		prop, _ := nsrlym.rlyprops.Get(key)
		o.prt("<tr>")
		o.prtf("<td>%d</td> <td>%s</td> <td>%v</td> <td>%v</td>", idx, key, prop.crcval, prop.group)
		o.prt("</tr>\n")
	}

	o.prt("</table>").nl()
}

func AdminEnvcfgHandler(w http.ResponseWriter, r *http.Request) {
	o := newhtmouter(w)
	o.prtf("<html><body>")
	defer o.prtf("</body></html>")

	envs := os.Environ()
	cnt := len(envs)
	for idx, name := range envs {
		o.prtf("env%d/%d %s %s", idx, cnt, name, os.Getenv(name))
		o.nl()
	}
}

func AdminJobqueueShowHandler(w http.ResponseWriter, r *http.Request) {
	o := newhtmouter(w)
	o.prtf("<html><body>")
	defer o.prtf("</body></html>")

	items, err := JobQ().List(0, 20)
	gopp.ErrPrint(err)
	cnt := len(items)
	o.prtf("total cnt %v", cnt).nl()
	for idx, item := range items {
		o.prtf("q%d/%d %d %s %s", idx, cnt, item.Id, item.Name, item.Lockid)
		o.nl()
	}
}
