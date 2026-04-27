package guiclish

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/kitech/gopp"

	// _ "github.com/JesusIslam/tldr"
	// _ "github.com/didasy/tldr"
	_ "github.com/alixaxel/pagerank"
	_ "mvdan.cc/xurls/v2"
)

// inms
var uitmzone int64

func SetUitmzone(v int64) { uitmzone = v }

type miscui struct {
}

func (me *miscui) IsMobile() bool {
	return runtime.GOOS == "android"
}

var fakefyneui *miscui

func qdev() *miscui {
	if fakefyneui == nil {
		fakefyneui = &miscui{}
	}
	return fakefyneui
}

func TimeToHhmm(t time.Time) string {
	tv := gopp.TimeToFmt1(t)
	return tv[11:16]
}
func TimemsToHhmm(ms int64) string {
	t := time.UnixMilli(ms)
	return TimeToHhmm(t)
}

func Timems2Batch0(ms int64) string {
	return fmt.Sprintf("t%v%s", ms, strings.Repeat("_0", 9))
}
