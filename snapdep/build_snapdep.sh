set -x

go version
pwd
ls -lh
cd onrender
# go mod tidy
# go mod download

git clone https://github.com/envsh/vcpkgbin.git
git clone --depth 1 -b deplib-static https://github.com/envsh/go-toxcore-c.git
cp -a vcpkgbin/arm64-linux277/* go-toxcore-c/


echo "replace github.com/TokTok/go-toxcore-c ./go-toxcore-c" >> go.mod

go build -o ../main123

go build -o ./main123
