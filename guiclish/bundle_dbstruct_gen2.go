package guiclish

import _ "embed"

//go:embed dbstruct.sql
var Dbstruct_sql []byte

var resourceDbstructSql = resource{StaticContent: Dbstruct_sql}

type resource struct {
	StaticContent []byte
}
