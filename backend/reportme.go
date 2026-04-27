package backend

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/envsh/fedind/envcfg"
	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
)

func Reportself() {
	//var urlbase = "https://fedin.42web.io/api/reportme.php?node=" + mynode
	var urlbase = "https://fedints.yatseni.workers.dev/reportme?node=" + envcfg.Mynode
	var i = 0
	for ; ; i++ {
		// 2、3、5、7、11、13、17、19、23、29、31、37、41、43、47、53、59、61、67、71、73、79、83、89、97
		time.Sleep(31 * time.Second)
		var uptime = time.Now().Sub(gopp.StartTime).Milliseconds()
		var urla = urlbase + fmt.Sprintf("&uptime=%d&n=%d", uptime, rand.Uint32())
		var headers = map[string]string{
			"cookie":     "__test=d7c3d42d3eb870670021e4b464d1c0c3",
			"user-agent": "Firefox 123"}
		var resp, err = fedcom.HttpGetJson(urla, headers, "")
		var respstr = fmt.Sprintf("%v", resp)
		log.Println(i, uptime, urla, err, respstr)
	}
}
