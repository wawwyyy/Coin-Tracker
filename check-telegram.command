#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
umask 077
export PATH="$HOME/local/go/bin:$HOME/local/mysql-26.10.0.1-macos15-arm64/bin:$PATH"
echo 'Используйте только своего тестового бота. Остановите его другие копии. Для завершения нажмите Ctrl+C.'
if [ -z "${COIN_WORKER_URL:-}" ]; then
 read -rp 'HTTPS-адрес внешнего сервиса прогнозов: ' COIN_WORKER_URL
 export COIN_WORKER_URL
fi
go version
sock="${COIN_MYSQL_SOCKET:-$HOME/local/mysql.sock}"
mysql=(mysql --no-defaults --socket="$sock" -u root)
"${mysql[@]}" -e 'SELECT 1' || { echo 'Проверьте запуск MySQL и доступ root по локальному сокету.'; exit 1; }
db="ct_demo_$(date +%Y%m%d%H%M%S)_$$"
export MYSQL_DSN="root@unix($sock)/$db?parseTime=true&loc=Local"
export COIN_DATA_KEY="$(openssl rand -hex 32)" SESSION_KEY="$(openssl rand -hex 32)"
export COIN_TEST_TIMER=1 SERVER_PORT=18080 COIN_URL=http://127.0.0.1:18080
unset COIN_TEST_DSN
go build -o ./cointracker-local ./backend
"${mysql[@]}" -e "CREATE DATABASE $db CHARACTER SET utf8mb4"
echo "Создана отдельная учебная база $db. Она останется после проверки."
"${mysql[@]}" "$db" < database/schema.sql
"${mysql[@]}" "$db" < tests/history.sql
[ -n "${COIN_DEMO_PASSWORD:-}" ] || read -rsp 'Задайте временный пароль для Student: ' COIN_DEMO_PASSWORD; echo
test -n "$COIN_DEMO_PASSWORD"
export COIN_DEMO_PASSWORD
go test -vet=off -count=1 -run '^TestLocalDemo$' ./backend
unset COIN_DEMO_PASSWORD
"${mysql[@]}" "$db" -e "UPDATE users SET coins_list=JSON_ARRAY('BTCUSDT')"
[ -n "${TELEGRAM_TOKEN:-}" ] || read -rsp 'Токен своего бота (ввод скрыт): ' TELEGRAM_TOKEN; echo
test -n "$TELEGRAM_TOKEN"
[ -n "${COIN_TEST_CHAT:-}" ] || read -rsp 'Ваш Telegram ID из /getmyid: ' COIN_TEST_CHAT
echo
export TELEGRAM_TOKEN COIN_TEST_CHAT
echo "Откройте $COIN_URL, войдите как Student. В профиле запросите и введите код из личного чата. Дождитесь сообщения BTCUSDT и нажмите Ctrl+C."
echo 'Программа использует архивные котировки для демонстрации. Публиковать пароль и токен нельзя.'
if [ "${COIN_OPEN_BROWSER:-1}" = 1 ]; then (sleep 3; open "$COIN_URL") & fi
./cointracker-local 2>&1 | tee "timer-$db.log"
