package fedcom

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"

	spjson "github.com/bitly/go-simplejson"
	"github.com/kitech/gopp"
)

// move from handler.httpPost
const (
	HttpContentTypeHtml     = gopp.HttpCTHtml           //  "text/html; charset=utf-8"
	HttpContentTypeJson     = gopp.HttpCTJson           // "application/json; charset=utf-8"
	HttpContentTypeAppXml   = gopp.HttpCTAppXml         // "application/xml; charset=utf-8"
	HttpContentTypeXml      = gopp.HttpCTXml            //  "text/xml; charset=utf-8"
	HttpContentTypeText     = gopp.HttpCTText           //  "text/plain; charset=utf-8"
	HttpContentTypeStream   = gopp.HttpCTStream         // "application/octet-stream"
	HttpContentTypeFormData = gopp.HttpCTFormData       //  "form/data"
	HttpBasicAuthHeaderTmpl = "Authorization: Basic %s" // %s=base64encode(user:pass)

	HttpContentTypeXWWWUrlEncoded = gopp.HttpCTXWWWUrlEncoded // "application/x-www-form-urlencoded"

	HttpUserAgentCurl     = gopp.HttpUACurl     //  "curl/8.6.0"
	HttpUserAgentFirefox  = gopp.HttpUAFirefox  //  "Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:15.0) Gecko/20100101 Firefox/15.0.1"
	HttpUserAgentChrome   = gopp.HttpUAChrome   // "Mozilla/5.0 (Windows NT 6.1; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/47.0.2526.111 Safari/537.36"
	HttpUserAgentChromium = gopp.HttpUAChromium // "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chromium/28.0.1500.52 Safari/537.36"
	HttpUserAgentAndroid  = gopp.HttpUAAndroid  //  "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36"
	HttpUserAgentMacos    = gopp.HttpUAMacos    // "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_11_2) AppleWebKit/601.3.9 (KHTML, like Gecko) Version/9.0.2 Safari/601.3.9"

	HttpDateFmtStr      = gopp.HttpDateFmt
	Rfc3339DatemsFmtStr = gopp.Rfc3339DatemsFmtStr // "2006-01-02T15:04:05.999Z"
	Rfc3339DateFmtStr   = gopp.Rfc3339DateFmtStr   // "2006-01-02T15:04:05Z"
	Rfc7231DateFmtStr   = gopp.HttpDateFmt
	DateFmtDavStr       = gopp.DavDateFmt // "Mon, 02 Jan 2006 15:04:05 GMT" //"D, d M Y H:i:s \G\M\T"

)

const (
	HtmlNewline = " <br/>\n"
)

var mineip = ""
var bgcnter = 0
var exepath = ""
var Commit = ""

func HttpCheckAuth(w http.ResponseWriter, r *http.Request, user, pass string) error {
	var stcode = http.StatusUnauthorized
	var err error

	var authline = r.Header.Get("Authorization")
	if authline != "" {

	}

	if stcode != http.StatusOK {
		err = fmt.Errorf("%d %s", stcode, http.StatusText(stcode))
	}
	if err != nil {
		w.WriteHeader(stcode)
	}
	return err
}

func HttpBasicAuthHeader(user, pass string) string {
	val := fmt.Sprintf("%s:%s", user, pass)
	encval := base64.StdEncoding.EncodeToString([]byte(val))
	return fmt.Sprintf(HttpBasicAuthHeaderTmpl, encval)
}
func HttpBasicAuthHeader2(user, pass string) string {
	val := fmt.Sprintf("%s:%s", user, pass)
	encval := base64.StdEncoding.EncodeToString([]byte(val))
	return fmt.Sprintf("Basic %s", encval)
}
func HttpBasicAuthHeader3(user, pass string) (string, string) {
	val := fmt.Sprintf("%s:%s", user, pass)
	encval := base64.StdEncoding.EncodeToString([]byte(val))
	return "Authorization", fmt.Sprintf("Basic %s", encval)
}

func PopCommHeader() map[string]string {
	var hdr = map[string]string{}
	hdr["mineip"] = mineip
	var minfolder = fmt.Sprintf("maxprocs-%d; bgcnter-%d; procpid-%d",
		runtime.GOMAXPROCS(0), bgcnter, os.Getpid())
	hdr["multival"] = minfolder
	hdr["starttime"] = gopp.StartTime.String()
	hdr["uptime"] = time.Since(gopp.StartTime).String()
	hdr["exepath"] = exepath
	hdr["commithash"] = Commit

	var wdir, err = os.Getwd()
	if err != nil {
		log.Println(err)
	}
	hdr["workdir"] = wdir
	hdr["peerip"] = ""
	hdr["uphost"] = ""

	return hdr
}

func HttpPostReader(hturl string, headers url.Values, requestBody io.Reader) ([]byte, error) {
	req, err := http.NewRequest("POST", hturl, requestBody)
	if err != nil {
		return nil, fmt.Errorf("Error creating HTTP request: %v", err)
	}
	req.Header.Set("content-type", HttpContentTypeText)
	if headers != nil {
		for x := range headers {
			req.Header.Set(x, headers[x][0])
		}
	}

	client := &http.Client{}
	var dialip = headers.Get("dialip")
	if dialip != "" {
		client.Transport = &http.Transport{
			Dial: netdialwithip(dialip),
		}
	}
	gopp.HttpClientSetoptLite(client) // set insecure tls
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Error sending HTTP request: %v", err)
	}

	defer resp.Body.Close()
	// log.Println(resp.Header)
	// bcc, err := io.ReadAll(resp.Body)
	// gopp.ErrPrint(err)
	// log.Println(string(bcc))
	if resp.Header.Get("content-length") != "" {
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != 201 {
		return nil, fmt.Errorf("HTTP request failed with status code: %d", resp.StatusCode)
	}

	//responseData, err := ioutil.ReadAll(resp.Body)
	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading response body: %v", err)
	}

	return responseData, nil
}

func HttpPostRaw(hturl string, headers url.Values, requestBody []byte) ([]byte, error) {
	return HttpPostReader(hturl, headers, bytes.NewBuffer(requestBody))
}

func netdialwithip(ip string) func(network, addr string) (net.Conn, error) {
	return func(network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		gopp.ErrPrint(err, addr, ip, host)
		if err != nil {
			return nil, err
		}
		newaddr := ip + ":" + port
		if strings.Count(ip, ":") > 0 && !strings.HasSuffix(network, "6") {
			newaddr = fmt.Sprintf("[%s]:%v", ip, port)
			network += "6"
		}
		// gopp.Debugp(network, addr, "=>", newaddr)
		return net.Dial(network, newaddr)
	}
}

// var transport = http.Transport{
// 	Dial: func(network, addr string) (net.Conn, error) {
// 		return net.DialTimeout(network, addr, 3*time.Second)
// 	},
// }

// todo rename to HttpPostJson
func HttpPostJson(hturl string, headers url.Values,
	datamap any) ([]byte, error) {
	jsonData, err := json.Marshal(datamap)
	if err != nil {
		return nil, fmt.Errorf("Error encoding request body: %v", err)
	}

	req, err := http.NewRequest("POST", hturl, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("Error creating HTTP request: %v", err)
	}

	req.Header.Set("content-type", "application/json")
	if headers != nil {
		for x := range headers {
			req.Header.Set(x, headers[x][0])
		}
	}

	client := &http.Client{}
	var dialip = headers.Get("dialip")
	if dialip != "" {
		client.Transport = &http.Transport{
			Dial: netdialwithip(dialip),
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Error sending HTTP request: %v", err)
	}

	defer resp.Body.Close()
	//responseData, err := ioutil.ReadAll(resp.Body)
	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading response body: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return responseData, fmt.Errorf("HTTP request failed with status code: %d", resp.StatusCode)
	}

	return responseData, nil
}

func HttpGetRaw(hturl string, args map[string]string, ua string, headers map[string]string) ([]byte, error) {
	// Ignore SSL certificate errors
	tr := &http.Transport{
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: true},
		DisableKeepAlives: true,
	}
	client := &http.Client{Transport: tr}
	var dialip = headers["dialip"]
	if dialip != "" {
		tr.Dial = netdialwithip(dialip)
	}

	// build query string
	var prefix string
	prefix = gopp.IfElseStr(strings.Count(hturl, "?") > 0, "&", "?")
	var qrystr string
	for key, val := range args {
		safekey := url.QueryEscape(key)
		safeval := url.QueryEscape(val)
		qrystr += fmt.Sprintf("%s%s=%s", prefix, safekey, safeval)
		prefix = "&"
	}
	var newurl = hturl + qrystr
	// log.Println("newurl", newurl, args)

	var htreq, err = http.NewRequest(http.MethodGet, newurl, nil)
	if ua != "" {
		htreq.Header.Add("user-agent", ua)
	}
	for k, v := range headers {
		htreq.Header.Add(k, v)
	}
	// log.Println(htreq.Header)

	// response, err := client.Get(newurl)
	resp, err := client.Do(htreq)
	gopp.ErrPrint(err, newurl)
	if err != nil {
		return nil, fmt.Errorf("HTTP GET request failed: %v", err)
	}

	defer resp.Body.Close()
	var data, erra = io.ReadAll(resp.Body)
	if erra != nil {
		return nil, erra
	}
	// log.Println(resp.StatusCode, resp.Status, hturl)
	return data, nil
}
func HttpGetText(hturl string, args map[string]string, ua string, headers map[string]string) (string, error) {
	resp, err := HttpGetRaw(hturl, args, ua, headers)
	return string(resp), err
}

func HttpGetSPJson(hturl string, args map[string]string, ua string) (*spjson.Json, error) {
	return HttpGetJson(hturl, args, ua)
}
func HttpGetJson(hturl string, args map[string]string, ua string) (*spjson.Json, error) {
	resp, err := HttpGetRaw(hturl, args, ua, nil)
	if err != nil {
		return nil, err
	}

	jso, err := spjson.NewJson(resp)
	if err != nil {
		return nil, err
	}

	return jso, err
}

func HttpGetJsonMap(hturl string, headers url.Values) (map[string]any, error) {
	// bkd.HttpGetJson(hturl, headers, "") // todo

	// Ignore SSL certificate errors
	tr := &http.Transport{
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: true},
		DisableKeepAlives: true,
	}

	client := &http.Client{Transport: tr}
	client.Timeout = 30
	var req, err = http.NewRequest(http.MethodGet, hturl, nil)
	if err != nil {
		return nil, err
	}
	if headers != nil {
		for k, v := range headers {
			req.Header.Set(k, v[0])
		}
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP GET request failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP GET request failed with status code: %d", response.StatusCode)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading response body: %v", err)
	}

	contentType := response.Header.Get("Content-Type")
	if contentType != "application/json" {
		return nil, fmt.Errorf("Response is not JSON: %s %v", contentType, string(body))
	}

	var result map[string]any
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, fmt.Errorf("Error decoding JSON response: %v", err)
	}

	return result, nil
}

// rety json,xml,
// 返回值类型不同，不太容易封装啊。。。
func easyparseresult(rety string, rawresp string) {
	switch rety {
	case "json":
	case "xml":
	default:
	}

	/*
	   $retobj = $response = $rawresp;
	   if ($rety == 'json'){
	     $data = json_decode($response, true, 512,JSON_UNESCAPED_UNICODE);
	     $retobj = $data;
	   } else if ($rety == 'xml'){
	     $xmlo = simplexml_load_string($response);
	     $retobj = $xmlo;
	   }else{
	     error_log("invalid $rety",0);
	   }

	   return $retobj;
	*/
}
