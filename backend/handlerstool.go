package backend

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

func Shellhandler(w http.ResponseWriter, r *http.Request) {

}

func IterloopHandler(w http.ResponseWriter, r *http.Request) {

}

var tick10slastts = time.Now()

// dryrun now
// must done in 10s
func Tick10sHandler(w http.ResponseWriter, r *http.Request) {
	var nowt = time.Now()
	log.Println(time.Since(tick10slastts))
	tick10slastts = nowt
	var err error
	defer HttpRespText(w, 200, fmt.Sprintf("%v", err), gopp.HttpCTText)

	var qo = JobQ()
	job, err := qo.Getone()
	gopp.ErrPrint(err)
	if err != nil || job == nil {
		return
	}
	log.Println(job.DbgStrs())

	if strings.HasSuffix(job.Name, "/dbreplicacond") {
	} else if strings.HasSuffix(job.Name, "/nostr/sendevent") {
		err = qo.AddRetry(job.Id)
		gopp.ErrPrint(err, job.DbgStrs())
		err = qo.Requeue(job.Id)
		gopp.ErrPrint(err, job.DbgStrs())
	} else {
		err = qo.Requeue(job.Id)
		gopp.ErrPrint(err, job.DbgStrs())
	}
}

// ?host=&way=
func ToolDnsdigHandler(w http.ResponseWriter, r *http.Request) {
	host := r.Form.Get("host")
	way := r.Form.Get("way")
	gopp.GOUSED(way)
	if host == "" {
		HttpRespText(w, http.StatusUnsupportedMediaType, "host empty", "")
	} else {
		var addrs []string
		switch way {
		case "doh":
			addrs = fedcom.Dnslookupdoh(host, false)

		case "raw":
			addrs = fedcom.Dnslookupraw(host, false)

		case "go":
			fallthrough
		default:
			addrs = fedcom.Dnslookupgo(host, false)
		}
		HttpRespText(w, http.StatusOK, gopp.ToStr(addrs), "")
	}
}
