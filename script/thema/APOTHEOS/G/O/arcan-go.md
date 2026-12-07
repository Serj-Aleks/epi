```
// epi/script/arca/arcan.go
// arca: хранилище данных — темы, lexic, sdict, state.epi, pendens.uic; всё чтение, запись и обход данных — здесь (сервер infra и препозиции файлов scrin);
// ключ — путь; сейчас — файловая система, своё хранилище («ящики») подставляется сюда, не трогая остального кода
package arca
import ("io"; "io/fs"; "os"; "path/filepath"; "strings")
```
{{Read}}
{{Write}}
{{WriteLines}}
{{AppendFile}}
{{Exists}}
{{Info}}
{{CopyFile}}
{{Move}}
{{Remove}}
{{RemoveAll}}
{{MkDir}}
{{Catalog}}
{{Walk}}
{{Lock}}
{{ThemeIndex}}
