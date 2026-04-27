package guiclish

import (
	"fmt"
	"net/url"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/abadojack/whatlanggo"
	"github.com/kitech/gopp"
	cmap "github.com/orcaman/concurrent-map/v2"
	"golang.org/x/net/html"

	// "mvdan.cc/xurls/v2"
	"mvdan.cc/xurls/v2"

	"github.com/PuerkitoBio/goquery"
	// _ "github.com/PuerkitoBio/goquery"

	"github.com/microcosm-cc/bluemonday"
)

// https://awesome-go.com/language-detection/

// todo 去掉markdown link, 去掉 html tags
// 去掉 图片 url
// 简化富文本标签之后识别的才更准确
func LangDetect(text string) string {
	info := whatlanggo.Detect(text)
	lang := info.Lang.String()
	if val, ok := whatlang_namemap.Get(lang); ok {
		lang = val
	}
	return lang
}

var whatlang_namemap0 = gopp.MapSS{"Mandarin": "Chinese"}
var whatlang_namemap cmap.ConcurrentMap[string, string]

func init() {
	whatlang_namemap = cmap.New[string]()
	for k, v := range whatlang_namemap0 {
		whatlang_namemap.Set(k, v)
	}
}

func whatlangdemo() {
	options := whatlanggo.Options{
		Blacklist: map[whatlanggo.Lang]bool{
			whatlanggo.Ydd: true,
		},
	}
	//Whitelist
	options1 := whatlanggo.Options{
		Whitelist: map[whatlanggo.Lang]bool{
			whatlanggo.Cmn: true,
			whatlanggo.Epo: true,
			whatlanggo.Ukr: true,
		},
		Blacklist: options.Blacklist,
	}
	_ = options1

	info := whatlanggo.DetectWithOptions("האקדמיה ללשון העברית", options1)
	fmt.Println("Language:", info.Lang.String(), "Script:", whatlanggo.Scripts[info.Script])

}

// like strip html tags, but also support md link/image
func StripRichLabels(text string) string {
	old := text
	text = stripHtmlTags2(text)
	text = stripMarkdownLinks(text)
	_ = old
	// log.Println(text, len(text), "<=", old, len(old))
	return text
}

func stripHtmlTags(text string) string {
	doc, err := html.Parse(strings.NewReader(text))
	if err != nil {
		return text
	}

	var result string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.TextNode {
			result += n.Data
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)
	return result
}

// remove html img tag
// remove plain text image url
func RemoveImgurls(text string) (res string, picurls []string, err error) {

	return
}

// 提取可能是 image 的 url
func ExtractImgurls(text string) (res string, picurls []string) {
	eo := xurls.Relaxed()
	// eo := xurls.Strict()
	urls := eo.FindAllString(text, -1)
	picsx := gopp.Mapdo(urls, func(vx any) []any {
		v := vx.(string)
		for _, ext := range []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".mp4", ".webp"} {
			if strings.HasSuffix(strings.ToLower(v), ext) {
				return []any{v}
			}
		}
		return nil
	})
	pics := gopp.ToStrs2(picsx)

	picurls = append(picurls, pics...)
	// 按照字符长度排序，降序，防止替换出错
	sort.Slice(pics, func(i, j int) bool { return len(pics[i]) > len(pics[j]) })

	res = text
	for _, pic := range pics {
		newurl := "http://127.0.0.1:8891/thumb99.jpg?u=" + url.QueryEscape(pic)
		imgseg := fmt.Sprintf("<img height=123 src=\"%s\" />", newurl)
		// imgseg = "imgsegrelayouted"
		res = strings.ReplaceAll(res, pic, imgseg)
	}

	return
}

func ExtractHtmlImgsrcs(text string) (res string, rets []string, err error) {
	doc, err := goquery.NewDocument(text)
	gopp.ErrPrint(err)

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		u, ok := s.Attr("src")
		if ok {
			rets = append(rets, u)
		}
		s.Remove()
	})

	res, err = doc.Html()

	return
}
func ExtractHtmlElems(text string, names ...string) (rets []*html.Node) {
	matfn := func(n *html.Node) error {
		if n.Type == html.ElementNode {
			// n.Data is tag name when ElemmentNode
			if gopp.StrsHaveNocase(names, n.Data) {
				rets = append(rets, n)
			}
		}
		return nil
	}
	HtmlNodeEach(text, matfn)
	return
}
func HtmlNodeEach(text string, fn func(*html.Node) error) string {
	doc, err := html.Parse(strings.NewReader(text))
	if err != nil {
		return text
	}

	var stop bool
	var f func(*html.Node)
	f = func(n *html.Node) {
		if stop {
			return
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}

		err := fn(n)
		gopp.ErrPrint(err, n)
		if err != nil {
			stop = true
			// return
		}
	}
	f(doc)
	return ""
}

func stripHtmlTags2(text string) string {
	pc := bluemonday.StrictPolicy()
	res := pc.Sanitize(text)
	return res
}

func stripMarkdownLinks(text string) string {
	var remdlink = `\[([^\]]+)\]\(([^\)]+)\)`
	reg := regexp.MustCompilePOSIX(remdlink)
	mats := reg.FindAllStringSubmatch(text, -1)
	// log.Println(len(mats), mats)

	for i := len(mats) - 1; i >= 0; i-- {
		mato := mats[i]
		fulltext := mato[0]
		title := mato[1]
		link := mato[2]
		_ = link
		// log.Println(i, fulltext, title, link)
		text = strings.ReplaceAll(text, fulltext, title)
	}
	return text
}

// todo
// 语言长短名字转换
func LangName2s(name string) string {
	return name
}
func LangName2l(name string) string {
	return name
}

// //////

// tg RSS 获取的消息粗体的问题
// 好像是 <b> 引起的： <cite><b>Telegram</b></cite>
// 还有结尾的 <br/>
func RefmtText4tg(text string) string {
	pc := bluemonday.UGCPolicy()
	if true {
		pc = bluemonday.StrictPolicy()
		pc.AllowElements("a", "img")
		pc.AllowElementsContent("blockquote", "cite", "b")

	}
	pc.AllowLists()
	pc.AllowImages()
	pc.AddSpaceWhenStrippingTag(true)

	rv := text
	rv = strings.ReplaceAll(rv, "</br>", "\n")
	rv = strings.ReplaceAll(rv, "<cite><b>Telegram</b></cite>", " ")
	rv = strings.ReplaceAll(rv, "<cite><b>Telegraph</b></cite>", " ")
	rv = strings.ReplaceAll(rv, "<cite><b>", " ")
	rv = strings.ReplaceAll(rv, "</b></cite>", " ")
	// // rv = strings.ReplaceAll(rv, "<blockquote>", " ")
	// // rv = strings.ReplaceAll(rv, "</blockquote>", " ")
	// rv = strings.ReplaceAll(rv, "<blockquote cite=", "<a href=")
	// rv = strings.ReplaceAll(rv, "</blockquote>", "</a>")

	rv = pc.Sanitize(rv)

	// 图片单独一行，防止把文字分开，
	// 但是多个图片的时候，可能还不太适用
	// 这应该是html5的css，qt不能处理
	// hidden html5???
	imgrlxstyle := "max-height:300px;max-width:300px;height:auto;width:auto;"
	// imgwidth := gopp.IfElse2(runtime.GOOS == "adroid", 266, 366)
	imgwidth := gopp.IfElse2(runtime.GOOS == "adroid", 1, 1)
	rv = strings.Replace(rv, "<img ", fmt.Sprintf("<br/><img height=%v hidden style=\"%s\" ", imgwidth, imgrlxstyle), -1)
	// log.Println(rv == text, text)
	// log.Println(rv == text, rv)
	return rv
	// return text
}
