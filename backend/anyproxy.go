package backend

import (
	// "encoding/json"
	"fmt"
	"os"
	// "io/ioutil"
	"log"
	// "net/http"
	// "strings"
	// "unsafe"
	"flag"
	"net"
	"context"

	"github.com/kitech/gopp"

	_ "github.com/wzshiming/anyproxy/init"
	_ "github.com/wzshiming/anyproxy/pprof"
	"github.com/wzshiming/anyproxy"
)

func init() {
	go run_socks_server()

}

type Options struct {
	proxy_port int
	// http_port int
}
var opts = Options{9933, } // 9996

func run_socks_server() {
	address := fmt.Sprintf(":%v", opts.proxy_port)
	gopp.Info("socks4/5/http", address)

	logger := log.New(os.Stderr, "[any proxy] ", log.LstdFlags)
	var dialer net.Dialer

	addrs := flag.Args()
	if address != "" {
		addrs = append(addrs, "http://"+address, "socks4://"+address, "socks5://"+address, "ssh://"+address, "pprof://"+address)
	}

	conf := anyproxy.Config{
		Dialer: &dialer,
		Logger: logger,
	}

	svc, err := anyproxy.NewAnyProxy(context.Background(), addrs, &conf)
	if err != nil {
		logger.Println(err)
		return
	}
	logger.Printf("listen %s", addrs)
	err = svc.Run(context.Background())
	if err != nil {
		logger.Println(err, ",goth exit")
	}
}
