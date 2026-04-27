package backend

import (
	"fmt"

	"github.com/envsh/fedind/fedcom"
	"github.com/kitech/gopp"
	// "github.com/pemistahl/lingua-go"
)

func FediMsgCheckDbexist2(hki *fedcom.FediRecord) (bool, error) {
	return FediMsgCheckDbexist(hki.Feditype, hki.Srcid, hki.Channel)
}
func FediMsgCheckDbexist(feditype string, srcid string, channel string) (bool, error) {
	var sql = fmt.Sprintf("select id,feditype,title,md5val from messages where %sid=:srcid limit 3", feditype)

	// var srcid = gopp.IfElseStr(hki.Deleting, hki.delsrcid, hki.Srcid)
	resp, err := Htdbrunfull("prepare", sql,
		map[string]any{":srcid": srcid},
		map[string]int{":srcid": fedcom.PDOPRM_STR}, nil)
	gopp.ErrPrint(err, sql, resp)
	if err != nil {
		return false, err
	} else {
		gopp.Debugp(len(resp.MustArray()), srcid, channel, feditype)
		return len(resp.MustArray()) > 0, nil
	}
}

// Output: English/Chinese/...
// func DetectLangof(content string) string {
// 	languages := []lingua.Language{
// 		lingua.English,
// 		lingua.French,
// 		lingua.German,
// 		lingua.Spanish,
// 		lingua.Italian,
// 		lingua.Russian,
// 		lingua.Chinese,
// 		lingua.Japanese,
// 		lingua.Korean,
// 		lingua.Arabic,
// 	}

// 	detector := lingua.NewLanguageDetectorBuilder().
// 		FromLanguages(languages...).
// 		Build()

// 	language, exists := detector.DetectLanguageOf(content)
// 	// language, exists := detector.DetectLanguageOf("languages are awesome")
// 	gopp.FalsePrint(exists, "cannot detect langof", gopp.SubStr(content, 36))
// 	if exists {
// 		return language.String()
// 	}

// 	return ""
// }
