package handler

// forcce build +1

import (
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"
)

// todo rename filename to v1
// so url show /api/webdav?

// vercel entry
func DummyHandler(w http.ResponseWriter, r *http.Request) {
	var nowt = time.Now()
	defer func() {
		var dtime = time.Since(nowt)
		log.Println("Request in", dtime, r.Method, r.URL.String())
	}()

}
