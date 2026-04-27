package fedcom

import (
	"log"
	"strings"
	"testing"

	"github.com/kitech/gopp"
)

func TestGotran(t *testing.T) {
	{
		sl, res, err := Gotran("zh", "foobar")
		if err != nil {
			t.Error("request error", err)
		}
		// log.Println(sl, res)
		eptres := "en=>zh: 富巴 " // 空格
		if res != eptres {
			t.Error("expected", eptres, "but", res, sl)
		}
	}

	{
		// should be ko
		sl, res, err := Gotran("kr", "foobar")
		if err != nil && strings.Contains(err.Error(), "Error 400 (Bad Request), try another tl") {
		} else {
			t.Error("expected err, but not", sl, res)
		}
	}

}

func TestOpenaiChatGPT(t *testing.T) {
	if true {
		model, provider, restxt, err := OpenaiChatGpt("helloworld tranto zh, thks", false)
		if err != nil {
			t.Error(err)
		} else {
			t.Log("model", model, "provider", provider, "restxt", restxt)
		}
	}
	if false {
		model, provider, restxt, err := OpenaiChatGpt("helloworld tranto zh, thks", true)
		if err != nil {
			t.Error(err)
		} else {
			t.Log("model", model, "provider", provider, "restxt", restxt)
		}
	}
}
func TestChatgptcf(t *testing.T) {
	bcc, err := ChatgptCloudflare("hello buddy", true)
	gopp.ErrPrint(err)
	log.Println(len(bcc), string(bcc))
}

func TestSearxng1(t *testing.T) {
	err := Searxng("cloudflare r2 credit card")
	gopp.ErrPrint(err)
}
