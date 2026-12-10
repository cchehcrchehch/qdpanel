#!/bin/sh
# 构建发布包：release/qdpanel-server + release/webdist + release/qdcop.sh
set -eu

ROOT=$(cd "$(dirname "$0")" && pwd)
OUT="$ROOT/release"

command -v go >/dev/null 2>&1 || { echo "缺少 Go（>=1.22）"; exit 1; }
command -v npm >/dev/null 2>&1 || { echo "缺少 Node（>=18）"; exit 1; }

echo "[1/3] 构建前端"
cd "$ROOT/web"
if [ ! -d node_modules ]; then
    npm install --no-audit --no-fund
fi
npm run build

echo "[2/3] 构建后端"
cd "$ROOT/server"
rm -rf "$OUT"
mkdir -p "$OUT/webdist"
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$OUT/qdpanel-server" .
cp -R "$ROOT/web/dist/." "$OUT/webdist/"

echo "[3/3] 打包"
cp "$ROOT/scripts/qdcop.sh" "$OUT/"
cd "$OUT"
tar -czf "$ROOT/qdpanel-full.tar.gz" .
mkdir -p "$ROOT/dist"
cp "$ROOT/qdpanel-full.tar.gz" "$ROOT/dist/"
(cd "$ROOT/dist" && sha256sum qdpanel-full.tar.gz > SHA256SUMS)
cat "$ROOT/dist/SHA256SUMS"
ls -lh "$OUT/qdpanel-server" "$ROOT/qdpanel-full.tar.gz" "$ROOT/dist/qdpanel-full.tar.gz"
echo "完成：将 qdpanel-full.tar.gz 上传到服务器，解压后执行 sh qdcop.sh install"
