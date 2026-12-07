// epi/script/infra/itype.go
package main
import ("embed"; "go/types"; "regexp"; "sync"; "time"; "epi/script/disp")
// страница панели: разметка, стили, код
//go:embed index.html style.css favicon.svg *.js
var page embed.FS
// Turn — шаг диалога: предикация, интерпретация, фреймы-интерпретаторы
type Turn struct {
	Pred   string   `json:"pred"`
	Answer string   `json:"answer"`
	Frames []string `json:"frames"`
	Error  bool     `json:"error,omitempty"`}
// Reply — ответ сервера: шаг завершён (Turn) или диспетчер спрашивает
type Reply struct {
	Turns    []Turn `json:"turns,omitempty"`
	Question string   `json:"question,omitempty"`
	Options  []string `json:"options,omitempty"`} // варианты ответа на вопрос с выбором
// SeansRow — сеанс в списке сеансов: имя, закрыт ли
type SeansRow struct {
	Name   string `json:"name"`
	Closed bool   `json:"closed"`}
// ask — вопрос диспетчера или транслятора; Options пусто — вопрос «да / нет»
type ask struct {
	Text    string
	Options []string}
// job: интерпретация в отдельной горутине — вопросы в браузер, ответы, итог; rest — предикация в работе и оставшиеся в строке
type job struct {
	questions chan ask
	answers   chan string // «y», «n» или выбранный вариант
	done      chan []Turn
	rest      []string // предикация, на которой задание, и оставшиеся в строке
	turns     []Turn
	known     int}     // сколько нераспознанного было до задания
// Medium — среда интерпретатора, состояние: фреймы-интерпретаторы общие, контекст — у сеанса
type Medium struct {
	mu      sync.Mutex
	lords   map[string][]int // ключи литерального порядка имён (litKey)
	in      *disp.Interp
	dir     string
	theme   string // активная тема (папка thema/<имя>) или ""
	cur     string // текущий сеанс (имя файла) или ""
	closed  bool
	gidMax int // наибольший выданный Gid — номером; -1 — ещё не выдавались
	env     *disp.Env
	turns   []Turn
	pending *job
	pPred   string // предикация, по которой ждёт ответа вопрос
	pQuest  string
	pOpts   []string
	pRest   string // прерываемое: предикация, на которой вопрос, и оставшиеся в строке — в state.epi (Pendens), чтобы перезапуск сервера их не потерял
	choose  func(text string, opts []string) string // вопрос с выбором в текущей интерпретации
	cidx    map[string]string // концепты темы: имя (строчными) → файл
	core    *disp.Interp // интерпретатор ядра: только системные фреймы sdict (тема на ядро не влияет)
	cenv    *disp.Env
	reload  []string // фреймы, слоты которых записаны (writeSlot): перечитываются в контекст после предикации (reloadFrames)
	tidx    map[string][]string // трансклюзии темы: имя (строчными) → включаемые концепты
	inv     map[string]map[string][]string // обратные связи темы: связь → цель (строчными) → кто ссылается (invIndex)
	rinv    map[string][]string} // обратный Radix корней лексикона по всем темам: корень (строчными) → концепты; nil — построить (radixIndex)
const limit = 10000
// coreLimit: лимит шагов интерпретатора ядра — системные фреймы обходят весь текст (сеанс ~ 100 000 строк); защита от бесконечного цикла остаётся
const coreLimit = 1000000
// sysTheme: системная тема — её концепты (активные фреймы) видны во всех темах, концепт текущей темы важнее
const sysTheme = "ACTUS"
// qwestTypes: спутники, в которых ищет qwest
var qwestTypes = []string{"md", "html", "json", "xml", "txt"}
// reTags: теги html — разметка, которую убирает qtext
var reTags = regexp.MustCompile(`<[^>]*>`)
// reMarks: знаки md — разметка, которую убирает qtext
var reMarks = regexp.MustCompile("[#*_`\\[\\]{}|>]+")
// reSpace: пробелы подряд — qtext сводит к одному
var reSpace = regexp.MustCompile(`\s+`)
// satTypes: типы спутников концепта
var satTypes = []string{"md", "json", "svg", "css", "xml", "html", "txt"}
// refKeys: параметры концепта, в значениях которых — имена концептов
var refKeys = []string{"Alias", "Attrib", "Preposit", "Radix", "Taxon", "Links", "Defs", "I-process", "I-sort"}
// reToken: слово имени
var reToken = regexp.MustCompile(`[\p{L}\p{N}_-]+`)
// reRefMark: ссылка [[Имя]] или трансклюзия {{Имя}} с именем
var reRefMark = regexp.MustCompile(`(\[\[|\{\{)([^\]\}]+)(\]\]|\}\})`)
// linkOrder: связи локального контекста — оси (Radix, Attrib, Taxon, Preposit), затем Links
var linkOrder = []string{"Radix", "Attrib", "Taxon", "Preposit", "Links"}
// graphTypes: связи графа, затем Radix и вычисляемая Transcl (в списке всегда, на оси — по настройке)
var graphTypes = []string{"Taxon", "Links", "Attrib", "Preposit", "Radix", "Transcl"}
// graphCodes: коды связей в списке под графом; настройки N-west, West, S-west, Nord, List — именами связей
var graphCodes = map[string]string{"Themes": "TM", "Alias": "AL", "Attrib": "AT", "Preposit": "PP", "Taxon": "TX", "Links": "LK", "Radix": "RX", "Transcl": "TC"}
// gnode: узел графа — имя, картинка, цвет, соседи (в подсказке); Type theme — узел-тема, Theme — тема соседа
type gnode struct {
	Name      string  `json:"name"`
	Icon      string  `json:"icon,omitempty"`
	Color     string  `json:"color,omitempty"`
	Type      string  `json:"type,omitempty"`
	Theme     string  `json:"theme,omitempty"`
	Neighbors []gnode `json:"neighbors,omitempty"`}
// dicts: указатель словаря с формами слов — объекты темы
type dicts struct{ obj map[string]string }
// reImg: картинка в контенте — md ![…](файл) или html <img src="файл">
var reImg = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)\)|<img[^>]*\ssrc="([^"]+)"`)
// epicTranscl: трансклюзия {{Имя}} в концепте файла — сборка кода из темы (epic)
var epicTranscl = regexp.MustCompile(`\{\{([^}]+)\}\}`)
// epicGlobs: код script — файлы, которые собираются из темы (epic), шаблоны путей от папки script
var epicGlobs = []string{"go.mod", "arca/*.go", "format/*.go", "disp/*.go", "infra/*.go", "infra/*.js", "infra/*.html", "infra/*.css", "infra/*.svg", "proba/*.go", "proba/*.epi"}
// epicRes: сверка темы с кодом — расхождения строками, собранные файлы (путь → текст) и части, файлы, отличные от script, и тема — весь код (собралась без ошибок, концепт у каждого файла)
type epicRes struct {out []string; files map[string]string; segs map[string][]epicSeg; changed []string; whole bool}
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
// gidName: параметр постоянного идентификатора концепта — номер рождения среди всех тем автора гаусс-индексом, строкой: Gid : "OOOOIZ"
const gidName = "Gid"
// gidWidth: длина Gid — 6 знаков, 34 012 224 номера
const gidWidth = 6
// born: концепт без Gid при запуске (gidInit) — файл, тема, время рождения (самый старый файл концепта)
type born struct {path, theme string; t time.Time}
// sysParams: параметры, которые понимает система — связи, роль и вид карточки, оси и списки графа, место
var sysParams = []string{"Taxon", "Links", "Attrib", "Preposit", "Radix", "Alias", "Rank", "Tabs", "I-sort", "Process", "I-process", "Content", "Color", "Defs", "Deep", "N-west", "West", "S-west", "Nord", "Graph", "List", "Locus", "Gid"}
// sdictSource: архив ветки panel — источник обновления sdict (кнопка ↻ в списке sdict)
const sdictSource = "https://github.com/Serj-Aleks/epi/archive/refs/heads/panel.tar.gz"
