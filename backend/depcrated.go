package backend

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/envsh/fedind/fedcom"
)

// depcrecated
func ltcronself() {

	var urlbase = "https://fedin.onwebapp.io/?ltcron=" // Fromip 10.244.8.0:33164
	urlbase = "https://fedin.vercel.app/api/crontask.php?ltcron="
	urlbase = "https://fedind.vercel.app/api/v1?ltcron="
	var isonline = os.Getenv("USER") == "root"
	var i = 0
	for ; ; i++ {
		if isonline {
			//time.Sleep(13 * time.Minute)
		} else {
			// time.Sleep(13 * time.Second)
		}
		// 2、3、5、7、11、13、17、19、23、29、31、37、41、43、47、53、59、61、67、71、73、79、83、89、97
		time.Sleep(31 * time.Second)
		var url = urlbase + fmt.Sprintf("%d", rand.Uint32())
		var resp, err = fedcom.HttpGetJsonMap(url, nil)
		var respstr = fmt.Sprintf("%v", resp)
		log.Println(i, url, err, respstr)
	}
}

// depcrecated
func tryrerun() {

	url := "https://circleci.com/api/v2/workflow/5034460f-c7c4-4c43-9457-de07e2029e7b"

	req, _ := http.NewRequest("GET", url, nil)

	req.Header.Add("authorization", "Basic REPLACE_BASIC_AUTH")

	res, _ := http.DefaultClient.Do(req)

	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	fmt.Println(res)
	fmt.Println(string(body))

}
