package fedcom

import (
	"log"
	"testing"
)

func TestFediMsgGetUnvid(t *testing.T) {
	//
	msg := ` <https://nohookfwd.dimnote/unvid/1459049313077668127| >`
	metapath := FediMsgGetUnvidPath(msg)
	// log.Println(metapath)
	if metapath != "/unvid/1459049313077668127" {
		t.Error("want /unvid/1459049313077668127, but", metapath)
	}
	{
		msg := ` <https://hheheh.forward.dimnote/unvid/1459049313077668127| >`
		metapath := FediMsgGetUnvidPath(msg)
		// log.Println(metapath)
		if metapath != "" {
			t.Error("want \"\", but", metapath)
		}
	}
	{
		msg := `vvv [ ](https://nohookfwd.dimnote/unvid/43304) xll`
		metapath := FediMsgGetUnvidPath(msg)
		// log.Println(metapath)
		if metapath != "/unvid/43304" {
			t.Error("want \"/unvid/43304\", but", metapath)
		}

	}

	{
		msg := `vvv [fff](https://nohookfwd.dimnote/unvid/43304) xll`
		metapath := FediMsgGetUnvidPath(msg)
		// log.Println(metapath)
		if metapath != "" {
			t.Error("want empty \"\", but", metapath)
		}

	}
	{
		msg := `vvv [ ](https://hehhe.nohookfwd.dimnote/unvid/43304) xll`
		metapath := FediMsgGetUnvidPath(msg)
		log.Println(metapath)
		if metapath != "" {
			t.Error("want empty \"\", but", metapath)
		}

	}

	{
		msg := "vatic: [https://trpger.us] 这样会是什么效果，隐藏的。。。jjj  [ ](https://nohookfwd.dimnote/unvid/43385) 〖‖nohookfwd‖〗"

		metapath := FediMsgGetUnvidPath(msg)
		// log.Println(metapath)
		if metapath != "/unvid/43385" {
			t.Error("want \"/unvid/43385\", but", metapath)
		}
	}

}

func TestMsgSimilary(t *testing.T) {
	m1 := "vatic: [https://trpger.us] 这样会是什么效果，隐藏的。。。jjj  <https://nohookfwd.dimnote/unvid/43385> </a> 〖‖nohookfwd‖〗"
	m2 := "trpger.us 这样会是什么效果，隐藏的。。。jjj  [ ](https://nohookfwd.dimnote/unvid/43385) "
	{
		v := FediMsgSimilary(m1, m2)
		log.Println(v, m1, m2)
	}
}
