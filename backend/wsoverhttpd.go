package backend

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"reflect"
	"time"

	"github.com/ably/ably-go/ably"
	spjson "github.com/bitly/go-simplejson"
	"github.com/envsh/fedind/fedcom"
	"github.com/gorilla/websocket"
	"github.com/kitech/gopp"
)

type WsOverHttpd struct {
	port  int
	lsner net.Listener
}

func NewWsOverHttpd() *WsOverHttpd {
	me := &WsOverHttpd{}

	return me
}

func (me *WsOverHttpd) Start() error {
	for me.port = 33443; me.port < 65536; me.port++ {
		lsner, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", me.port))
		if err == nil {
			me.lsner = lsner
			break
		}
	}
	if me.lsner == nil {
		return fmt.Errorf("No free port, %d+", 33443)
	}

	go me.serveproc()
	return nil
}

func (me *WsOverHttpd) ConnUrl() string {
	return fmt.Sprintf("ws://127.0.0.1:%d/any", me.port)
}

func (me *WsOverHttpd) serveproc() {
	http.Serve(me.lsner, &wsserverhandler{})
}

type wsserverhandler struct {
}

func (me *wsserverhandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Println("websocket serve here", r.Method, r.URL.String(), r.Header)

	conn, err := websocket.Upgrade(w, r, nil, 0, 0)
	gopp.ErrPrint(err, conn != nil)

	go me.readproc(conn, r)
	go me.writeproc(conn, r)

	gopp.Forever()
}

func (me *wsserverhandler) readproc(wsconn *websocket.Conn, r *http.Request) {
	for {
		msgty, bdata, err := wsconn.ReadMessage()
		gopp.ErrPrint(err, msgty, len(bdata), wsconn.RemoteAddr())
		if err != nil {
			break
		}
		// write to upstream http server
		log.Println("wsserver recv", msgty, len(bdata), gopp.SubStr(string(bdata), 128))
	}
	log.Println("wsserver readproc stopped", wsconn.Subprotocol())
}

func (me *wsserverhandler) writeproc(wsconn *websocket.Conn, r *http.Request) {
	var hturl = NlyRestApiUrl(r.URL.String())
	log.Println("Polling from", fedcom.Getrequestip(r), "=to=>", hturl)
	for iter := 0; ; iter++ {
		bdata, err := fedcom.HttpGetRaw(hturl, nil, "", nil)
		gopp.ErrPrint(err, iter, len(bdata))
		if err != nil {
			// check if is recoverable error
			gopp.SleepSec(3)
			continue
		}
		// unpack data and write to wsconn
		buf := bytes.NewReader(bdata)
		for idx := 0; buf.Len() > 0; idx++ {
			blen := buf.Len()
			log.Println("buf left", len(bdata), buf.Len())
			jso, err := spjson.NewFromReader(buf)
			log.Println("buf left", len(bdata), buf.Len())
			if buf.Len() == blen {
				log.Println("wtf read none, maybe not json", buf.Len(), gopp.SubStr(string(bdata), 128))
			}
			gopp.ErrPrint(err, idx, buf.Len(), gopp.SubStr(string(bdata), 128))
			if err != nil {
				break
			}
			rdata, err := jso.MarshalJSON()
			gopp.ErrPrint(err, len(rdata))
			log.Println("unpack record", idx, gopp.SubStr(string(rdata), 128))

			err = wsconn.WriteMessage(1, rdata)
			gopp.ErrPrint(err)
		}
	}
}

////////

type WsOverAblyd struct {
	port       int
	lsner      net.Listener
	ablyapikey string // ro key is fine
}

func NewWsOverAblyd(ablyapikey string) *WsOverAblyd {
	me := &WsOverAblyd{}
	me.ablyapikey = ablyapikey
	return me
}

func (me *WsOverAblyd) Start() error {
	for me.port = 33443; me.port < 65536; me.port++ {
		lsner, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", me.port))
		if err == nil {
			me.lsner = lsner
			break
		}
	}
	if me.lsner == nil {
		return fmt.Errorf("No free port, %d+", 33443)
	}

	go me.serveproc()
	return nil
}

func (me *WsOverAblyd) ConnUrl() string {
	return fmt.Sprintf("ws://127.0.0.1:%d/any", me.port)
}

func (me *WsOverAblyd) serveproc() {
	x := &wsserverhandler2{}
	x.ablyapikey = me.ablyapikey
	http.Serve(me.lsner, x)
}

// ably upstream
type wsserverhandler2 struct {
	ablyapikey string
}

type wssrequest struct {
	donech   chan int
	doneproc int
}

func (r *wssrequest) setdone() {
	for i := 0; i < 3; i++ {
		r.donech <- 1
	}
}
func (r *wssrequest) waitone() {
	select {
	case <-r.donech:
	}
}

func (me *wsserverhandler2) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var nowt = time.Now()
	log.Println("websocket serve here", r.Method, r.URL.String(), r.Header)

	conn, err := websocket.Upgrade(w, r, nil, 0, 0)
	gopp.ErrPrint(err, conn != nil, r.Method, r.URL.String(), r.Header)
	if err != nil {
		return
	}

	req := &wssrequest{}
	req.donech = make(chan int, 20)

	go me.readproc(conn, r, req)
	go me.writeproc(conn, r, req)

	defer conn.Close()
	req.waitone()
	req.doneproc += 1
	log.Println("done", req.doneproc, r.Method, r.URL.String(), r.RemoteAddr, time.Since(nowt))
}

func (me *wsserverhandler2) readproc(wsconn *websocket.Conn, r *http.Request, r2 *wssrequest) {
	for {
		msgty, bdata, err := wsconn.ReadMessage()
		gopp.ErrPrint(err, msgty, len(bdata), wsconn.RemoteAddr())
		if err != nil {
			r2.setdone()
			break
		}
		// write to upstream http server
		log.Println("wsserver recv, todo fwdtoupstream", msgty, len(bdata), gopp.SubStr(string(bdata), 128))
	}
	r2.doneproc += 1
	log.Println("wsserver readproc done", r2.doneproc, wsconn.Subprotocol())

}

func (me *wsserverhandler2) writeproc(wsconn *websocket.Conn, r *http.Request, r2 *wssrequest) {
	log.Println("Polling from", fedcom.Getrequestip(r), "==>", "ably.nostr.events")

	ablycli, err := connectably(me.ablyapikey)
	gopp.ErrPrint(err, me.ablyapikey)
	chano := ablycli.Channels.Get("nostr.events")

	var towschan = make(chan any, 30)
	defer close(towschan)
	go func() {
		defer func() { r2.doneproc += 1 }()
		for {
			log.Println("entry loop222...")
			select {
			case <-r2.donech:
				log.Println("donech got and done")
				return
			case data, ok := <-towschan:
				if !ok {
					log.Println("datach close and done")
					return
				}
				err = wsconn.WriteMessage(1, []byte(data.(string)))
				gopp.ErrPrint(err)
				if err != nil {
					log.Println("wssend error and done")
					r2.setdone()
					return
				}
			}
		}
	}()

	// nonblock call
	cancelfn, err := chano.SubscribeAll(context.TODO(), func(m *ably.Message) {
		// m.Data = nostr.IncomingEvent
		if m == nil {
			log.Println("wtf m=nil", 0)
			return
		}
		log.Println("gotev", m.Name, reflect.TypeOf(m.Data), m.Encoding)
		towschan <- m.Data
	})
	gopp.ErrPrint(err, cancelfn)
	if err == nil {
		defer cancelfn()
	}
	if err != nil {
		// break
		r2.setdone()
	}

	r2.waitone()
	r2.doneproc += 1
	log.Println("wsserver writeproc done", r2.doneproc, wsconn.Subprotocol())
}
