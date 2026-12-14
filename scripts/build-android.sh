#!/usr/bin/env bash
# 构建 Android APP。默认产出 debug APK；提供签名环境变量后产出 release APK。
#
# 可选签名环境变量：
#   ANDROID_KEYSTORE_PATH
#   ANDROID_KEYSTORE_PASSWORD
#   ANDROID_KEY_ALIAS
#   ANDROID_KEY_PASSWORD
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=env.sh
source "$SCRIPT_DIR/env.sh"

ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
VERSION="$(tr -d '[:space:]' < "$ROOT/VERSION")"
BASE_VERSION="${VERSION%%-*}"
REVISION="0"
if [ "$VERSION" != "$BASE_VERSION" ]; then
    REVISION="${VERSION#*-}"
fi
case "$REVISION" in
    '' | *[!0-9]*)
        echo "版本末位编号无效: $VERSION" >&2
        exit 1
        ;;
esac
if [ "$((10#$REVISION))" -gt 99 ]; then
    echo "版本末位编号不能超过 99: $VERSION" >&2
    exit 1
fi
IFS=. read -r MAJOR MINOR PATCH <<< "$BASE_VERSION"
VERSION_CODE=$((10#$MAJOR * 1000000 + 10#$MINOR * 10000 + 10#$PATCH * 100 + 10#$REVISION))

if [ -z "${JAVA_HOME:-}" ] && [ -d "/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home" ]; then
    export JAVA_HOME="/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home"
fi
if [ -n "${JAVA_HOME:-}" ] && [ -x "$JAVA_HOME/bin/java" ]; then
    export PATH="$JAVA_HOME/bin:$PATH"
fi

if ! command -v java >/dev/null 2>&1; then
    echo "未找到 Java。请先安装 JDK 21：" >&2
    echo "  macOS: brew install openjdk@21" >&2
    echo "  Linux/WSL: 安装 JDK 21 并设置 JAVA_HOME" >&2
    exit 1
fi

if [ -z "${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}" ] && [ -d "$HOME/Library/Android/sdk" ]; then
    export ANDROID_HOME="$HOME/Library/Android/sdk"
fi
if [ -z "${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}" ] && [ -d "$HOME/Android/Sdk" ]; then
    export ANDROID_HOME="$HOME/Android/Sdk"
fi

if [ -z "${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}" ]; then
    echo "未设置 ANDROID_HOME 或 ANDROID_SDK_ROOT。请安装 Android SDK：" >&2
    echo "  macOS: brew install --cask android-commandlinetools" >&2
    echo "  Linux/WSL: 安装 Android command-line tools 并设置 ANDROID_HOME" >&2
    exit 1
fi

cd "$ROOT/web"
if [ -f package-lock.json ]; then
    npm ci --no-audit --no-fund
else
    npm install --no-audit --no-fund
fi
npm run build:app
npx cap sync android

cd "$ROOT/web/android"
if [ -n "${ANDROID_KEYSTORE_PATH:-}" ]; then
    BUILD_TYPE="Release"
    TASK="assembleRelease"
    APK_PATH="app/build/outputs/apk/release/app-release.apk"
    SUFFIX=""
else
    BUILD_TYPE="Debug"
    TASK="assembleDebug"
    APK_PATH="app/build/outputs/apk/debug/app-debug.apk"
    SUFFIX="-debug"
fi

./gradlew "$TASK" \
    -ParsenalVersionName="$VERSION" \
    -ParsenalVersionCode="$VERSION_CODE"

mkdir -p "$ROOT/dist"
TARGET="$ROOT/dist/alchemist-arsenal-${VERSION}${SUFFIX}.apk"
cp "$APK_PATH" "$TARGET"

echo "APK ($BUILD_TYPE): $TARGET"
echo "版本: $VERSION ($VERSION_CODE)"
