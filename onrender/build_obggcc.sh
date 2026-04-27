set -x

source /opt/obggcc4.8/build/autotools/x86_64-unknown-linux-gnu2.17.sh

CGO_ENABLED=1 GOWORK=off go build  -v

# obggcc x86_64-4.8 + glibc2.17
# result is very static toxcore/sodium/opus/vpx and glibc2.17
