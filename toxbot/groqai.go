package toxbot

import (
	// "log"
	"os"
	// "math/rand"
	// "strconv"
	"strings"

	// "github.com/envsh/go-toxcore-c"
	"github.com/envsh/toxera/tbcom"
	_ "github.com/envsh/toxera/tbecho"
	_ "github.com/envsh/toxera/tbcmd"
	_ "github.com/envsh/toxera/tbtmpl"

	"github.com/TokTok/go-toxcore-c"
	"github.com/kitech/gopp"
	"github.com/kitech/touse/oai"
	// "github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"

	// _ "github.com/envsh/fedind/httpfs"
	"github.com/envsh/fedind/envcfg"
)

//
type GroqAiBot struct {
}

func init() {
	tbcom.Regit(newGroqAiBot)
}

func newGroqAiBot() *GroqAiBot{
	b := &GroqAiBot{}
	return b
}


func (b *GroqAiBot) OnFriendMessage(t *tox.Tox, friendNumber uint32, message string, userData any) {
	if debug {
		log.Println("on friend message:", friendNumber, message)
	}

	var cmdpfx = "!groq"
	var ismat = strings.HasPrefix(message, cmdpfx+" ")
	if !ismat { return }

	var apikey = os.Getenv("groqapikey")
	if apikey == "" {
		apikey = envcfg.Groqapikey
	}

	go func() {
		res, err := oai.GroqAi(apikey, message[5:])
		gopp.ErrPrint(err, res)

		if err != nil { res = err.Error() }
		if len(res) > 999 { res = gopp.SubStr(res, 999) }
		n, err := t.FriendSendMessage(friendNumber, res)
		gopp.ErrPrint(err, n)
	}()
}
