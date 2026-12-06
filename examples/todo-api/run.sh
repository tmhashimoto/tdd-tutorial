#!/usr/bin/env bash
# 使い方: ./run.sh step01
# 指定したステップの単体テスト（go test）と E2E テスト（hurl）を両方実行する。
# どちらかが失敗しても、もう一方も実行して結果を表示する。
set -euo pipefail

step="${1:?ステップ名を指定してください（例: ./run.sh step01）}"
cd "$(dirname "$0")"

status=0

echo "=== 単体テスト: go test ./$step"
if compgen -G "$step/*_test.go" >/dev/null; then
  if ! go test -v "./$step"; then
    status=1
  fi
else
  echo "（このステップに単体テストはありません）"
fi
echo

echo "=== E2E テスト: hurl $step/*.hurl"
port="${PORT:-8080}"
workdir="$(mktemp -d)"
go build -o "$workdir/server" "./$step"

ADDR="127.0.0.1:$port" "$workdir/server" &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; rm -rf "$workdir"' EXIT

for _ in $(seq 50); do
  if (exec 3<>"/dev/tcp/127.0.0.1/$port") 2>/dev/null; then
    break
  fi
  sleep 0.1
done

# ポートが使用中だと、サーバーは起動に失敗して終了する。
# その場合は別のプロセスに対してテストが流れてしまうので、ここで止める。
sleep 0.3
if ! kill -0 "$pid" 2>/dev/null; then
  echo "error: サーバーが起動しませんでした。ポート $port が使用中かもしれません。" >&2
  echo "       PORT=18080 のように別のポートを指定して、もう一度実行してください。" >&2
  exit 1
fi

if ! hurl --test --variable "base_url=http://127.0.0.1:$port" "$step"/*.hurl; then
  status=1
fi

exit "$status"
