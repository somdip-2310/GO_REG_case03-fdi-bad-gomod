package main

import (
	"log"

	"time"

	hhh "github.com/envsh/fedind/api"
	"github.com/envsh/fedind/backend"
)

func main() {
	log.SetFlags(log.Flags() | log.Lshortfile)
	log.Println(time.Now())
	log.Println("hhh.Handler", hhh.Handler)
	if false {
		hhh.Handler(nil, nil)
		backend.Dummy()
	}

	hhh.Xmain()
}
