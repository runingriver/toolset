#!/bin/sh

case "$(uname -m)" in
    arm64)
        binary="./bin/alfred-super-tools-arm64"
        ;;
    x86_64)
        binary="./bin/alfred-super-tools-amd64"
        ;;
    *)
        printf '%s\n' '{"items":[{"title":"❌ 不支持当前 CPU 架构","subtitle":"仅支持 macOS arm64 和 amd64","valid":false}]}'
        exit 0
        ;;
esac

exec "$binary" "$@"
