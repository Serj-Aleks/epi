```
# epi/script/infra/epi.sh
# запуск сервера: sh infra/epi.sh [-addr адрес] — из любой папки; сборка в .bin/script и запуск из папки script;
# сервер вышел с кодом 3 (epic записал новый код из темы) — сборка и запуск заново, иначе — конец
cd "$(dirname "$0")/.." || exit 1
while :; do
	go build -o .bin/script ./infra || exit 1
	EPI_RUN=1 ./.bin/script "$@"
	[ $? -eq 3 ] || exit
done
```