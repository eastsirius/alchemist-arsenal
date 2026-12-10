#!/usr/bin/env bash
# 在 WSL 中同步源码到构建目录并执行构建，随后把产物回写到源码目录。
set -euo pipefail

SRC="${SRC:-/mnt/d/workspace/workspace-fnos/alchemist-arsenal}"
WORK="${WORK:-/data/fnos/build/alchemist-arsenal}"

mkdir -p "$WORK"
rsync -a \
    --exclude='.git' \
    --exclude='web/node_modules' \
    --exclude='web/dist' \
    "$SRC/" "$WORK/"

cd "$WORK"
./scripts/build.sh

# 回写生成的前端产物（源码目录中已被 .gitignore 忽略）与二进制
rsync -a "$WORK/internal/webui/dist/" "$SRC/internal/webui/dist/"
mkdir -p "$SRC/bin"
cp "$WORK/bin/arsenal" "$SRC/bin/arsenal"
