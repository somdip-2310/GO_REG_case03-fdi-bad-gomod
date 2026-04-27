package backend

import (
	"bytes"
	"log"
	"testing"

	"github.com/envsh/fedind/envcfg"
	"github.com/kitech/gopp"
	"github.com/yuin/goldmark"
)

func TestMtxmd(t *testing.T) {
	src := "ppp [](https://hehe.com/id/123) sss"
	var cvbuf bytes.Buffer
	err := goldmark.Convert([]byte(src), &cvbuf)
	gopp.ErrPrint(err)
	// log.Println(string(cvbuf.Bytes()))
	expres := `<p>ppp <a href="https://hehe.com/id/123"></a> sss</p>` + "\n"
	if string(cvbuf.Bytes()) != expres {
		t.Error("mdconv err", string(cvbuf.Bytes()), cvbuf.Len(), len(expres))
	}
}

func TestMtxsnd(t *testing.T) {
	if true {
		return // 默认不要测试这个
	}
	bcc, err := MatrixSendMessage(envcfg.Mtxaccesstoken, envcfg.Mtxchanmap["mmca"], "test403...aaa", "")
	gopp.ErrPrint(err, envcfg.Mtxaccesstoken, envcfg.Mtxchanmap["mmca"])
	if err != nil {
		log.Println(string(bcc))
	}
}
