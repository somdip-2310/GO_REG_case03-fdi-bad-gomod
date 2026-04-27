package guiclish

import (
	"log"
	"net"
	"reflect"
	"strings"
	"unicode"

	spjson "github.com/bitly/go-simplejson"
	"github.com/kitech/gopp"
)

const closesrvcmd = "---shutdown keyword---"
const None = "None"

func tranbywudao(sentence string) string {
	// sentence := "hello world123!!!"
	words := sentencesplit(sentence)
	var results []string
	for i := 0; i < len(words); i += 2 {
		if words[i] == "y" {
			trval := tranword(words[i+1])
			if trval == None {
				results = append(results, " "+words[i+1])
			} else {
				results = append(results, " "+words[i+1]+"("+trval+")")
			}
		} else {
			results = append(results, " "+words[i+1])
		}
	}
	log.Println(results)
	return strings.Join(results, "")
}

func maindemo() {
	sentence := "hello world123!!!"
	results := tranbywudao(sentence)
	log.Println(results)
}
func sentencesplit(sentence string) []string {
	words := []string{} //
	var word string
	var noword string
	for _, r := range sentence {
		if unicode.IsLetter(r) {
			if noword != "" {
				words = append(words, "n", noword)
				noword = ""
			}
			word += string(r)
		} else {
			if word != "" {
				words = append(words, "y", word)
				word = ""
			}
			if unicode.IsSpace(r) {
			} else {
				noword += string(r)
			}
		}
	}
	if word != "" {
		words = append(words, "y", word)
	}
	if noword != "" {
		words = append(words, "n", noword)
	}
	log.Println(len(words), words)
	return words
}

// word 就是一个单词
func tranword(word string) string {
	srvadr := "127.0.0.1:23764"
	con, err := net.Dial("tcp", srvadr)
	gopp.ErrPrint(err)
	if err != nil {
		return None
	}

	_, err = con.Write([]byte(word))
	gopp.ErrPrint(err)
	var buf = make([]byte, 8192)
	n, err := con.Read(buf)
	gopp.ErrPrint(err)
	// log.Println("n", n, string(buf[:n]))
	if err != nil {
		return None
	}
	res := string(buf[:n])
	if res == "None" {
		log.Println("not found", word)
		return res
	}

	jso, err := spjson.NewJson(buf[:n])
	gopp.ErrPrint(err, n, string(buf[:n]))
	if err != nil {
		return None
	}
	jso.Del("sentence")
	// log.Println(jso)
	// log.Println(jso.Get("pronunciation"))
	// log.Println(jso.Get("paraphrase"))
	valx := jso.Get("paraphrase")
	val0 := gopp.FirstofGv(valx.MustArray())
	// log.Println(val0, reflect.TypeOf(val0))
	fld := strings.FieldsFunc(val0.(string), func(r rune) bool { return r == ' ' || r == ';' || r == '；' })
	// log.Println(len(fld), fld)
	trwords := fld[1:]
	// log.Println(len(trwords), trwords)
	con.Close()

	if len(trwords) > 2 {
		trwords = trwords[:(len(trwords)+1)/2]
		// log.Println(trwords)
	}

	rv := gopp.RandofGv(trwords)
	return rv
}

func main111() {
	srvadr := "127.0.0.1:23764"
	con, err := net.Dial("tcp", srvadr)
	gopp.ErrPrint(err)
	log.Println(con)

	// cmd 就是一个单词
	cmd := "worlds"
	_, err = con.Write([]byte(cmd))
	gopp.ErrPrint(err)
	var buf = make([]byte, 8192)
	n, err := con.Read(buf)
	gopp.ErrPrint(err)
	// log.Println("n", n, string(buf[:n]))
	res := string(buf[:n])
	if res == "None" {
		log.Println("not found", cmd)
		return
	}

	jso, err := spjson.NewJson(buf[:n])
	gopp.ErrPrint(err)
	jso.Del("sentence")
	log.Println(jso)
	// log.Println(jso.Get("pronunciation"))
	log.Println(jso.Get("paraphrase"))
	valx := jso.Get("paraphrase")
	val0 := gopp.FirstofGv(valx.MustArray())
	log.Println(val0, reflect.TypeOf(val0))
	fld := strings.FieldsFunc(val0.(string), func(r rune) bool { return r == ' ' || r == ';' || r == '；' })
	log.Println(len(fld), fld)
	trwords := fld[1:]
	log.Println(len(trwords), trwords)

	con.Close()
}
