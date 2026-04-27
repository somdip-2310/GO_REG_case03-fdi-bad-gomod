package main

// +23 force deploy

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"time"

	"github.com/nbd-wtf/go-nostr"

	"github.com/envsh/fedind/envcfg"
	"github.com/kitech/gopp"

	"github.com/envsh/fedind/backend"
	"github.com/envsh/fedind/fedcom"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-lambda-go/lambdacontext"

	// "github.com/aws/aws-lambda-go/events"
	// "github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/core"
	"github.com/awslabs/aws-lambda-go-api-proxy/gorillamux"
	"github.com/gorilla/mux"
	// "github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

var _ = envcfg.Mynode

// root url: https://fedind.netlify.app/.netlify/functions/api/

// we need the lambda Adapter, this is where we will pass our routing
// this is basically our proxy
var gorillaLambda *gorillamux.GorillaMuxAdapter
var gorillaLambdav2 *gorillamux.GorillaMuxAdapterV2

// We will use the builtin init function to setup the router
func init() {
	const shitpathpfx = backend.Nlyfuncpfxshit // "/.netlify/functions/api"

	r := mux.NewRouter()
	r = backend.SetAllHandler()
	// r.NotFoundHandler = http.HandlerFunc(handler404)

	sethandler := func(path string, f func(http.ResponseWriter, *http.Request)) *mux.Route {
		log.Println("SetHandler", path, "=>", shitpathpfx+path, reflect.TypeOf(f))
		f2 := func(w http.ResponseWriter, r *http.Request) {
			hthdr := fedcom.MakeCommHttpRespHeader(r)
			fedcom.SendCommHttpRespHeader(w, hthdr)
			f(w, r)
		}
		return r.HandleFunc(shitpathpfx+path, f2)
	}
	// we define a /today path, allowing only GET method
	// r.HandleFunc(shitpathpfx+"/today", getCurrentDate).Methods("GET")
	sethandler("/today", getCurrentDate).Methods("GET")
	sethandler("/nostr/sendevent", nostrSendEvent).Methods("POST")
	// sethandler("/nostr/streamevents", StreamHandler).Methods("GET")
	sethandler("/pgsqlpxy", func(w http.ResponseWriter, r *http.Request) {
		pgsqlpxyconstr := envcfg.Pgsqlconstr //  os.Getenv("pgsqlpxyconstr")
		ezauth := envcfg.Sqlpxyezauth        // os.Getenv("sqlpxyezauth")
		backend.PgsqlPxyHandler(ezauth, pgsqlpxyconstr, w, r)
	}).Methods("POST")

	sethandler("/dbreplicacond", func(w http.ResponseWriter, r *http.Request) {
		backend.DBReplicaCondHandler(envcfg.Sqlpxyezauth, envcfg.Pgsqlconstr, w, r)
	}).Methods("POST")

	sethandler("/getnote", func(w http.ResponseWriter, r *http.Request) {
		mskytoken := fedcom.MapFirstStr(envcfg.Mskytokens)
		mtxlogintoken := envcfg.Mtxaccesstoken
		backend.FediGetNoteHandler(mtxlogintoken, mskytoken, envcfg.Sqlpxyezauth, w, r)
	}).Methods("GET")

	// sethandler("/nostr/syncevents", func(w http.ResponseWriter, r *http.Request) {
	// 	w.WriteHeader(200)
	// 	backend.NostrSyncEvents(envcfg.Ablyapikeyrw, 7*time.Second)
	// })

	// sethandler("/nostrd", backend.NostrDaemonHandler).Methods("GET", "POST")
	sethandler("/nostrd", backend.NostrDaemonHandler).Methods("GET", "POST")

	gorillaLambda = gorillamux.New(r)
	// gorillaLambdav2 = gorillamux.NewV2(r)
}

// +4
func main() {
	backend.Dummy()
	lambda.Start(handler)
}

// handlers below

// /////
var (
	relays = []string{
		"wss://nostr.band",
		"wss://yabu.me",
		"wss://nostr.zoel.network",
	}
)

// 这样非常耗费平台的计算时长，还是要触发，然后goroutine执行，
// 看看goroutine的执行时长会不会计算在内。
// GET /api/nostr/syncevents/
// run about 10s and auto quit
func synceventsddd(w http.ResponseWriter, req *http.Request) {
	// body is event json
	var nowt = time.Now()
	var rcvcnt int

	defer log.Println("closed")
	pool := nostr.NewSimplePool(context.TODO())

	flusher, _ := w.(http.Flusher)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan *nostr.Event, 12345)

	go func() {
		defer close(ch)

		now := nostr.Now()
		incomming := pool.SubMany(ctx, relays, nostr.Filters{
			{
				Kinds: []int{
					nostr.KindTextNote,
					//nostr.KindRepost,
					//nostr.KindReaction,
				},
				Since: &now,
			},
		})
		for {
			select {
			case <-req.Context().Done():
				return
			case ev := <-incomming:
				ch <- ev.Event
			case <-ctx.Done():
				return
			}
		}
	}()

	var timeouted bool
	for !timeouted {
		var ev *nostr.Event
		leftdur := 8*time.Second - time.Since(nowt)
		if time.Since(nowt) > 8*time.Second {
			break
		}
		select {
		case <-time.After(leftdur):
			timeouted = true
		case ev = <-ch:
		}
		b, err := json.Marshal(ev)
		if err != nil {
			return
		}
		rcvcnt++
		_, err = w.Write(b)
		if err != nil {
			return
		}
		log.Println("flush", rcvcnt, len(b))
		flusher.Flush()
	}

	log.Println("done", req.Method, req.URL.String(), time.Since(nowt))
}

// 在netlify上实现，有两层缓存，无法实现流式响应的，改成matrix的同步模式。
// from: https://github.com/mattn/nostr-relay-http-chunk/blob/main/main.go
// GET /api/nostr/streamevents/
// long run proc
func StreamHandlerddd(w http.ResponseWriter, req *http.Request) {
	// body is event json
	var nowt = time.Now()

	defer log.Println("closed")
	pool := nostr.NewSimplePool(context.TODO())

	flusher, _ := w.(http.Flusher)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan *nostr.Event)

	go func() {
		defer close(ch)

		now := nostr.Now()
		incomming := pool.SubMany(ctx, relays, nostr.Filters{
			{
				Kinds: []int{
					nostr.KindTextNote,
					//nostr.KindRepost,
					//nostr.KindReaction,
				},
				Since: &now,
			},
		})
		for {
			select {
			case <-req.Context().Done():
				return
			case ev := <-incomming:
				ch <- ev.Event
			case <-ctx.Done():
				return
			}
		}
	}()

	for ev := range ch {
		b, err := json.Marshal(ev)
		if err != nil {
			return
		}
		_, err = w.Write(b)
		if err != nil {
			return
		}
		log.Println("flush")
		flusher.Flush()
	}

	log.Println("done", req.Method, req.URL.String(), time.Since(nowt))
}

// /api/nostr/sendevent/
func nostrSendEvent(w http.ResponseWriter, r *http.Request) {
	// body is event json
	backend.NostrSendEventRestApi(w, r)
}

func handler333(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	// If no name is provided in the HTTP request body, throw an error
	log.Println(req.RequestContext.HTTP.Path, req.RequestContext.HTTP.Method, req.RawPath, req.QueryStringParameters)
	return gorillaLambdav2.ProxyWithContext(ctx, req)
	// return events.APIGatewayV2HTTPResponse{}, nil
}

func handler(ctx context.Context, req events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {
	log.Println("Request", req.HTTPMethod, req.Path, req.PathParameters, len(req.Body))
	x := core.NewSwitchableAPIGatewayRequestV1(&req)
	y, err := gorillaLambda.ProxyWithContext(ctx, *x)

	z := &events.APIGatewayProxyResponse{}
	z.Body = y.Version1().Body
	z.StatusCode = y.Version1().StatusCode
	z.Headers = y.Version1().Headers
	log.Println("Response", req.HTTPMethod, req.Path, req.PathParameters, len(z.Body), z)
	return z, err
}

func handler111(ctx context.Context, req events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {

	lc, ok := lambdacontext.FromContext(ctx)
	if !ok {
		return &events.APIGatewayProxyResponse{
			StatusCode: 503,
			Body:       "Something went wrong :(",
		}, nil
	}

	cc := lc.ClientContext

	log.Println("Request", req.HTTPMethod, req.Path, req.PathParameters, len(req.Body))

	resp := &events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       "Hello, " + cc.Client.AppTitle + " " + gopp.TimeToFmt1Now(),
	}
	var comhdr = fedcom.PopCommHeader()
	resp.Headers = comhdr

	return resp, nil
}

func getCurrentDate(writer http.ResponseWriter, request *http.Request) {
	date := time.Now().String()
	fmt.Fprintf(writer, date)
}

// func handler404(writer http.ResponseWriter, request *http.Request) {
// 	log.Println(request.Method, request.URL.String())
// 	date := time.Now().String()
// 	fmt.Fprintf(writer, date)
// 	fmt.Fprintf(writer, "\n404 not found\n%s, %s\n", request.URL.String(), request.RequestURI)
// }

// docs
// https://rs-labs.io/2020/10/14/serverless-functions-in-go/
// https://www.thisdot.co/blog/build-your-backend-with-netlify-functions-in-20-minutes
