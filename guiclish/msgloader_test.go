package guiclish

import (
	"testing"
)

func TestMsgld1(t *testing.T) {
	mld := MsgLoaderNew("", "", "")
	mld.loadsyncmetas()
	// log.Println()
}
