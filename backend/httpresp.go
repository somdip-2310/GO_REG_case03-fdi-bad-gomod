package backend

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"reflect"

	"github.com/kitech/gopp"
)

func HttpRespText(w http.ResponseWriter, code int, v string, cctype string) {
	if code != http.StatusOK {
		w.WriteHeader(code)
	}
	if cctype != "" {
		w.Header().Set("content-type", cctype)
	}
	// w.Header().Set("content-type", gopp.HttpCTJson)
	// jdata, err := json.Marshal(v)
	// gopp.ErrPrint(err, reflect.TypeOf(v), v)
	wn, err := w.Write([]byte(v))
	gopp.ErrPrint(err, "wn", wn, "err", err, "code", code, "lev(v)", len(v), cctype)
	// log.Println("resp wn", wn, "err", err, "code", code, "lev(v)", len(v), SubstrNospace(v, 54))
	// log.Println("resp", wn, err, code, len(v), gopp.SubStr(string(v), 64))
}

func HttpRespJson(w http.ResponseWriter, code int, v any) error {
	if code != http.StatusOK {
		w.WriteHeader(code)
	}
	if v == nil {
		v = map[string]any{}
	}
	w.Header().Set("content-type", gopp.HttpCTJson)
	jdata, err := json.Marshal(v)
	gopp.ErrPrint(err, reflect.TypeOf(v), v)
	wn, err := w.Write(jdata)
	gopp.ErrPrint(err, "wn", wn, "code", code, reflect.TypeOf(v), len(jdata), gopp.SubStr(string(jdata), 64))

	// log.Println("resp", "wn", wn, "err", err, "code", code, v, len(jdata))
	// log.Println("resp", wn, err, code, v, string(jdata))
	return err
}

func HttpRespXml(w http.ResponseWriter, code int, data any) {
	var bdata, err = xml.Marshal(data)
	if err != nil {
		log.Println(err)
	} else {
		w.Header().Set("content-length", fmt.Sprintf("%d", len(bdata)))
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(code)
		var n, err = w.Write(bdata)
		if err != nil {
			log.Println(err, n)
		}
	}
}

func HttpRespRaw(w http.ResponseWriter, code int, data []byte, cctype string) {
	if cctype != "" {
		w.Header().Set("content-type", cctype)
	}
	w.WriteHeader(code)
	_, err := w.Write(data)
	gopp.ErrPrint(err)
}

func HttpRespGzip(w http.ResponseWriter, code int, data any) {

}
