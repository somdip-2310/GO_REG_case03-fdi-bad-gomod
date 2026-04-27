package fedcom

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/url"
	"strings"

	spjson "github.com/bitly/go-simplejson"
	"github.com/envsh/fedind/envcfg"
	"github.com/kitech/gopp"

	openai "github.com/sashabaranov/go-openai"
)

/*
语言的名称，和国家名称稍有不同，使用时要注意
trto: zh,en,fr,it,ru,ko,ja,
*/

// 使用get方法，要翻译的文本应该不超过4k长度
func Gotran(trto string, trtext string) (string, string, error) {
	var hturl = "https://translate.googleapis.com/translate_a/single"
	var args = map[string]string{
		"client": "gtx", "sl": "auto", "dj": "1", "dt": "t",
		"tl": trto, "q": trtext,
	}

	resp, err := HttpGetRaw(hturl, args, gopp.HttpUAChromium, nil)
	gopp.ErrPrint(err, hturl, args)
	if err != nil {
		return "", "", err
	}
	rspstr := string(resp)
	if strings.HasPrefix(rspstr, "<html") &&
		strings.Contains(rspstr, "Error 400 (Bad Request)") {
		err = fmt.Errorf("Error 400 (Bad Request), try another tolang(tl)")
		return "", "", err
	}

	jso, err := spjson.NewJson(resp)
	gopp.ErrPrint(err, gopp.SubStr(rspstr, 128))
	if err != nil {
		return "", "", err
	}

	// {"sentences":[{"trans":"Homme bon","orig":"goodman","backend":1}],"src":"en","confidence":0.97443706,"spell":{},"ld_result":{"srclangs":["en"],"srclangs_confidences":[0.97443706],"extended_srclangs":["en"]}}
	// {"sentences":[{"trans":"å¤§å¥½äºº","orig":"å¤§å¥½äºº","backend":3,"model_specification":[{},{}],"translation_engine_debug_info":[{"model_tracking":{"checkpoint_md5":"1eb561d2d816b8957a38cd5018eb164c","launch_doc":"tea_AllEn_2022q2.md"}},{"model_tracking":{"checkpoint_md5":"de81a00dcd67a045aa256d103baac836","launch_doc":"en_fr_2023q1.md"}}]}],"src":"co","confidence":0.83802855,"spell":{},"ld_result":{"srclangs":["co"],"srclangs_confidences":[0.83802855],"extended_srclangs":["co"]}}
	// 返回的数据就有问题

	var txt string
	var sl []string
	sl = append(sl, jso.Get("src").MustString())
	var sentences = jso.Get("sentences")
	// log.Println(sentences.MustArray())
	for i := 0; i < len(sentences.MustArray()); i++ {
		var row = sentences.GetIndex(i)
		txt += row.Get("trans").MustString() + " "

	}

	// txt = fmt.Sprintf("%s=>%s: %s", sl[0], trto, txt)

	return sl[0], txt, err
}

func Gotranz(trto string, trtext string) (string, string, error) {
	var hturl = "https://clients5.google.com/translate_a/t"
	var args = map[string]string{"client": "dict-chrome-ex",
		"sl": "auto", "tl": trto, "q": trtext}

	var resp, err = HttpGetRaw(hturl, args, gopp.HttpUAChromium, nil)
	gopp.ErrPrint(err, trto, gopp.SubStr(trtext, 48))
	if err != nil {
		return "", "", err
	}

	jso, err := spjson.NewJson(resp)
	gopp.ErrPrint(err, trto, gopp.SubStr(string(resp), 48))
	if err != nil {
		return "", "", err
	}

	// [["# ºä¸ºæ","co"]]
	var txt string
	var sl []string
	for i := 0; i < len(jso.MustArray()); i++ {
		var row = jso.GetIndex(i)
		txt += row.GetIndex(0).MustString() + " "
		sl = append(sl, row.GetIndex(1).MustString())

	}

	if len(sl) == 0 {
		return "??", txt, nil
	}
	return sl[0], txt, nil
}

func Bitran(trto string, trtext string) (string, string, error) {
	// https://api.microsofttranslator.com/v2/Http.svc/Translate?appId=A4D660A48A6A97CCA791C34935E4C02BBB1BEC1C&from=&to=en&text=考勤计算
	var hturl = "https://api.microsofttranslator.com/v2/Http.svc/Translate"
	var args = map[string]string{
		"appId": "A4D660A48A6A97CCA791C34935E4C02BBB1BEC1C",
		"from":  "", "to": trto, "text": trtext,
	}

	resp, err := HttpGetRaw(hturl, args, gopp.HttpUACurl, nil)
	gopp.ErrPrint(err, trto, trtext)
	if err != nil {
		return "", "", err
	}

	err = fmt.Errorf("todo xml parser %d %s", len(resp), string(resp))
	gopp.ErrPrint(err, trto, trtext)
	if err != nil {
		return "", "", err
	}

	// if ($resp['httpCode']==200){
	//   $txt = $resp['response']->string;
	//   if($txt=='') {
	// 	$txt=$resp['response'][0];
	//   }
	//   return $txt;
	// }else{
	//   return "error ". $resp['httpCode'];
	// }

	return "", "", err
}

type SearchResult struct {
	Title   string
	Link    string
	Snippet string

	HtmlTitle   string
	HtmlSnippet string
	CacheId     string
}

// ////////////
func Goso(keyword string) ([]SearchResult, error) {
	apikeys := envcfg.Googlesearchapikeys
	gopp.NilPrint(apikeys, "empty goso apikeys")
	cx, key := MapFirstStr2(apikeys)
	var requrl = fmt.Sprintf("https://www.googleapis.com/customsearch/v1?cx=%s&key=%s&q=%s", cx, key, url.QueryEscape(keyword))

	jso, err := HttpGetJson(requrl, nil, "")
	gopp.ErrPrint(err, requrl)
	if err != nil {
		return nil, err
	}

	// log.Println(jso, requrl)
	if jso.Get("error").Get("code").MustInt() > 400 {
		// log.Println(requrl)
		err = fmt.Errorf("%v", jso.Get("error").Get("errors"))
		return nil, err
	}

	/*
		.error.code
		.error.errors.{domain,status}
		.items.0.title
		.items.0.link
		.items.0.snippet
	*/

	rows := []SearchResult{}
	items := jso.Get("items")
	for i := 0; i < len(items.MustArray()); i++ {
		itemjo := items.GetIndex(i)
		res := SearchResult{}
		res.Title = itemjo.Get("title").MustString()
		res.Link = itemjo.Get("link").MustString()
		res.Snippet = itemjo.Get("snippet").MustString()

		rows = append(rows, res)
	}

	return rows, nil
}

// 老是响应这个错误，就怕是不好用。
// 没法用，随便找了几个都是报错
// 浏览器却用的好好的，拷贝出来的curl命令也不行，怎么识别的命令行请求，
// 429 Too Many Requests
func Searxng(keyword string) error {
	//https://searx.space/
	nodes := []string{"https://searxng.site/", "https://priv.au/", "https://darmarit.org/searx/"}
	nodes = []string{"https://darmarit.org/searx/"} // 一样也是429
	node := nodes[int(rand.Uint32()%uint32(len(nodes)))]

	var requrl = fmt.Sprintf("%ssearch?format=json&q=%s", node, url.QueryEscape(keyword))

	bdata, err := HttpGetRaw(requrl, nil, gopp.HttpUAChromium, nil)
	gopp.ErrPrint(err, keyword, requrl)
	if err != nil {
		return err
	}
	if strings.HasPrefix(string(bdata), "Too Many Requests") {
		// log.Println(string(bdata))
		err = fmt.Errorf("429 %v", string(bdata))
	}

	return err
}

//
/*
curl 'https://darmarit.org/searx/autocompleter' \
  -H 'Connection: keep-alive' \
  -H 'Content-type: application/x-www-form-urlencoded' \
  -H 'Origin: https://darmarit.org' \
  -H 'Sec-Fetch-Dest: empty' \
  -H 'Sec-Fetch-Mode: cors' \
  -H 'Sec-Fetch-Site: same-origin' \
  -H 'User-Agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36' \
  -H 'X-Requested-With: XMLHttpRequest' \
  -H 'sec-ch-ua: "Chromium";v="123", "Not:A-Brand";v="8"' \
  -H 'sec-ch-ua-mobile: ?0' \
  -H 'sec-ch-ua-platform: "macOS"' \
  --data-raw 'q=cloudflare%20r2%20credit%20card%20apply%20had'
*/
func SearxngComplete() {

}

// ////////////////////
var chatgptcpltopt *openai.ChatCompletionRequest

// todo only gpt-3.5-turbo works
func OpenaiChatGpt(content string, gpt4 bool) (string, string, string, error) {
	resp, err := OpenaiChatGptRaw(content, gpt4)
	gopp.ErrPrint(err, content)
	// log.Println(string(resp))
	if err != nil {
		return "", "", "", err
	}
	jso, err := spjson.NewJson(resp)
	gopp.ErrPrint(err, gopp.SubStr(string(resp), 128))
	if err != nil {
		return "", "", "", err
	}

	/*
		.id
		.object
		.created
		.model
		.provider
		.choices.0.index
		.choices.0.message.role
		.choices.0.message.content
		.choices.0.finish_reason
	*/

	model := jso.Get("model").MustString()
	provider := jso.Get("provider").MustString()
	restxt := ""
	msgsx := jso.Get("choices")
	for i := 0; i < len(msgsx.MustArray()); i++ {
		msgx := msgsx.GetIndex(i)
		tmptxt := msgx.Get("message").Get("content").MustString()
		// see issue #15
		// log.Println(tmptxt)
		if strings.HasPrefix(tmptxt, "```json") {
			tmptxt = tmptxt[8 : len(tmptxt)-4]
			tmptxt = strings.ReplaceAll(tmptxt, "\n", " ")
			for strings.Count(tmptxt, "  ") > 0 {
				tmptxt = strings.ReplaceAll(tmptxt, "  ", " ")
			}
		}
		// log.Println(tmptxt)
		restxt += tmptxt + "\n"
	}
	restxt = strings.TrimRight(restxt, "\n")

	return model, provider, restxt, nil
}

// https://g4f-8noi.onrender.com/v1/models
// gpt-4-0314, gpt-3.5-turbo, gemini
// todo only gpt-3.5-turbo works
func OpenaiChatGptRaw(content string, gpt4 bool) ([]byte, error) {
	var requrl = "https://g4f-8noi.onrender.com/v1/chat/completions"
	var data = map[string]any{
		"model": gopp.IfElseStr(gpt4, "gpt-3.5-turbo", "gpt-3.5-turbo"),
		// "model":    "gpt-4", // why 500???
		"messages": []any{},
	}
	messages := []any{}
	// msg := map[string]any{"role": "user", "content": "helloworld tranto zh"}
	msg := map[string]any{"role": "user", "content": content}
	messages = append(messages, msg)
	data["messages"] = messages

	var resp []byte
	var err error
	var jso *spjson.Json
	for i := 0; i < 5; i++ {
		resp = nil
		err = nil
		resp, err = HttpPostJson(requrl, nil, data)
		gopp.ErrPrint(err, i, requrl, data)
		if err != nil {
			return nil, err
		}
		log.Println(err, string(resp))
		jso, err = spjson.NewJson(resp)
		gopp.ErrPrint(err, gopp.SubStr(string(resp), 128))
		if err != nil {
			return nil, err
		}
		provider := jso.Get("provider").MustString()
		restxt := jso.Get("choices").GetIndex(0).Get("message").Get("content").MustString()
		if provider == "FreeGpt" {
			// todo, 这个provider一直异常
			log.Println("maybe notwork", provider, restxt)
		}
		if strings.Contains(restxt, "流量异常, 请尝试更换网络环境") {
			log.Println("Retry after 1s ...", i, provider, restxt)
			// gopp.SleepSec(1)
			gopp.SleepMs(500)
			continue
		}
		if strings.Contains(restxt, "Invalid input. Please provide valid JSON.") {
			log.Println("Retry after 1s ...", i, provider, restxt)
			// gopp.SleepSec(1)
			gopp.SleepMs(500)
			continue
		}

		// see issue #15
		//log.Println(restxt)
		if strings.HasPrefix(restxt, "```json") {
			restxt = restxt[8 : len(restxt)-4]
		}
		//log.Println(restxt)

		// here should be ok
		// return resp, err
		if true {
			break
		}
	}

	// log.Println(string(resp))

	/*
		.id
		.object
		.created
		.model
		.provider
		.choices.0.index
		.choices.0.message.role
		.choices.0.message.content
		.choices.0.finish_reason
	*/

	return resp, err
}

func ChatgptCloudflare(content string, gpt4 bool) (string, error) {

	bcc, err := ChatgptCloudflareRaw(content, gpt4)
	if err != nil {
		return "", err
	}

	// {"success":false,"errors":[{"code":9106,"message":"Missing X-Auth-Key, X-Auth-Email or Authorization headers"}]}
	// {"result":{"response":"Hello there! 😊 It's great to see you here! How are you doing today?"},"success":true,"errors":[],"messages":[]}

	jso, err := spjson.NewJson(bcc)
	gopp.ErrPrint(err, string(bcc))
	if err != nil {
		return "", err
	}
	if !jso.Get("success").MustBool() {
		return "", errors.New(gopp.ToStr(jso.Get("errors")))
	}
	return jso.GetPath("result", "response").MustString(), nil
}
func ChatgptCloudflareRaw(content string, gpt4 bool) ([]byte, error) {
	/*
		curl -X POST \
		  https://api.cloudflare.com/client/v4/accounts/:account/ai/run/@cf/meta/llama-2-7b-chat-int8 \
		  -H "Authorization: Bearer {API_TOKEN}" \
		  -d '{"messages":[{"role":"system","content":"You are a friendly assistant that helps write stories"},{"role":"user","content":"Write a short story about a llama that goes on a journey to find an orange cloud "}]}'
	*/
	var hturl = "https://api.cloudflare.com/client/v4/accounts/%s/ai/run/@cf/meta/llama-2-7b-chat-int8"
	// hturl = fmt.Sprintf(hturl, "54d7362e3ba59bf4c563a78")
	hturl = fmt.Sprintf(hturl, envcfg.CloudflareAIAccount)

	msgs := map[string]any{
		"messages": []any{
			map[string]string{
				"role": "system", "content": content,
			},
			map[string]string{
				"role": "user", "content": content,
			},
		},
	}

	var hdr = url.Values{}
	// hdr.Set("Authorization", "Bearer CNMetS_EO_P46Ss2hBfqOE")
	hdr.Set("Authorization", "Bearer "+envcfg.CloudflareAIToken)

	// hdr.Set("X-Auth-Key", envcfg.CloudflareAIToken)   // not work
	// hdr.Set("X-Auth-Email", envcfg.CloudflareAIToken) // not work

	log.Println(hdr)
	resp, err := HttpPostJson(hturl, hdr, msgs)
	gopp.ErrPrint(err)
	// response format
	//  {"result":{"response":"Hello there! 😊 It's great to see you here! How are you doing today?"},"success":true,"errors":[],"messages":[]}

	return resp, err
}
