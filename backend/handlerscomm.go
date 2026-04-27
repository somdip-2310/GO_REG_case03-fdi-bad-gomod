package backend

import (
	"fmt"
	"log"
	"net/http"
	"runtime"
	"time"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/envsh/fedind/nostrht"
	"github.com/gorilla/mux"
	"github.com/kitech/gopp"
)

type HttpHandleFuncProto = func(w http.ResponseWriter, r *http.Request)

// 通用版，适用netlify,vercel,onrender
func SetMultiHandler(path string, f func(http.ResponseWriter, *http.Request), methods ...string) {
	var r = htr

	var paths []string
	paths = append(paths, "/api"+path)         // onrender and local
	paths = append(paths, "/api/v1"+path)      // vercel
	paths = append(paths, Nlyfuncpfxshit+path) // netlify

	pxyfn := func(w http.ResponseWriter, r *http.Request) {
		f(w, r)
		hthdr := fedcom.MakeCommHttpRespHeader(r)
		fedcom.SendCommHttpRespHeader(w, hthdr)
	}
	for _, v := range paths {
		t := r.HandleFunc(v, pxyfn)
		if len(methods) > 0 {
			t.Methods(methods...)
		}
		// t.GetPathTemplate()
	}

	// vercel and local
	// for vercel, must use query string route
	{
		t := r.Path("/api/v1").Queries("rp", path).HandlerFunc(pxyfn)
		if len(methods) > 0 {
			t.Methods(methods...)
		}
	}

}

func setprefixhandler(path string, f func(http.ResponseWriter, *http.Request), methods ...string) {
	var r = htr

	var paths []string
	paths = append(paths, "/api"+path)         // onrender and local
	paths = append(paths, "/api/v1"+path)      // vercel
	paths = append(paths, Nlyfuncpfxshit+path) // netlify

	pxyfn := func(w http.ResponseWriter, r *http.Request) {
		f(w, r)
		hthdr := fedcom.MakeCommHttpRespHeader(r)
		fedcom.SendCommHttpRespHeader(w, hthdr)
	}

	for _, v := range paths {
		t := r.PathPrefix(v).HandlerFunc(pxyfn)
		if len(methods) > 0 {
			t.Methods(methods...)
		}
		// t.GetPathTemplate()
	}
}

var htr = mux.NewRouter()

func SetAllHandler() *mux.Router {
	htr.NotFoundHandler = http.HandlerFunc(handler404)

	// SetMultiHandler("/hook/hook", nil)
	SetMultiHandler("/cron/hookxp", Hookxphandler)
	// SetMultiHandler("/cron/hookxpimpl", nil)
	SetMultiHandler("/cron/iterloop", IterloopHandler)
	SetMultiHandler("/cron/tick10sec", Tick10sHandler)

	SetMultiHandler("/dbpxy/pgsqlpxy", func(w http.ResponseWriter, r *http.Request) {
		PgsqlPxyHandler(envcfg.Sqlpxyezauth, envcfg.Pgsqlconstr, w, r)
	})

	setprefixhandler("/dav", WebdavHandler)
	// SetMultiHandler("/dav", WebdavHandler)
	// htr.PathPrefix("/api/dav").HandlerFunc(WebdavHandler)

	SetMultiHandler("/tool/shell", Shellhandler)
	SetMultiHandler("/tool/runjs", RunjsHandler)
	SetMultiHandler("/tool/dnsdig", ToolDnsdigHandler)
	SetMultiHandler("/dns-query", DNSDohHandler)

	SetMultiHandler("/fedi/thinmtx", func(w http.ResponseWriter, r *http.Request) {
		ThinmtxHandler(w, r, envcfg.Mtxserver, envcfg.Mtxusername, envcfg.Mtxaccesstoken, envcfg.Sqlpxyezauth, envcfg.Mtxchanmap)
	})

	SetMultiHandler("/fedi/nostrd", NostrDaemonHandler)
	SetMultiHandler("/fedi/nostr/syncevents", NostrSyncEventsHandler)
	SetMultiHandler("/fedi/nostr/sync4ht", nostrht.ListEventHandler)
	SetMultiHandler("/fedi/synctgrss", TgrssHandler)

	SetMultiHandler("/ai/gpt", AiGptHandler)
	SetMultiHandler("/ai/gptraw", AiGptRawHandler)
	SetMultiHandler("/ai/gptcf", AiGptcfHandler)
	SetMultiHandler("/ai/webchat", AiWebchatHandler)

	SetMultiHandler("/dummy", HaloHandler)
	SetMultiHandler("/favicon.ico", FaviconHandler, "GET")
	SetMultiHandler("/admin", AdminIndexHandler, "GET", "POST")
	SetMultiHandler("/admin/envcfg", AdminEnvcfgHandler, "GET", "POST")
	SetMultiHandler("/admin/probege", ProbeGoenvHander, "GET", "POST")
	SetMultiHandler("/admin/routes/show", AdminRoutesShowHandler, "GET", "POST", "HEAD", "OPTIONS")
	SetMultiHandler("/admin/nostr/relays/show", AdminNostrRelaysShowHandler)

	SetMultiHandler("/admin/messages/show", MessagesShowHandler, "GET")
	SetMultiHandler("/admin/jobqueue/show", AdminJobqueueShowHandler, "GET")
	return htr
}

func handler404(writer http.ResponseWriter, request *http.Request) {
	callinfo := gopp.GetCallerInfo(2)
	log.Println(request.Method, request.URL.String(), "by handler404()", callinfo)
	date := time.Now().String()
	fmt.Fprintf(writer, date)
	fmt.Fprintf(writer, "\n404 not found\n%s, %s\n", request.URL.String(), request.RequestURI)
	fmt.Fprintf(writer, "by handler404 %s\n", callinfo)

	// AdminRoutesShowHandler(writer, request)
}

// /favicon.ico
func FaviconHandler(w http.ResponseWriter, r *http.Request) {
}

func HaloHandler(w http.ResponseWriter, r *http.Request) {

	// 获取客户端的IP地址
	var fromip = fedcom.Getrequestip(r)

	var logstr = fmt.Sprintf("NP %d, %s %s, Hello, World! Fromip %v, %v\r\n",
		runtime.GOMAXPROCS(0), r.Method, r.URL.String(), fromip, gopp.TimeToFmt1(time.Now()))
	log.Println(logstr)
	//fmt.Fprintf(w, logstr)
	fmt.Fprintln(w, logstr)
	/*
		w.Header().Set("content-type", "plain/text")
		w.Header().Set("content-length", fmt.Sprintf("%d", len(logstr)))
		w.Write([]byte(logstr))
	*/
}
