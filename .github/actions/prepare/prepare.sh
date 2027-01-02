#!/usr/bin/env bash
# 検査に使うフォントとブラウザを準備する。保存したフォント（~/fonts）があれば、配信元に接続せずに使う。
# 配信元の応答が止まることがあるので、2分で中止して、やり直す。3回目は時間を制限しない。
set -euo pipefail
saved=~/fonts
pip install -q -r tests/requirements.txt
cd web/page && npm ci --no-audit --no-fund
download() {
  "$@" sudo apt-get update -qq && "$@" sudo apt-get install -y -qq fonts-noto-cjk && "$@" npx playwright install --with-deps chromium
}
if compgen -G "$saved/*.deb" >/dev/null && sudo dpkg -i "$saved"/*.deb >/dev/null; then
  echo '保存したフォントを使用'
  npx playwright install chromium
else
  echo 'フォントをダウンロード'
  sudo rm -f /var/cache/apt/archives/*.deb
  download timeout 120 || download timeout 120 || download env
  # 実行環境に最初から入っていれば、ダウンロードした物はない。
  mkdir -p "$saved" && if compgen -G '/var/cache/apt/archives/*.deb' >/dev/null; then cp /var/cache/apt/archives/*.deb "$saved"; fi
fi
