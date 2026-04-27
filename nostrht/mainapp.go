package nostrht

import (
	"time"

	"github.com/kitech/gopp"
)

// loop here
func Main(encpk, wsurl string) {
	for {
		LoopOnce2(encpk, wsurl, "")
	}
}
func MainSL(encpk, wsurl string, apiurl string) {
	for {
		LoopOnce2(encpk, wsurl, apiurl)
	}
}

func LoopOnce2(encpk, wsurl string, apiurl string) {
	var cli *Client
	if apiurl != "" {
		cli = New(wsurl, encpk, apiurl)
	} else {
		cli = New(wsurl, encpk)
	}

	// cli.GetRelayInfodoc()
	if cli.LoadMetaData() {
		cli.states = gopp.Sliceof(State{}, State{}, State{})
		cli.SwitchRelay()
	}
	defer cli.Close()

	nowt := time.Now()
	for {
		if time.Since(nowt) > gopp.DurandSec(10, 0) {
			break
		}

		LoopOnce(cli)
		time.Sleep(gopp.DurandMs(1000, 1000))
	}
}

func LoopOnce(cli *Client) {
	rdnos := gopp.RandNumsNodup(0, 11, 1)
	// log.Println(rdnos)
	for _, no := range rdnos {
		switch no {
		case 0:
			cli.Metadata0()
		case 1:
			cli.ListMyChannels()
		case 2:
			cli.ListMyContacts()
		case 3:
			cli.ListMyUsergroup()
		case 4:
			cli.ListMyFollows()
		case 5:
			cli.ListMyFollows()
		case 6:
			cli.ListMyRelays()
		case 7:
			cli.ListMyBookmarks()
		case 8:
			cli.SwitchRelay()
		case 9:
			cli.SaveMetaData()
		case 10:
			cli.GetRelayInfodoc()
		}
		time.Sleep(gopp.DurandMs(123, 321))
	}
	cli.DumpMsgFltExcept1()
	cli.SaveMetaData()

}
