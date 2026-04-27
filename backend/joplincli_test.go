package backend

import (
	"testing"
)

func TestJoplinnewid(t *testing.T) {
	id := joplinnewid()

	if len(id) != 32 {
		t.Error("id must 32 bytes, now", len(id), id)
	}

}

func TestJoplinparse(t *testing.T) {
	var cc = `ccconsdafewf
liwaeofjaefccccc

id: xxx
parent_id: yyyyy
ctime: jaseoifaef asefef
mtime: osaf skjaifea
size: 12
type_: 56`

	JoplinRawNoteParse(cc)
}
