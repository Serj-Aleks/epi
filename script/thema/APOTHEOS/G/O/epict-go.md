```
// epi/script/epic/epict.go
package epic
import ("fmt"; "go/ast"; "go/parser"; "go/token"; "go/types"; "os"; "os/exec"; "path"; "path/filepath"; "sort"; "strconv"; "strings"; "epi/script/arca"; "epi/script/disp"; "epi/script/format")
// сборка кода из темы (epic): концепт файла — в Taxon File и папка (Script — сама папка script), имя файла — имя концепта, последний «-» — точка (clstr_test-go → clstr_test.go);
// файл — код концепта файла, за ним трансклюзии {{Имя}} и свои блоки ``` по порядку, построчно; код script — файлы по шаблонам epicGlobs; сверка с файлом побайтно
```
{{EpicCheck}}
{{EpicBuild}}
{{EpicErrs}}
{{CopyTree}}
{{EpicFile}}
{{EpicSame}}
{{MdCode}}
{{EpicPath}}
{{EpicSources}}
{{EpicLinks}}
{{EpicAllLinks}}
{{EpicLinksJS}}
{{JsCode}}
{{EpicLinked}}
