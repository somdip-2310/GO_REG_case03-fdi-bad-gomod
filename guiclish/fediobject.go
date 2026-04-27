package guiclish

import (
	"log"

	cmap "github.com/orcaman/concurrent-map/v2"
)

type FediObject interface {
	Login()
	Logout()

	FetchMessages()
	FetchRoomInfo()
	FetchUserInfo()
}

var _ FediObject = (*FediObjbase)(nil)

// 其他可以继承这个，先能编译
type FediObjbase struct {
}

func (me *FediObjbase) Login() {
	log.Println("notimpl")
}
func (me *FediObjbase) Logout() {
	log.Println("notimpl")
}
func (me *FediObjbase) FetchMessages() {
	log.Println("notimpl")
}
func (me *FediObjbase) FetchRoomInfo() {
	log.Println("notimpl")
}
func (me *FediObjbase) FetchUserInfo() {
	log.Println("notimpl")
}

// ///
type FediFactory struct {
	fedimkfns cmap.ConcurrentMap[string, func()]     // fdtype =>
	fediobjs  cmap.ConcurrentMap[string, FediObject] // fdtype =>
}

func newFediFactory() *FediFactory {
	me := &FediFactory{}
	me.fedimkfns = cmap.New[func()]()
	me.fediobjs = cmap.New[FediObject]()
	return me
}

var fedifct = newFediFactory()

func FediRegist(fdtype string, mkfn func()) {
	fedifct.fedimkfns.Set(fdtype, mkfn)
}
