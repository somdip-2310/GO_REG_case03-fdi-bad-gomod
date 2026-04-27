# cp main main.shtox && upx main.shtox

# upx for manual upload test vps

cp main tbtunsrv

mv tbtunsrv.zst tbtunsrv.zst.bak || true
zstd -v tbtunsrv

# mv tbtunsrv.bz2 tbtunsrv.bz2.bak || true
# too slow
# bzip2 -v tbtunsrv

rm -f tbtunsrv
