#!/bin/bash
# macOS用ビルド: フロントエンド(replive-web) + 本体 + Webランチャーを両方ビルドする
# 使い方: ./build_mac.sh            … この Mac のアーキテクチャ向け
#         TARGETS="darwin/arm64 darwin/amd64" ./build_mac.sh … 両アーキテクチャ向け
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "${ROOT_DIR}"

mkdir -p /tmp/gocache /tmp/gotmp
export GOCACHE="${GOCACHE:-/tmp/gocache}"
export GOTMPDIR="${GOTMPDIR:-/tmp/gotmp}"
export CGO_ENABLED="${CGO_ENABLED:-0}"

DIST_DIR="${DIST_DIR:-${ROOT_DIR}/dist}"
mkdir -p "${DIST_DIR}"

GO_BIN="${GO_BIN:-}"
if [ -z "${GO_BIN}" ]; then
    if command -v go >/dev/null 2>&1; then
        GO_BIN="$(command -v go)"
    elif [ -x /opt/homebrew/bin/go ]; then
        GO_BIN="/opt/homebrew/bin/go"
    elif [ -x /usr/local/go/bin/go ]; then
        GO_BIN="/usr/local/go/bin/go"
    else
        echo "Go が見つかりません。https://go.dev/dl/ から入れるか、brew install go を実行してください" >&2
        exit 1
    fi
fi

HOST_GOOS="$("${GO_BIN}" env GOOS)"
HOST_GOARCH="$("${GO_BIN}" env GOARCH)"

if [ "${HOST_GOOS}" != "darwin" ]; then
    echo "build_mac.sh は macOS 上で実行してください。現在の環境: ${HOST_GOOS}/${HOST_GOARCH}" >&2
    exit 1
fi

TARGETS="${TARGETS:-darwin/${HOST_GOARCH}}"

echo "使用する Go: ${GO_BIN}"
"${GO_BIN}" version
echo "ビルド対象: ${TARGETS}"

# --- フロントエンド ---
if [ "${SKIP_WEB:-}" != "1" ]; then
    cd "${ROOT_DIR}/replive-web"
    if command -v bun >/dev/null 2>&1; then
        PM="bun"
    elif command -v npm >/dev/null 2>&1; then
        PM="npm"
    else
        echo "bun か npm が必要です。どちらかを入れてください（例: brew install bun）" >&2
        exit 1
    fi
    if [ ! -d node_modules ]; then
        echo "フロントエンドの依存関係をインストールします (${PM})..."
        if [ "${PM}" = "bun" ]; then bun install; else npm install --package-lock=false; fi
    fi
    echo "フロントエンドをビルドします..."
    ${PM} run build
    cd "${ROOT_DIR}"
fi

"${GO_BIN}" test ./... -run TestDoesNotExist

for TARGET in ${TARGETS}; do
    GOOS_PART="${TARGET%/*}"
    GOARCH_PART="${TARGET#*/}"
    echo "ビルド中: ${TARGET}"
    GOOS="${GOOS_PART}" GOARCH="${GOARCH_PART}" CGO_ENABLED=0 "${GO_BIN}" build -o "${DIST_DIR}/replive_${GOOS_PART}_${GOARCH_PART}" .
    GOOS="${GOOS_PART}" GOARCH="${GOARCH_PART}" CGO_ENABLED=0 "${GO_BIN}" build -o "${DIST_DIR}/replive_web_${GOOS_PART}_${GOARCH_PART}" ./replive-web
    if [ "${GOOS_PART}" = "${HOST_GOOS}" ] && [ "${GOARCH_PART}" = "${HOST_GOARCH}" ]; then
        cp "${DIST_DIR}/replive_${GOOS_PART}_${GOARCH_PART}" "${ROOT_DIR}/replive"
        cp "${DIST_DIR}/replive_web_${GOOS_PART}_${GOARCH_PART}" "${ROOT_DIR}/replive_web"
        chmod +x "${ROOT_DIR}/replive" "${ROOT_DIR}/replive_web"
    fi
done

echo "ビルド完了:"
ls -1 "${DIST_DIR}"
