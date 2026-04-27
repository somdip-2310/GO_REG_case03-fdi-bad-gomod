package statics

import (
	"embed"
	// _ "embed"
)

//go:embed * dir1/*
var Files embed.FS

func MustStr(filename string) string {
	bdata, err := Files.ReadFile(filename)
	_ = err
	return string(bdata)
}
func Must(filename string) []byte {
	bdata, err := Files.ReadFile(filename)
	_ = err
	return bdata

}
