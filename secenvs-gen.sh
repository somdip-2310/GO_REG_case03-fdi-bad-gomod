#!/bin/sh

# require config service platform
# export secenvs_gistpath=ghuser/gistid
# export secenvs_agekey=

set -x

# secret gist + age encrypt

# check age command
AGECMD=$(which age)
if [ ! -f "$AGECMD" ]; then
    echo "[WARN] age command not found"
fi

if [ x"$1" == x"dec" ]; then
    gisthost=https://gist.github.com

    # url 每个版本都会变啊
    # 自动获取最新版本的
    # env gistpath format: ghuser/32Bhash
    gistuser=$(echo $secenvs_gistpath|awk -F/ '{print $1}')
    gistid=$(echo $secenvs_gistpath|awk -F/ '{print $2}')

    url=$gisthost/$gistuser/$gistid
    curl $url | grep "/$gistid/raw/" > tmp.htm
    wc tmp.htm
    rawpath=$(cat tmp.htm|awk -F\" '{print $2}')
    rm tmp.htm

    url=$gisthost/$rawpath
    curl -L $url > secenvs.cfg.b64
    ls -lh secenvs.cfg.b64
    wc secenvs.cfg.b64
    head -n 1 secenvs.cfg.b64
    tail -n 1 secenvs.cfg.b64

    if [ ! -f "$AGECMD" ]; then
        curl -L https://github.com/FiloSottile/age/releases/download/v1.2.1/age-v1.2.1-linux-amd64.tar.gz > age.tar.gz
        tar xvf age.tar.gz age/age
        rm -f age.tar.gz
        AGECMD=$PWD/age/age
    fi
    $AGECMD -h 2>&1 | head -n 3

    # 从env获取age密钥
    echo $secenvs_agekey > agekey.txt
    ls -lh agekey.txt
    cat agekey.txt|grep "AGE-SECRET-KEY-"|wc

    # decrypt
    if [ -f secenvs.cfg ]; then
        mv secenvs.cfg{,.bak}
    fi
    base64 -d secenvs.cfg.b64 | age -d -i ./agekey.txt -o secenvs.cfg
    # mv somewhere

    if [ -f secenvs.cfg.bak ]; then
        diff secenvs.cfg{,.bak}
    fi

    #clean some
    rm -f secenvs.cfg.b64
else
    # 加密 secenvs.cfg 转换为 base64 文本，并拷贝到剪切板
    # 更新到 gist 上
    pubkey=$(grep "# public key:" ~/.ssh/chezmoi-age-key.txt|awk '{print $4}')
    srcsize=$(stat --printf="%s" ./secenvs.cfg)
    age -r "$pubkey" ./secenvs.cfg |base64|xsel -b
    echo "About 1K string in clipboard now"
fi
