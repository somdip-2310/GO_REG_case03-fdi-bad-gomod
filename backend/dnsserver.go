package backend

import (
	"log"
	"net"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/kitech/gopp"
	godns "github.com/ncruces/go-dns"
)

func init() {
	var zerorsv *net.Resolver = nil
	_ = zerorsv

	// dnsdohresolverswitchproc()
}

type lbdohresolver struct {
	rs  []*net.Resolver
	dft *net.Resolver
}

var dohsrvs = map[string][]string{
	"https://cloudflare-dns.com/dns-query": []string{"1.0.0.1", "1.1.1.1"},
	"https://dns.quad9.net/dns-query":      []string{"9.9.9.9", "149.112.112.112"},
	"https://dns.google/dns-query":         []string{"8.8.8.8", "8.8.4.4"}}
var lbrsv = lbdohresolvernew()

func lbdohresolvernew() *lbdohresolver {
	lbrsv := &lbdohresolver{}
	lbrsv.dft = net.DefaultResolver
	lbrsv.rs = make([]*net.Resolver, len(dohsrvs), len(dohsrvs))

	var i = 0
	for k, v := range dohsrvs {
		// btime := time.Now()
		r, err := godns.NewDoHResolver(k, godns.DoHCache(), godns.DoHAddresses(v...))
		gopp.ErrPrint(err, i, v)
		// log.Println(time.Since(btime)) // 16.369µs

		lbrsv.rs[i] = r
		i++
	}

	return lbrsv
}

func dnsdohresolverswitchproc() {
	r := gopp.Randof(lbrsv.rs).I.(*net.Resolver)
	or := atomic.SwapPointer((*unsafe.Pointer)((unsafe.Pointer)(&net.DefaultResolver)), unsafe.Pointer(r))
	if false {
		log.Println(or, "=>", r)
	}

	time.AfterFunc(5*time.Second, dnsdohresolverswitchproc)
}

/*
doh client
go install -v github.com/picatz/doh@latest

https://cloudflare-dns.com/dns-query
https://dns.quad9.net:5053/dns-query
https://dns.google/dns-query

response format:
{"server":"https://cloudflare-dns.com/dns-query","resp":{"Status":0,"TC":false,"RD":true,"RA":true,"AD":false,"CD":false,"Question":[{"name":"google.com.","type":1}],"Answer":[{"name":"google.com.","type":1,"TTL":55,"data":"142.251.222.46"}]}}
*/

func dnsdohserverheaders() {
	var hdr url.Values
	// application/dns-json
	hdr.Set("accept", "application/dns-message")
	hdr.Set("content-type", hdr.Get("accept"))
	hdr.Set("authority", "dnsserver.example.net")
}

func DNSDohHandler(w http.ResponseWriter, r *http.Request) {

}
