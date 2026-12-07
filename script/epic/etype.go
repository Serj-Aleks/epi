// epi/script/epic/etype.go
package epic
import ("go/types"; "regexp")
// epicTranscl: трансклюзия {{Имя}} в концепте файла — сборка кода из темы (epic)
var epicTranscl = regexp.MustCompile(`\{\{([^}]+)\}\}`)
// epicGlobs: код script — файлы, которые собираются из темы (epic), шаблоны путей от папки script
var epicGlobs = []string{"go.mod", "arca/*.go", "format/*.go", "disp/*.go", "epic/*.go", "infra/*.go", "infra/*.js", "infra/*.html", "infra/*.css", "infra/*.svg", "proba/*.go", "proba/*.epi"}
// EpicRes: сверка темы с кодом — расхождения строками, собранные файлы (путь → текст) и части, файлы, отличные от script, и тема — весь код (собралась без ошибок, концепт у каждого файла)
type EpicRes struct {Out []string; Files map[string]string; Segs map[string][]epicSeg; Changed []string; Whole bool}
// reGoErr: строка ошибки go vet, сборки и тестов — файл, строка, сообщение (перед файлом бывает «vet: », отступ теста)
var reGoErr = regexp.MustCompile(`(?:\./)?([\w./-]+\.go):(\d+)(?::\d+)?: (.*)$`)
// reJsDecl: объявление js — function, let, const, var и имя
var reJsDecl = regexp.MustCompile(`^\s*(?:async\s+)?(?:function\s*\*?|let|const|var)\s+([A-Za-z_$][\w$]*)`)
// reJsName: имя js
var reJsName = regexp.MustCompile(`[A-Za-z_$][\w$]*`)
// reJsParams: параметры функции js в строке объявления
var reJsParams = regexp.MustCompile(`function\s*\*?\s*[\w$]*\s*\(([^)]*)\)`)
// epicSeg: часть собранного файла — концепт, чей это код, и номер первой строки части
type epicSeg struct {name string; from int}
// epicImp: пакеты для проверки типов связей (epicLinks) — epi/script из собранных файлов, остальные не проверяются
type epicImp func(path string) (*types.Package, error)
// (epicImp) Import: пакет по пути — для types.Config
func (f epicImp) Import(path string) (*types.Package, error) {return f(path) }
// reLinks: строка ссылок под кодом концепта — только [[Имя]] через пробел
var reLinks = regexp.MustCompile(`^(\[\[[^\]]+\]\]\s*)+$`)
// EpicLink: строка ссылок концепта, разошедшаяся с кодом — имя концепта, расхождение (+имя −имя), новый текст md
type EpicLink struct {Name, Diff, Text string}
