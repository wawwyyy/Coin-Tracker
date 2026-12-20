#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
unset COIN_DEMO_PASSWORD COIN_TEST_TIMER COIN_TEST_CHAT BOT_TEST_REPORT TELEGRAM_TOKEN
for f in public/scripts/*.js public/vendor/*.js; do node --check "$f"; done
bash -n start.sh
bash -n check-telegram.command
go build -o /dev/null ./backend
go vet ./...
go test -count=1 -v ./...
node tests/profile.cjs
python3 tests/check.py
