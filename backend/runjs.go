package backend

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/envsh/fedind/fedcom"
	"github.com/envsh/fedind/statics"

	"github.com/kitech/gopp"
)

func RunjsHandler(w http.ResponseWriter, r *http.Request) {
	restxt, err := xRunjsStr("-p", "x=1+2+3")
	gopp.ErrPrint(err)
	fmt.Fprintf(w, restxt)
}

// todo 怎么让nodejs预先加载一段代码，再执行后续的代码

// node -e 'x=1+2+3'
// node -p 'x=1+2+3'
// -e 时没有输出

func xRunjsStr(mode string, code string) (string, error) {
	restxt := ""
	lines, err := gopp.RunCmdCout("node", mode, code)
	gopp.ErrPrint(err, mode, code)
	if err != nil {
		return "", err
	}
	// log.Println(err, lines)
	if err != nil {
		restxt += fmt.Sprintf("runjs error %v", err)
	} else {
		restxt += lines //  fmt.Sprintf("runjs ok %s", lines)
	}
	restxt = strings.Trim(restxt, " \n")
	return restxt, nil
}

func xRunjsFile(jsfile string) (string, error) {
	restxt := ""
	lines, err := gopp.RunCmdCout("node", jsfile)
	gopp.ErrPrint(err, jsfile)
	if err != nil {
		return "", err
	}
	log.Println(err, lines)
	if err != nil {
		restxt += fmt.Sprintf("runjs error %v", err)
	} else {
		restxt += lines //  fmt.Sprintf("runjs ok %s", lines)
	}
	restxt = strings.Trim(restxt, " \n")
	return restxt, nil
}

// /
func CallJscApi() {
	var requrl = "http://fixlan.byethost17.com/"
	resp, err := fedcom.HttpGetText(requrl, nil, gopp.HttpUAFirefox, nil)
	gopp.ErrPrint(err)
	log.Println(resp)

	var cookie string
	if strings.Contains(resp, "<noscript>This site requires Javascript to work, please enable Javascript in your browser or use a browser with Javascript support</noscript>") {
		log.Println("Need evaljsc ...")
		pos1 := strings.Index(resp, "function toNumbers")
		pos2 := strings.Index(resp, "</script><noscript>")

		code := resp[pos1:pos2]
		// log.Println(code)
		code = strings.ReplaceAll(code, "document.cookie", "document_cookie")
		code = strings.ReplaceAll(code, "location.href", "location_href")
		code += "\nconsole.log(document_cookie+\"\\n\"+location_href);"

		res := evaljsc(code)
		lines := strings.Split(res, "\n")
		cookie = strings.Split(lines[0], ";")[0]
		requrl = lines[1]

		gopp.ZeroPrint(cookie, "Cannot get cookie")
	}

	hdrs := map[string]string{"cookie": cookie}
	resp, err = fedcom.HttpGetText(requrl, nil, gopp.HttpUAFirefox, hdrs)
	gopp.ErrPrint(err)
	log.Println(resp)

}

// return cookie line
func evaljsc(code string) string {
	cc := statics.MustStr("jschallange_aes.js")
	log.Println(len(cc))

	tfile := os.TempDir() + "/" + fedcom.RandUuid() + ".js"
	err := os.WriteFile(tfile, []byte(cc+code), 0644)
	gopp.ErrPrint(err, tfile)

	res, err := xRunjsFile(tfile)
	gopp.ErrPrint(err)

	return res
}
