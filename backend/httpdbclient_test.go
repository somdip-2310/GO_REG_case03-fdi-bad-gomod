package backend

import (
	"log"
	"testing"
	"time"

	"github.com/kitech/gopp"
)

func TestHtdbLoadSome(t *testing.T) {
	var nowt = time.Now().Add(-1 * time.Hour)
	jso, err := HtdbLoadSomeLatest("slack", nowt)
	gopp.ErrPrint(err)
	log.Println(jso)
}
