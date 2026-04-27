#!/bin/sh

# /opt/build/repo
# uid=2500(buildbot) gid=2500(buildbot) groups=2500(buildbot),0(root)
pwd && id
# go version go1.25.1 linux/amd64
go version

# sudo not found
# sudo apt-get install -y golang-1.22

GO=/usr/lib/go-1.22/bin/go
GO=go
$GO build -ldflags=-checklinkname=0

set -x

cd netlify/funcs/api
$GO build -ldflags=-checklinkname=0
cd -

sh $PWD/secenvs-gen.sh dec

