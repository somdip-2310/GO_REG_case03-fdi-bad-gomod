package envcfg

import (
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"runtime"

	"github.com/kitech/gopp"
	// "testing"
)

// env or config
// move from api/v1.go
// used for api/v1.go, netlify/funcs/api.go

// type Envvarsty struct {
var (
	InitLoaded         bool
	Loglevel       string
	Circletoken    string
	Circleciapikey string
	Workflowid     string
	Workdir        string
	Giphyapikey    string
	GithubToken    string
	Groqapikey     string

	Mtxserver      string
	Mtxusername    string
	Mtxpassword    string
	Mtxaccesstoken string
	Mtxusrinfo     string

	Sqlpxyezauth string
	Slkchanmap   map[string]string // id <=> name
	Mtxchanmap   map[string]string // name <=> id
	Nostrchanmap map[string]string // name => id
	Nostrseckey  string            // yt002, send account
	Nostrpubkeys map[string]string // name => pubkey show format
	Mskytokens   map[string]string // instance => token

	JoplinChanmap map[string]string // name <=> id

	// 没有群组，发送到指定的用户列表，可以包括 mastodon id
	Mskyids []string //  @name@instance

	MstdmskyNostrpubkeys map[string]string // name <=> id

	Slkchallangesec string

	Pgsqlconstr  string
	Ablyapikeyrw string
	Ablyapikeyro string

	LogflareSrcid  string
	LogflareApikey string

	SematextApikey string

	SumologicSrcid  string
	SumologicApikey string

	Googlesearchapikeys map[string]string // cx => key

	CloudflareAIAccount string
	CloudflareAIToken   string
	CloudflareWorkerUrl string

	Tgroomrsses map[string]string // roomname => https

	Mynode   string = "unknown" // vercel/onrender/netlify...
	Exepath  string
	Mineip   string
	Localips []string
)

// }

const (
	FediNodeVercel     = "vercel"
	FediNodeOnrender   = "onrender"
	FediNodeEdgeone    = "edgeone"
	FediNodeCloudflare = "cloudflare"
	FediNodeEnvsnet    = "envsnet"
	FediNodeSnapdeparm = "snapdeparm"
	FediNodeNetlify    = "netlify"
	FediNodeWebappio   = "webappio" // gone
	FediNodeVpsNolmt   = "vpsnolmt" // todo
	FediNodeTesting    = "testing"
	FediNodeLocal      = "local"
	FedinNodeAndroid   = "android"
)

func init() {
	log.SetFlags(log.Flags() | log.Lshortfile)
	Exepath = getexepath()
	loadmynodeinfo()
	loadcfgfiletoenv()
	loadenvvars()
	ips, err := GetLocalIPs()
	if err != nil {
	}
	for _, ip := range ips {
		Localips = append(Localips, ip.String())
	}
	InitLoaded = true
}

func IsTesting() bool {
	return Mynode == FediNodeTesting
}

func loadcfgfiletoenv() {

	localfile := "./secenvs.cfg"
	bdata, err := os.ReadFile(localfile)
	if err == os.ErrNotExist ||
		(err != nil && strings.Contains(err.Error(), "no such file or directory")) {
	} else if err != nil {
		log.Println(err, localfile)
	} else if err == nil {
		var setcnt = 0
		var errcnt = 0
		lines := strings.Split(string(bdata), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			eqpos := strings.Index(line, "=")
			if eqpos > 0 {
				key := line[:eqpos]
				value := line[eqpos+1:]
				// log.Println(key, value)
				err = os.Setenv(key, value)
				if err != nil {
					log.Println("why", err, line)
					errcnt++
				} else {
					setcnt++
				}
			} else {
				log.Println("invalid evnline", line)
			}
		}
		log.Println("setenv count", setcnt, errcnt)
	}
}

func loadenvvars() {

	Loglevel = os.Getenv("loglevel")
	Circleciapikey = os.Getenv("circleciapikey")
	Workflowid = os.Getenv("CIRCLE_WORKFLOW_ID")
	Workdir = os.Getenv("PWD")
	Giphyapikey = os.Getenv("giphyapikey")
	Pgsqlconstr = os.Getenv("pgsqlpxyconstr")
	GithubToken = os.Getenv("githubtoken")
	Groqapikey= os.Getenv("groqapikey")

	var envline string
	// format: server,username,password,accesstoken
	// server just hostname, no http:// prefix and / suffix
	envline = os.Getenv("mtxusrinfo")
	Mtxusrinfo = envline
	fields := strings.Split(envline, ",")
	if len(fields) > 3 {
		Mtxserver = fields[0]
		Mtxusername = fields[1]
		Mtxpassword = fields[2]
		Mtxaccesstoken = fields[3]
	} else {
		log.Println("Invalid mtxusrinfo format", envline)
	}

	Sqlpxyezauth = os.Getenv("sqlpxyezauth")

	// format: name1,id1,name2,id2,name3,id3
	Slkchanmap = kvlinetomap("slkchanmap", true)

	// format: name1,id1,name2,id2,name3,id3
	Mtxchanmap = kvlinetomap("matrixchanmap", true)

	// format: name1,id1,name2,id2,name3,id3
	Nostrchanmap = kvlinetomap("nostrchanmap", false)

	Nostrseckey = os.Getenv("nostrseckey")

	Nostrpubkeys = kvlinetomap("nostrpubkeys", true)

	Mskytokens = kvlinetomap("mskytokens", false)

	Mskyids = strings.Split("mskyids", ",")

	MstdmskyNostrpubkeys = kvlinetomap("mstdmskynostrpubkeys", true)

	Ablyapikeyrw = os.Getenv("ablyapikeyrw")
	Ablyapikeyro = os.Getenv("ablyapikeyro")

	JoplinChanmap = kvlinetomap("joplinchanmap", true)

	Googlesearchapikeys = kvlinetomap("googlesearchapikeys", false)

	{
		var kvs = kvlinetomap("cloudlogtokens", false)
		LogflareSrcid = kvs["logflare.srcid"]
		LogflareApikey = kvs["logflare.apikey"]

		SematextApikey = kvs["sematext.apikey"]

		SumologicSrcid = kvs["sumologic.srcid"]
		SumologicApikey = kvs["sumologic.apikey"]
	}

	{
		var kvs = kvlinetomap("cloudflare", false)
		CloudflareAIAccount = kvs["ai.account"]
		CloudflareAIToken = kvs["ai.token"]
		CloudflareWorkerUrl = kvs["workerurl"]
	}

	{
		Tgroomrsses = kvlinetomap("tgroomrsses", false)
	}

	if len(kvlinetomapooops) > 0 {
		log.Println("Ooops empty env", kvlinetomapooops, gopp.Retn(os.Getwd()))
	}
}

var kvlinetomapooops []string

// format: name1,id1,name2,id2,name3,id3
func kvlinetomap(envname string, bidirmap bool) map[string]string {
	var resmap = map[string]string{}

	// wkdir, _ := os.Getwd()
	kvline := os.Getenv(envname)
	if kvline == "" {
		// log.Println("Ooops empty env", envname, wkdir, Mynode)
		kvlinetomapooops = append(kvlinetomapooops, envname)
		return resmap
	}

	fields := strings.Split(kvline, ",")
	if len(kvline) > 0 && len(fields) > 1 && len(fields)%2 == 0 {
		// log.Println("refmtcfg", len(fields), strings.ReplaceAll(kvline, ",", "\n"), kvline)
		for i := 0; i < len(fields); i += 2 {
			resmap[fields[i]] = fields[i+1]
			if bidirmap {
				resmap[fields[i+1]] = fields[i]
			}
		}
	} else {
		log.Println("Ooops", len(fields), len(kvline), envname, kvline)
	}

	return resmap
}

/////

func loadmynodeinfo() {
	wkdir, err := os.Getwd()
	if err != nil {
		log.Println(err)
	}
	homedir, err := os.UserHomeDir()

	hostname, err := os.Hostname()
	names := os.Environ()
	for _, name := range names {
		value := strings.ToLower(os.Getenv(name))
		name = strings.ToLower(name)
		if strings.Contains(name, "netlify") || strings.Contains(value, "netlify") {
			Mynode = "netlify"
			break
		} else if strings.Contains(name, "vercel") || strings.Contains(value, "vercel") {
			Mynode = "vercel"
			break
		} else if strings.Contains(name, "tencent") {
			Mynode = "edgeone"
			break
		}
	}

	// log.Println(Exepath, "+++++++++")
	switch Exepath {
	case "/root/sampleapp":
		Mynode = "webapp.io"
	case "/var/task/bootstrap": // vercel 和 netlify 都呢这个名字
		// Mynode = "vercel"
	default:
		// /opt/render/project/go/src/github.com/envsh/fedind
		if strings.HasPrefix(wkdir, "/opt/render/project/") {
			Mynode = "onrender"
		} else if runtime.GOARCH == "arm64" && homedir == "/root" {
			Mynode = FediNodeSnapdeparm
		} else if strings.HasPrefix(Exepath, "/home/ya") ||
			strings.HasPrefix(hostname, "envs.net") {
			Mynode = "envsnet"
		} else if strings.HasPrefix(Exepath, "/Users/") ||
			strings.HasPrefix(Exepath, "/home/") {
			Mynode = "local"
		} else if strings.HasSuffix(Exepath, ".test") {
			Mynode = "testing"
		} else if strings.HasPrefix(Exepath, "/data/user") {
			Mynode = "android"
		} else if strings.HasPrefix(Exepath, "/system/bin/app_process") {
			// /system/bin/app_process{64,32}???
			Mynode = "android"
		} else {

		}

		// android crash
		// if testing.Short() {
		// 	Mynode = "testing"
		// }
	}
}

func getexepath() string {
	exe, err := os.Executable()
	if err != nil {
		log.Println(err)
	}
	realexe, err := filepath.EvalSymlinks(exe)
	if err != nil {
		log.Println(err, exe)
		return exe
	}
	return realexe
}

func GetLocalIPs() ([]net.IP, error) {
	var ips []net.IP
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}

	for _, addr := range addresses {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				ips = append(ips, ipnet.IP)
			}
			if ipnet.IP.To16() != nil {
				// log.Println(ipnet.IP)
			}
		}
	}
	// log.Println(ips)
	return ips, nil
}
