package backend

import "github.com/nbd-wtf/go-nostr"

// 对 nostr 库的扩展，处理tags这种泛化
// 像 misskey 库那样，IDS，

////////

type NSTags nostr.Tags
type NSTag nostr.Tag

var nsTagP = []string{"p"}
var nsTagE = []string{"e"}
var nsTagD = []string{"d"}

func (me NSTags) Ps() (arr []string) {
	for _, t := range me {
		if t.Key() == nsTagP[0] {
			arr = append(arr, t.Value())
		}
	}
	return
}
func (me NSTags) FirstP() string {
	ume := nostr.Tags(me)
	t := ume.GetFirst(nsTagP)
	return t.Value()
}

func (me NSTags) Es() (arr []string) {
	for _, t := range me {
		if t.Key() == nsTagE[0] {
			arr = append(arr, t.Value())
		}
	}
	return nil
}
func (me NSTags) FirstE() string {
	ume := nostr.Tags(me)
	t := ume.GetFirst(nsTagE)
	return t.Value()
}

func (me NSTags) Ds() (arr []string) {
	for _, t := range me {
		if t.Key() == nsTagD[0] {
			arr = append(arr, t.Value())
		}
	}
	return nil
}
func (me NSTags) FirstD() string {
	ume := nostr.Tags(me)
	t := ume.GetFirst(nsTagD)
	return t.Value()
}
