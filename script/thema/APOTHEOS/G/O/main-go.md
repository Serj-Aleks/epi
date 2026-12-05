```
// epi/script/infra/main.go
package main
import ("encoding/json"; "flag"; "fmt"; "log"; "net"; "net/http"; "os"; "os/exec"; "path/filepath"; "runtime"; "strings"; "time"; "epi/script/disp"; "epi/script/format")
// сервер панели — интерфейс среды: строка предикаций в браузере, ответ диспетчера — следующей строкой диалога
// данные в папке script: sdict — системный словарь: системные фреймы и описания интерпретаторов (с кодом, апдейт заменяет), lexic — лексикон, thema — темы автора (концепты и протокол prtcl)
// запуск из папки script: go run ./infra [-addr localhost:5832]
```
{{Open}}
{{Serve}}
{{Main}}
{{Supervise}}
{{NoCache}}
