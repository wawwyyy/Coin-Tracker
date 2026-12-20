#!/bin/bash
set -eu
cd "$(dirname "$0")"
export SERVER_PORT="${SERVER_PORT:-25539}"
export COIN_URL="${COIN_URL:-http://127.0.0.1:$SERVER_PORT}"
export MYSQL_DSN="${MYSQL_DSN:-root@unix($HOME/local/mysql.sock)/cointracker?parseTime=true&loc=Local}"
exec go run ./backend
