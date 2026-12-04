// epi/script/infra/epics_test.go
package main
import ("path/filepath"; "sort"; "strings"; "testing")
// TestEpic: тема APOTHEOS в репозитории (thema/APOTHEOS) — источник кода: собранное из неё совпадает с файлами script побайтно, ссылки [[ ]] под кодом Go — по вызовам
func TestEpic(t *testing.T) {
idx := themeIndex(filepath.Join("..", "thema", "APOTHEOS"))
if len(idx) == 0 {t.Fatal("нет темы thema/APOTHEOS")}
out, files, segs := epicCheck(idx, "..")
out = append(out, (&Medium{}).epicLinked(idx, segs, epicLinks(files, segs), false)...)
sort.Strings(out)
if len(out) > 0 {t.Error("\n" + strings.Join(out, "\n"))} }
