// epi/script/proba/epics_test.go
package proba
import ("path/filepath"; "sort"; "strings"; "testing"; "epi/script/arca"; "epi/script/epic")
// TestEpic: тема APOTHEOS в репозитории (thema/APOTHEOS) — источник кода: собранное из неё совпадает с файлами script побайтно, ссылки [[ ]] под кодом Go и js — по вызовам
func TestEpic(t *testing.T) {
idx := arca.ThemeIndex(filepath.Join("..", "thema", "APOTHEOS"))
if len(idx) == 0 {t.Fatal("нет темы thema/APOTHEOS")}
r := epic.EpicCheck(idx, "..")
out := r.Out
for _, l := range epic.EpicLinked(idx, r.Segs, epic.EpicAllLinks(r.Files, r.Segs)) {out = append(out, l.Name+": связи "+l.Diff)}
sort.Strings(out)
if len(out) > 0 {t.Error("\n" + strings.Join(out, "\n"))} }
