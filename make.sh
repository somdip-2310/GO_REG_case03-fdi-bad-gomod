#!/bin/sh

# Usage: exe [upgopp]
UPGOPP=$(expr x"$1" == x"upgopp")
set -x

GO=go
GO=/opu/go1.25.1/bin/go

dirs="nostrht fedcom backend api netlify/funcs/api $PWD"
if [ $UPGOPP -eq 1 ]; then
    for d in $dirs; do
        od=$(pwd)
        cd $d
        $GO mod edit -droprequire=github.com/kitech/gopp
        grep "/gopp v0" go.mod
        cd $od
    done
fi

for d in $dirs; do
    #echo "working in $d ..."
    od=$(pwd)
    cd $d
    if [ $UPGOPP -eq 1 ]; then
        $GO get github.com/kitech/gopp
    fi
    $GO mod tidy
    $GO build -v
    cd $od
done

