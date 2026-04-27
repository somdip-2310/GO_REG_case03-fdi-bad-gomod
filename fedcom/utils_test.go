package fedcom

import "testing"

func TestDf2unix(t *testing.T) {
	v := "content://com.android.externalstorage.documents/document/primary%3APictures%2FScreenshots%2Fsomefile.png"
	if !IsdroidFile(v) {
		t.Error("indeed")
	}
	v2 := "/sdcard/Pictures/Screenshots/somefile.png"
	if vt := DroidFile2Unix(v); vt != v2 {
		t.Error("want", v2, "but", vt)
	}
}
