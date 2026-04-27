package backend

import (
	"log"
	"testing"
	"time"

	"github.com/envsh/fedind/fedcom"
)

func TestSlktsDiff(t *testing.T) {
	newts := "1711196921.759639"
	oldts := "1711196915.269829"

	tsdiff := SlktsDiff(newts, oldts)
	log.Println(tsdiff)

	if tsdiff > 6*time.Second && tsdiff < 7*time.Second {
	} else {
		t.Errorf("%s-%s should be >6 and <7, but %v", newts, oldts, tsdiff)
	}
}

func TestSubstrUTF(t *testing.T) {
	s := "中文字符abc"
	ns := fedcom.SubstrUTF(s, 1)
	// fmt.Printf("%#v\n", ns)
	if ns != "中" {
		t.Errorf("must be 中, buy %s", ns)
	}
	ns = fedcom.SubstrUTF(s, -4)
	log.Println(ns)
}

func TestSlkMsgTomd(t *testing.T) {
	{
		str1 := "hhh <http://xjyf.com|titttt>aefjfaef"
		res := SlkMsgTomd(str1)
		res1 := "hhh [titttt](http://xjyf.com)aefjfaef"
		if res != res1 {
			t.Errorf("converr, should be `%s` but `%s`", res1, res)
		}
		// log.Println(res)
	}
	{
		str1 := "hhh <http://xjyf.com|titttt| whattt>aefjfaef"
		res := SlkMsgTomd(str1)
		res1 := "hhh [titttt| whattt](http://xjyf.com)aefjfaef"
		if res != res1 {
			t.Errorf("converr, should be `%s` but `%s`", res1, res)
		}
		// log.Println(res)
	}

	{
		str1 := "hhh http://xjyf.com|titttt| whattt aefjfaef"
		res := SlkMsgTomd(str1)
		res1 := str1
		if res != res1 {
			t.Errorf("converr, should be `%s` but `%s`", res1, res)
		}
		// log.Println(res)
	}

	{
		str1 := "Error fetching <https://www.geekpark.net/rss>: req"
		res := SlkMsgTomd(str1)
		res1 := "Error fetching https://www.geekpark.net/rss: req"
		if res != res1 {
			t.Errorf("converr, should be `%s` but `%s`", res1, res)
		}
		// log.Println(res)

	}
	{
		str1 := "[envsh/fedind] Successfully deployed <https://github.com/envsh/fedind/commit/d6986caf8e6ffc1896be2eb85e94da9640cadd|`d6986`> to <https://fedind-plhug3j0g-envshs-projects.vercel.app|Production>"
		res := SlkMsgTomd(str1)
		res1 := "[envsh/fedind] Successfully deployed [`d6986`](https://github.com/envsh/fedind/commit/d6986caf8e6ffc1896be2eb85e94da9640cadd) to [Production](https://fedind-plhug3j0g-envshs-projects.vercel.app)"
		if res != res1 {
			t.Errorf("converr, should be `%s` but `%s`", res1, res)
		}
		// log.Println(res)
	}
}

func TestHttpBuildQuery(t *testing.T) {
	var m = map[string]string{"txt": "好 不好"}
	val := fedcom.HttpBuildQuery(m)
	eptval := "txt=%E5%A5%BD+%E4%B8%8D%E5%A5%BD"
	if val != eptval {
		t.Error("should be", eptval, "but", val)
	}
}

func TestUelink(t *testing.T) {
	if fedcom.ErrTimeout == nil {
		t.Error("Why ErrTimeout nil", fedcom.ErrTimeout)
	}
}
