package backend

import (
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/kitech/gopp"
)

func TestCLOG0(t *testing.T) {

	err := Logflare("hehhe" + time.Now().String())
	if err != nil {
		t.Error(err)
	}

	err = Sematext("sssseeee" + time.Now().String())
	if err != nil {
		t.Error(err)
	}

	err = Sumologic("sssseeee" + time.Now().String())
	if err != nil {
		t.Error(err)
	}
}

func TestCLOGbulk(t *testing.T) {
	var logs = []string{"bulklog111", "bulklog222", "bulklog333"}
	for i, v := range logs {
		logs[i] = v + time.Now().String()
	}

	if true {
		err := LogflareBulk(logs...)
		if err != nil {
			t.Error(err)
		}
	}
	if false {
		err := SematextBulk(logs...)
		if err != nil {
			t.Error(err)
		}
	}

	if false {
		err := SumologicBulk(logs...)
		if err != nil {
			t.Error(err)
		}
	}
}

func TestCLOG2(t *testing.T) {
	lc := LimitCacherNew[string](3, 3*time.Second, func(t []string, full bool, timeo bool) {
		log.Println("notified", t, full, timeo)
	})
	for i := range 10 {
		lc.Add(fmt.Sprintf("log%d", i))
		gopp.SleepMs(800)
	}

	gopp.SleepSec(1)
	lc.Add("log888")
	lc.Flush()
	log.Println("hhehhe")
	gopp.SleepSec(1)

}
