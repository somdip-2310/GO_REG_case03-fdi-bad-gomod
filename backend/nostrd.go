package backend

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/kitech/gopp"
	"github.com/nbd-wtf/go-nostr"
)

// /nostrd
// http polling daemon
func NostrDaemonHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		nostrDaemonGet(w, r)
	case http.MethodPost:
		nostrDaemonPost(w, r)
	default:
		log.Println("Not support", r.Method, r.URL.String())
	}
}
func nostrDaemonGet(w http.ResponseWriter, r *http.Request) {
	wcnt := 0
	wlen := 0
	var btime = time.Now()
	w.WriteHeader(200) // Apr 22, 10:21:20 AM: 916aac0c Error while generating proxy response: Status code not set on response
	for time.Since(btime) < 5*time.Second && wcnt < 10 {
		select {
		case <-time.After(5*time.Second - time.Since(btime)):
		case ev := <-nostrdschan:
			data, err := ev.MarshalJSON()
			gopp.ErrPrint(err)
			if err == nil {
				wcnt++
				n, err := w.Write(data)
				gopp.ErrPrint(err, n)
				wlen += n // gopp.IfElseInt(err == nil, n, 0)
			}
		}
	}
	log.Println("resp wcnt/wlen", wcnt, wlen, r.Method, r.URL.String(), time.Since(btime))

}

// todo fix length queue, drop too many buf
var nostrdschan = make(chan *nostr.Event, 12300)

func nostrDaemonSupplyer(ev *nostr.Event) {
	if len(nostrdschan) == cap(nostrdschan) {
		<-nostrdschan // drop one
	}
	// must not block
	select {
	case nostrdschan <- ev:
	default:
		log.Println("send blocked", ev.ID)
	}
}
func nostrDaemonPost(w http.ResponseWriter, r *http.Request) {

}

func NostrWssDaemonHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Upgrade(w, r, nil, 0, 0)
	// netlify 是绝对不支持 websocket的：
	//  nostrd.go:15: websocket: the client is not using the websocket protocol: 'upgrade' token not found in 'Connection' header
	gopp.ErrPrint(err, r.Method, r.URL.String(), r.Header)
	gopp.NilPrint(err, "Upgrade wss ok", r.Method, r.URL.String(), r.Header)
	defer conn.Close()

	go func() {
		for {
			msgty, bdata, err := conn.ReadMessage()
			gopp.ErrPrint(err)
			if err != nil {
				break
			}
			switch msgty {
			case websocket.TextMessage:
			}
			log.Println(msgty, len(bdata), string(bdata))
		}
	}()

	go func() {
		for {
			// err := conn.WriteMessage(0, nil)
			// gopp.ErrPrint(err)
		}
	}()

	time.Sleep(9 * time.Second)
}
