package backend

import (
	"log"
	"testing"
)

func TestRunjs(t *testing.T) {
	{
		res, err := xRunjsStr("-p", "x=1+2+3")
		// log.Println(res)
		if err != nil {
			t.Error(err)
		} else if res != "6" {
			t.Error("want", "6", "but", res)
		}
	}
	{
		// const out = process.stdout.write.bind(process.stdout);
		res, err := xRunjsStr("-e", "x=1+2+3;process.stdout.write('66'+x);")
		// log.Println(res)
		if err != nil {
			t.Error(err)
		} else if res != "666" {
			t.Error("want empty", "but", res)
		}
	}
	{
		// const out = process.stdout.write.bind(process.stdout);
		res, err := xRunjsStr("-e", "x=1+2+3;console.log('66'+x);")
		log.Println(res)
		if err != nil {
			t.Error(err)
		} else if res != "666" {
			t.Error("want empty", "but", res)
		}
	}

}

func TestCallJscApi(t *testing.T) {
	CallJscApi()
}
