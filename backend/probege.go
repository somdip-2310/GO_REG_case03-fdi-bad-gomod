package backend

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

func ProbeGoenvHander(w http.ResponseWriter, r *http.Request) {
	log.Println("hehhe", r.Method, r.URL.String())
	// showenv(w, "PATH")
	// showenv(w, "USER")
	// showenv(w, "HOME")
	showallenvs(w)

	oldmp := runtime.GOMAXPROCS(18)
	logline := fmt.Sprintf("try set gomp, %v => %v, ncpu=%d<br/>\n", oldmp, runtime.GOMAXPROCS(oldmp), runtime.NumCPU())
	log.Println(logline)
	fmt.Fprintln(w, logline)

	probegecheckcmd(w, "uname")
	probegecmdout(w, "uname -a")

	// find command
	probegecheckcmd(w, "apt")
	probegecheckcmd(w, "node")
	probegecheckcmd(w, "npm")
	probegecheckcmd(w, "tsc")
	probegecheckcmd(w, "python")
	probegecheckcmd(w, "pip")
	probegecheckcmd(w, "ruby")
	probegecheckcmd(w, "curl")
	probegecheckcmd(w, "gcc")
	probegecheckcmd(w, "clang")

	probegecmdout(w, "node -p 'x=1+2+3'")

	fmt.Fprintf(w, "wkdir %v <br/>\n", gopp.Retn(os.Getwd()))
	probegecheckdir(w, "/tmp")
	probegecheckdir(w, ".")
	probegecheckdir(w, "..")

	var hturls = []string{"http://localhost/api/dummy", "https://fedind.vercel.app/api/v1?rp=/dummy", "https://fedind.onrender.com/api/dummy", "https://fedints.yatseni.workers.dev/dummy"}
	if envcfg.Mynode != "local" {
		hturls = hturls[1:]
	}
	for _, hturl := range hturls {
		probegehttpmethods(w, hturl, "propfind", "copy", "delete", "head", "options", "mkcol", "connect")
	}
}

func showenv(w http.ResponseWriter, name string) {
	val := os.Getenv(name)
	fmt.Fprintf(w, "ENV %s=%s <br/>\n", name, val)
}

func showallenvs(w http.ResponseWriter) {
	names := os.Environ()
	for i, name := range names {
		value := os.Getenv(name)

		fmt.Fprintf(w, "ENV %d/%d %s=%s <br/>\n", i, len(names), name, value)
	}
}

func probegecheckcmd(w http.ResponseWriter, name string) {
	pathstr := os.Getenv("PATH")
	paths := strings.Split(pathstr, ":")
	found := false
	for _, dir := range paths {
		fpath := fmt.Sprintf("%s/%s", dir, name)
		if gopp.FileExist2(fpath) {
			fmt.Fprintf(w, "Cmd found %s %s <br/>\n", name, fpath)
			found = true
		}
	}
	if !found {
		fmt.Fprintf(w, "Cmd not found %s <br/>\n", name)
	}
}

func probegecheckdir(w http.ResponseWriter, name string) {
	var exist = gopp.IsDir(name)
	var tmpf = name + "/randfilename.txt"
	defer os.Remove(tmpf)
	err := os.WriteFile(tmpf, []byte(tmpf), 0644)
	gopp.ErrPrint(err, tmpf)

	var canwr = err == nil

	abspath, err := filepath.Abs(name)
	gopp.ErrPrint(err, name)
	if !filepath.IsAbs(name) {
		abspath = "abs " + abspath
	} else {
		abspath = ""
	}
	fmt.Fprintf(w, "chkdir exist %v wr %v %s %s<br/>\n", exist, canwr, name, abspath)
}

func probegecmdout(w http.ResponseWriter, cmdline string) {
	lines, err := gopp.RunCmd(".", strings.Split(cmdline, " ")...)
	gopp.ErrPrint(err, cmdline, lines)
	if err != nil {
		fmt.Fprintf(w, "cmderr %v, %s <br/>\n", err, cmdline)
	} else {
		fmt.Fprintf(w, "cmd %s output: <br/>\n", cmdline)
	}
	for _, line := range lines {
		fmt.Fprintf(w, "  >> %s <br/>\n", line)
	}
}

func probegehostcon(w http.ResponseWriter, host string) {
	con, err := net.Dial("tcp", host)
	gopp.ErrPrint(err, host)
	if err == nil {
		defer con.Close()
	}
	fmt.Fprintf(w, "hostcon %v %v"+fedcom.HtmlNewline, con != nil, host)
}

// 主要测试非get/post/put
func probegehttpmethods(w http.ResponseWriter, hturl string, methods ...string) {

	// var hturl = "http://localhost/api/dummy"
	for _, meth := range methods {
		meth = strings.ToUpper(meth)
		req, err := http.NewRequest(meth, hturl, nil)
		gopp.ErrPrint(err)

		htcli := &http.Client{}
		resp, err := htcli.Do(req)
		gopp.ErrPrint(err)
		outstr := ""
		if err == nil {
			defer resp.Body.Close()
			data, err := io.ReadAll(resp.Body)
			gopp.ErrPrint(err)
			data = bytes.TrimSpace(data)
			outstr = fmt.Sprintf("%s %s: %v %s", meth, hturl, resp.StatusCode, string(data))
		} else {
			outstr = fmt.Sprintf("%s %s: %s", meth, hturl, err.Error())
		}
		w.Write([]byte(outstr))
		w.Write([]byte(fedcom.HtmlNewline))
		w.Write([]byte(gopp.HtmlNewline))
	}

}
