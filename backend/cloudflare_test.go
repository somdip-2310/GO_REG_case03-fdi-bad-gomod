package backend

import (
	"bytes"
	"log"
	"time"

	// "crypto/rand"
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/kitech/gopp"
)

func _TestCfd1Sqlpxy(t *testing.T) {
	sp := NewCfd1Sqlpxy(cfd1wsurl)
	// sp.Connect()

	var reqobj = SqlpxyParam{}
	reqobj.Sqlty = "raw"
	reqobj.Sql = "select * from  sqlite_master where 1=1"
	var bdata, err = json.Marshal(reqobj)
	gopp.ErrPrint(err)
	// log.Println(string(bdata))
	// err = sp.c2.WriteMessage(bdata)
	// gopp.ErrPrint(err)

	var rdbuf = bytes.NewBuffer(nil)
	// err = sp.c2.ReadMessage(context.TODO(), rdbuf)
	gopp.ErrPrint(err)
	// log.Println(rdbuf.Len(), len(rdbuf.Bytes()), string(rdbuf.Bytes()))
	var sprsp = &SqlpxyResponse{}
	err = json.Unmarshal(rdbuf.Bytes(), sprsp)
	gopp.ErrPrint(err)
	if err != nil {
		t.Fail()
	}

	// err = sp.Close()
	if err != nil {
		t.Error(err)
	}
	// gopp.SleepSec(6)
	gopp.GOUSED(sp, bdata)
}

func TestCfd1Sqlpxy2(t *testing.T) {
	sp := NewCfd1Sqlpxy(cfd1wsurl)
	// sp.Connect()

	var reqobj = SqlpxyParam{}
	reqobj.Sqlty = "raw"
	reqobj.Sql = "select * from  sqlite_master where 1=1"

	rsp, err := sp.Exec(&reqobj)
	gopp.ErrPrint(err)
	if err != nil {
		t.Fail()
	}
	if rsp.Rows == nil {
		t.Fail()
	}
	if len(rsp.Rows) == 0 {
		t.Fail()
	}

	// err = sp.Close()
	if err != nil {
		t.Error(err)
	}
	// gopp.SleepSec(6)
}

func TestCfd1Sqlpxy3(t *testing.T) {
	sp := NewCfd1Sqlpxy(cfd1wsurl)
	// sp.Connect()

	var reqobj = SqlpxyParam{}
	reqobj.Sqlty = "raw"
	reqobj.Sql = "select * from  keyvals  where 1=1 limit 3"

	rsp, err := sp.Exec(&reqobj)
	gopp.ErrPrint(err)
	if err != nil {
		t.Fail()
	}
	if rsp.Rows == nil {
		t.Fail()
	}

	// err = sp.Close()
	if err != nil {
		t.Error(err)
	}
	// gopp.SleepSec(6)
}

func TestJobQ1(t *testing.T) {
	var jq = JobQ()
	item, err := jq.Getone()
	gopp.ErrPrint(err)
	if item.Id == 0 {
		// t.Fail()
	}
}

func TestJobQ2(t *testing.T) {
	var jq = JobQ()
	var rdkey = gopp.RandStrHex(8)
	var rdvalue = gopp.RandStrHex(18)
	err := jq.Enqueue(rdkey, rdvalue, time.Duration(rand.Int()), rand.Int())
	gopp.ErrPrint(err)
	if err != nil {
		t.Error(err)
	}

	item, err := jq.Getone()
	gopp.ErrPrint(err)
	if item.Id == 0 {
		t.Error("why id zero", item)
	}

	err = jq.Remove(item.Id)
	gopp.ErrPrint(err)
	if err != nil {
		t.Error(err, item.Id)
	}
}

func TestJobQ3(t *testing.T) {
	var jq = JobQ()
	var rdkey = gopp.RandStrHex(9)
	var rdvalue = gopp.RandStrHex(19)
	err := jq.Enqueue(rdkey, rdvalue, time.Duration(rand.Int()), rand.Int())
	gopp.ErrPrint(err)

	item, err := jq.Getone()
	gopp.ErrPrint(err)
	if item.Id == 0 {
		t.Fail()
	}

	if item.Id != 0 {
		err = jq.Dequeue(item.Id, "finished")
		if err != nil {
			t.Error(err, item.Id)
		}

		err = jq.Requeue(item.Id)
		if err != nil {
			t.Error(err, item.Id)
		}
	}

	err = jq.Remove(item.Id)
}

func TestJobQ4(t *testing.T) {
	var jq = JobQ()
	items, err := jq.List(0, 20)
	gopp.ErrPrint(err)
	log.Println("got items:", len(items))
}
