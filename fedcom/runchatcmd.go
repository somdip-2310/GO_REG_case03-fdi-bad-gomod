package fedcom

import (
	"fmt"
	"log"
	"math/rand"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

	spjson "github.com/bitly/go-simplejson"
	"github.com/kitech/gopp"
	cmap "github.com/orcaman/concurrent-map/v2"

	"github.com/miekg/dns"
)

var Ytbotcmds = []string{
	"!help", "!gpt", "!gptcf",
	"!ipcn", "!mylocip",
	"!myextip", "!iploc",
	"!goso", "!searxng",
	"!gotran", "!gotranz",
	"!bitran", "!tianqi3",
	"!giphy", "!giphyr",
	"!crc64", "!md5", "!sha1", "!sha256",
	"!urlenc", "!ghtop",
	"!runjs",
	"!chkip", "!dnsdig",
}

func Runcmdhooktask(hkt *Hooktaskqst) {
	var nowt = time.Now()
	hkt.Cmdret.Btime = nowt
	var hki = hkt.Hki
	switch hki.Ctfields[0] {
	default:
	case "!help":
		var rval = "help res " + fmt.Sprintf("%v", rand.Int63()) + ": "
		rval += strings.Join(Ytbotcmds, " ")
		hkt.Cmdret.Text = rval

	case "!gpt":
		chatcc := strings.Join(hki.Ctfields[1:], " ")
		model, provider, restxt, err := OpenaiChatGpt(chatcc, false)
		gopp.ErrPrint(err, hki.Ctfields)
		hkt.Cmdret.Err = err
		hkt.Cmdret.Text = fmt.Sprintf("%s %s@%s@%v", restxt, provider, model, time.Since(nowt))

	case "!gptcf":
		chatcc := strings.Join(hki.Ctfields[1:], " ")
		restxt, err := ChatgptCloudflare(chatcc, true)
		gopp.ErrPrint(err, hki.Ctfields)
		hkt.Cmdret.Err = err
		hkt.Cmdret.Text = restxt

	case "!ipcn": // todo
		hkt.Cmdret.Text = fmt.Sprintf("ipcn res %v", rand.Int63())
	case "!mylocip": // todo
		hkt.Cmdret.Text = Getrequestip(hkt.Req)
	case "!myextip":
		hkt.Cmdret.Text = GetMineExtip()

	case "!goso": // todo
		keyword := strings.Join(hki.Ctfields[1:], " ")
		sores, err := Goso(keyword)
		gopp.ErrPrint(err, hki.Ctfields)
		hkt.Cmdret.Err = err
		if err != nil {
			break
		}

		// hkt.Cmdret.Text = fmt.Sprintf("goso res %v", rand.Int63())
		// log.Println(keyword, sores)
		restxt := ""
		for i := 0; i < 3 && i < len(sores); i++ {
			res := sores[i]
			restxt += fmt.Sprintf("%d/%d [%s](%s) %s\n\n", i+1, len(sores), res.Title, res.Link, res.Snippet)
		}
		hkt.Cmdret.Text = strings.TrimRight(restxt, "\n")

	case "!searxng":
		keyword := strings.Join(hki.Ctfields[1:], " ")
		err := Searxng(keyword)
		gopp.ErrPrint(err, hki.Ctfields)
		if err != nil {
			hkt.Cmdret.Err = err
			break
		}
		hkt.Cmdret.Text = fmt.Sprintf("goso res %v", rand.Int63())

	case "!iploc":
		var hturl = "https://api.lolimi.cn/API/IPdz/api.php"
		var args = map[string]string{"IP": hki.Ctfields[1], "type": "json"}
		var resp, err = HttpGetRaw(hturl, args, "", nil)
		if err != nil {
			hkt.Cmdret.Err = err
		} else {
			hkt.Cmdret.Rawtxt = string(resp)
			var jso, err = spjson.NewJson(resp)
			hkt.Cmdret.Err = err
			if err == nil {
				hkt.Cmdret.Text = jso.Get("text").MustString()
			}
		}

	case "!tianqi3":
		var hturl = "https://api.lolimi.cn/API/tqtq/api.php"
		var args = map[string]string{"msg": hki.Ctfields[1], "b": "1"}
		resp, err := HttpGetRaw(hturl, args, "", nil)
		hkt.Cmdret.Err = err
		if err != nil {
			break
		}

		hkt.Cmdret.Rawtxt = string(resp)
		jso, err := spjson.NewJson(resp)
		hkt.Cmdret.Err = err
		if err != nil {
			break
		}

		if jso.Get("code").MustInt() != 1 {
			hkt.Cmdret.Text = jso.Get("text").MustString()
		} else {
			var rval string
			var rows = jso.GetPath("data", "data").MustArray()
			var rowcnt = len(rows)
			for i := 0; i < rowcnt; i++ {
				var row = jso.GetPath("data", "data").GetIndex(i).MustArray()
				for _, field := range row {
					rval += fmt.Sprintf(" %v", field)
				}
				rval += "; "
			}
			hkt.Cmdret.Text = rval
		}

	case "!md5":
		var ccarr = hki.Ctfields[1:]
		var str = strings.Join(ccarr, " ")
		var rval = Md5str(str)
		hkt.Cmdret.Text = rval

	case "!crc64":
		var str = strings.Join(hki.Ctfields, " ")
		var rval = Crc64Str(str)
		hkt.Cmdret.Text = fmt.Sprintf("%v", rval)

	case "!gotranz":
		var trto = hki.Ctfields[1]
		var trtext = strings.Join(hki.Ctfields[2:], " ")
		trsrc, restxt, err := Gotranz(trto, trtext)
		gopp.ErrPrint(err, hki.Ctfields)
		hkt.Cmdret.Err = err
		hkt.Cmdret.Text = fmt.Sprintf("%s=>%s: %s", trsrc, trto, restxt)

	case "!gotran":
		if len(hki.Ctfields) < 3 {
			hkt.Cmdret.Err = fmt.Errorf("Invald cmd, !gotran tolang words")
			break
		}
		var trto = hki.Ctfields[1]
		var trtext = strings.Join(hki.Ctfields[2:], " ")
		trsrc, restxt, err := Gotran(trto, trtext)
		gopp.ErrPrint(err, hki.Ctfields)
		hkt.Cmdret.Err = err
		hkt.Cmdret.Text = fmt.Sprintf("%s=>%s: %s", trsrc, trto, restxt)

	case "!bitran":
		var trto = hki.Ctfields[1]
		var trtext = strings.Join(hki.Ctfields[2:], " ")
		trsrc, restxt, err := Gotran(trto, trtext)
		gopp.ErrPrint(err, hki.Ctfields)
		hkt.Cmdret.Err = err
		hkt.Cmdret.Text = fmt.Sprintf("%s=>%s: %s", trsrc, trto, restxt)

	case "!urlenc":
		txt := strings.Join(hki.Ctfields[1:], " ")
		hkt.Cmdret.Text = url.QueryEscape(txt)

	case "!ghtop": // todo
		txt := strings.Join(hki.Ctfields[1:], " ")
		hkt.Cmdret.Text = url.QueryEscape(txt)

	case "!runjs":
		// var code = strings.Join(hki.Ctfields[1:], " ")
		// res, err := xRunjsStr("-p", code)
		// gopp.ErrPrint(err, hki.Ctfields)
		// hkt.Cmdret.Err = err
		// hkt.Cmdret.Text = res

	case "!chkip":
		host := hki.Ctfields[1]
		if strings.HasPrefix(host, "[") && strings.HasSuffix(host, ")") {
			pos := strings.Index(host, "]")
			if pos != -1 {
				host = host[1:pos]
			}
		}
		if strings.Count(host, ":") == 0 {
			host += ":443"
		}
		sname, sport, err := net.SplitHostPort(host)
		gopp.ErrPrint(err, host)

		addrs, err := net.LookupHost(sname)
		gopp.ErrPrint(err, hki.DbgStrs())

		ipport := host
		if err == nil && len(addrs) > 0 {
			ipport = fmt.Sprintf("%s:%s", addrs[0], sport)
		}

		con, err := net.Dial("tcp", ipport)
		gopp.ErrPrint(err, host, hki.DbgStrs())
		if err == nil {
			defer con.Close()
		}
		hkt.Cmdret.Err = err
		hkt.Cmdret.Text = fmt.Sprintf("tcpcon %s %s, %v", host, gopp.IfElseStr(err == nil, "OK", "Fail"), time.Since(nowt).String())

	case "!dnsdig": // 为什么在线上不执行
		// 消息被格式化改变了。。。!dnsdig [gitlab.com](http://gitlab.com)]
		var _ dns.CNAME
		host := hki.Ctfields[1]
		if strings.HasPrefix(host, "[") && strings.HasSuffix(host, ")") {
			pos := strings.Index(host, "]")
			if pos != -1 {
				host = host[1:pos]
			}
		}
		addrs, err := net.LookupHost(host) // 可能是因为超时吧
		gopp.ErrPrint(err, hki.DbgStrs())
		// hkt.Cmdret.Err = err
		if len(addrs) > 0 {
			hkt.Cmdret.Text = fmt.Sprintf("%s's addrs: %v bygo", host, addrs)
		} else {
			addrs = Dnslookupraw(host, true)
			hkt.Cmdret.Text = fmt.Sprintf("%s's addrs: %v byudp", host, addrs)
		}
		if len(addrs) == 0 {
			addrs = Dnslookupdoh(host, true)
			hkt.Cmdret.Text = fmt.Sprintf("%s's addrs: %v bydoh", host, addrs)
		}

	}

	hkt.Cmdret.Errmsg = gopp.IfElse2(hkt.Cmdret.Err == nil, "", gopp.Errtostr(hkt.Cmdret.Err))
}

func Probeytcmd(hki *FediRecord) {
	var fields = strings.Fields(hki.Content)
	hki.Ctfields = fields
	if strings.HasPrefix(hki.Content, "!") &&
		slices.Contains(Ytbotcmds, fields[0]) {
		hki.Iscmd = true
	}
}

var hostdnsips = cmap.New[[]string]()

func Dnslookupraw(host string, v6 bool) []string {
	var dnsups = []string{"1.1.1.1:53", "8.8.8.8:53"}
	var dnsup = dnsups[rand.Uint32()%2]
	var ips []string

	c := new(dns.Client)
	laddr := net.UDPAddr{
		IP:   net.ParseIP("[::1]"),
		Port: 30000 + int(rand.Uint32()%999),
		Zone: "",
	}
	c.Dialer = &net.Dialer{
		Timeout:   (200 + 3800) * time.Millisecond,
		LocalAddr: &laddr,
	}
	m1 := new(dns.Msg)
	m1.Id = dns.Id()
	m1.RecursionDesired = true
	m1.Question = make([]dns.Question, 1)
	m1.Question[0] = dns.Question{host + ".", dns.TypeA, dns.ClassINET}
	in, rtt, err := c.Exchange(m1, dnsup)
	gopp.ErrPrint(err, rtt, in, dnsup)
	if err != nil {
		return ips
	}
	// log.Println(in, rtt)
	// bdata, _ := json.Marshal(m1)
	// log.Println(len(in.Answer), in.Answer, in.Extra, in.Ns)

	for i, rr := range in.Answer {
		gopp.G_USED(i)
		// log.Println(i, rr.Header().Name, rr.String())
		fields := strings.Fields(rr.String())
		// log.Println(i, fields)
		if !slices.Contains(ips, fields[len(fields)-1]) {
			ips = append(ips, fields[len(fields)-1])
		}
	}
	// log.Println(ips)
	if len(ips) > 0 {
		hostdnsips.Set(host, ips)
	} else {
		ips, _ = hostdnsips.Get(host)
	}

	return ips
}

// curl --http2 -H "accept: application/dns-json" "https://1.1.1.1/dns-query?name=cloudflare.com"
// {"Status":0,"TC":false,"RD":true,"RA":true,"AD":true,"CD":false,"Question":[{"name":"cloudflare.com","type":1}],"Answer":[{"name":"cloudflare.com","type":1,"TTL":105,"data":"104.16.133.229"},{"name":"cloudflare.com","type":1,"TTL":105,"data":"104.16.132.229"}]}
func Dnslookupdoh(host string, v6 bool) []string {
	var ips []string
	// var hturl = "https://1.1.1.1/dns-query?name=cloudflare.com"
	var hturl = "https://1.1.1.1/dns-query?name=" + host
	bdata, err := HttpGetRaw(hturl, nil, gopp.HttpUACurl, map[string]string{
		"accept": "application/dns-json",
	})
	gopp.ErrPrint(err, hturl)
	// log.Println(string(bdata))
	jso, err := spjson.NewJson(bdata)
	gopp.ErrPrint(err)

	if jso.Get("status").MustInt() == 0 {
		for i, rowx := range jso.Get("Answer").MustArray() {
			if false {
				log.Println(i, rowx)
			}
			row := jso.Get("Answer").GetIndex(i)
			ips = append(ips, row.Get("data").MustString())
		}
	}

	return ips
}

func Dnslookupgo(host string, v6 bool) []string {
	addrs, err := net.LookupHost(host) // 可能是因为超时吧
	gopp.ErrPrint(err, host, v6)
	// hkt.Cmdret.Err = err
	return addrs
}
