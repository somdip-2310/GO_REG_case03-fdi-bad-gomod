
subcmd=$1
echo "Build for $subcmd..."

fyne bundle -o bundle_dbstruct_gen.go  dbstruct.sql
#gentool -db sqlite  -dsn "fedyui.db3" -modelPkgName github.com/envsh/fedind/guiapp/model
# gentool -db sqlite  -dsn "fedyui.db3"

go mod tidy

if [ x"$subcmd" = x"apk" ]; then
    mv fedyui fedyui.bak # fyne package will delete fedyui binary
    fyne package --target android/arm64 -appID com.example.fedyui -icon mobileIcon.png
    ls -lh fedyui.apk
else
    # go build -v -x
    go build -v
    ls -lh fedyui
fi



# see https://docs.fyne.io/started/mobile.html
# go install fyne.io/fyne/v2/cmd/fyne
# 这个命令包含了armv8,armv7,x86,x64，怎么分开打包呢？
# fyne package -os android -appID com.example.myapp -icon mobileIcon.png
# fyne package -os ios -appID com.example.myapp -icon mobileIcon.png

# 这样就只打包arm64的了,只有 35M fedyui.apk
# fyne package --target android/arm64 -appID com.example.fedyui -icon mobileIcon.png
# release 打包，只有 30M  fedyui.apk
# fyne package --release --target android/arm64 -appID com.example.fedyui -icon mobileIcon.png

# fyne bundle Arial\ Unicode.ttf  > bundle_myfont_gen.go
# fyne bundle -append mplus-1c-bold.ttf >> bundle.go
#