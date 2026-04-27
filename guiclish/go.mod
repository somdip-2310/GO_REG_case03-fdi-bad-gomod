module guiclish

go 1.22.3

replace github.com/envsh/fedind/backend => ../backend

replace github.com/envsh/fedind/fedcom => ../fedcom

replace github.com/envsh/fedind/envcfg => ../envcfg

replace github.com/envsh/fedind/statics => ../statics

replace github.com/envsh/fedind/nostrht => ../nostrht

require (
	github.com/PuerkitoBio/goquery v1.9.2
	github.com/alixaxel/pagerank v0.0.0-20200105181019-900657b89dcb
	github.com/bits-and-blooms/bloom/v3 v3.7.0
	github.com/envsh/fedind/nostrht v0.0.0
	github.com/mattn/go-sqlite3 v1.14.22
	mvdan.cc/xurls/v2 v2.5.0
)

replace github.com/kitech/gopp => ../../goplusplus

// replace github.com/kitech/gopp/sqlu => ../../goplusplus/sqlu

// replace github.com/kitech/gopp/cgopp => ../../goplusplus/cgopp

// require github.com/envsh/fedind/guiclish/dao/model v0.0.0

// replace github.com/envsh/fedind/guiclish/dao/model => ./dao/model

// require github.com/envsh/fedind/guiclish/dao/query v0.0.0

// replace github.com/envsh/fedind/guiclish/dao/query => ./dao/query

require (
	github.com/bitly/go-simplejson v0.5.1
	github.com/envsh/fedind/fedcom v0.0.0
	github.com/h2non/filetype v1.1.3
	github.com/kitech/gopp v0.0.0
	// github.com/kitech/gopp/sqlu v0.0.0
	//	github.com/kitech/gopp/cgopp v0.0.0
	github.com/microcosm-cc/bluemonday v1.0.27
	maunium.net/go/mautrix v0.18.1
)

require (
	github.com/andybalholm/cascadia v1.3.2 // indirect
	github.com/aymerick/douceur v0.2.0 // indirect
	github.com/bits-and-blooms/bitset v1.10.0 // indirect
	github.com/gorilla/css v1.0.1 // indirect
	github.com/kr/pretty v0.3.0 // indirect
	github.com/rogpeppe/go-internal v1.12.0 // indirect
	golang.org/x/arch v0.0.0-20190927153633-4e8777c89be4 // indirect
	gopkg.in/check.v1 v1.0.0-20201130134442-10cb98267c6c // indirect
)

require (
	github.com/Workiva/go-datastructures v1.1.5 // indirect
	github.com/abadojack/whatlanggo v1.0.1
	github.com/brahma-adshonor/gohook v1.1.9
	github.com/btcsuite/btcd/btcec/v2 v2.3.3 // indirect
	github.com/btcsuite/btcd/btcutil v1.1.3 // indirect
	github.com/btcsuite/btcd/chaincfg/chainhash v1.1.0 // indirect
	github.com/cheekybits/genny v1.0.0 // indirect
	github.com/decred/dcrd/crypto/blake256 v1.0.1 // indirect
	github.com/decred/dcrd/dcrec/secp256k1/v4 v4.3.0 // indirect
	github.com/dolthub/maphash v0.1.0 // indirect
	github.com/ebitengine/purego v0.8.1
	github.com/emirpasic/gods v1.18.1 // indirect
	github.com/envsh/fedind/envcfg v0.0.0 // indirect
	github.com/gobwas/httphead v0.1.0 // indirect
	github.com/gobwas/pool v0.2.1 // indirect
	github.com/gobwas/ws v1.4.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/huandu/xstrings v1.5.0 // indirect
	github.com/jackc/puddle/v2 v2.2.1 // indirect
	github.com/josharian/intern v1.0.0 // indirect
	github.com/juju/ratelimit v1.0.2 // indirect
	github.com/lytics/base62 v0.0.0-20180808010106-0ee4de5a5d6d // indirect
	github.com/mailru/easyjson v0.7.7 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/miekg/dns v1.1.61 // indirect
	github.com/nbd-wtf/go-nostr v0.34.10
	github.com/orcaman/concurrent-map/v2 v2.0.1
	github.com/pkg/errors v0.9.1 // indirect
	github.com/puzpuzpuz/xsync/v3 v3.3.0 // indirect
	github.com/rs/zerolog v1.33.0 // indirect
	github.com/sashabaranov/go-openai v1.23.0 // indirect
	github.com/tidwall/gjson v1.17.1 // indirect
	github.com/tidwall/match v1.1.1 // indirect
	github.com/tidwall/pretty v1.2.1 // indirect
	github.com/tidwall/sjson v1.2.5 // indirect
	go.mau.fi/util v0.5.0 // indirect
	golang.org/x/crypto v0.24.0 // indirect
	golang.org/x/exp v0.0.0-20240613232115-7f521ea00fb8 // indirect
	golang.org/x/mod v0.18.0 // indirect
	golang.org/x/net v0.26.0
	golang.org/x/sync v0.7.0 // indirect
	golang.org/x/sys v0.22.0 // indirect
	golang.org/x/tools v0.22.0 // indirect
)
