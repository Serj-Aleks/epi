```
// epi/script/infra/versi.go
package main
import ("crypto/sha256"; "encoding/hex"; "fmt"; "log"; "path/filepath"; "sort"; "strings"; "time"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// история версий концепта: версия — копия файлов концепта (.uic, спутники, img) в prtcl/historia/<Gid>/<номер>/ и versio.epi (имя на тот момент, сеанс, время, отпечаток, отметка);
// при закрытии сеанса (■, новый сеанс) — версия каждого изменившегося концепта темы; vers — отметка автора, retr — список версий
```
{{VersDir}}
{{VersHash}}
{{VersList}}
{{GidHist}}
{{VersSnap}}
{{VersAll}}
{{Versz}}
{{Retrz}}
